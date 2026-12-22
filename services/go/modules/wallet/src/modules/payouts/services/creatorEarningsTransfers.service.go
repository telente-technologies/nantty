package services

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"nantty/modules/ledger/src/databases"
	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	paymentmodels "nantty/modules/payments/src/modules/gateway/models"
	"nantty/modules/wallet/src/container"
	coinservices "nantty/modules/wallet/src/modules/coins/services"
)

type CreatorEarningsTransfers struct {
	Container *container.Container
	Holds     MonetisationHolds
}

type CreatorEarningsTransferReport struct {
	Transferred int `json:"transferred"`
	Skipped     int `json:"skipped"`
	Failed      int `json:"failed"`
}

var errCreatorProgramMembershipRequired = errors.New("creator program membership is not approved")
var errCreatorPayoutInFlight = errors.New("creator payout is already in flight")

func (transfers CreatorEarningsTransfers) TransferCreatorEarningsToConnectedAccounts(ctx context.Context, runId string) CreatorEarningsTransferReport {
	report := CreatorEarningsTransferReport{}
	var anchor string
	var minimumNGN int64
	if raw, found, err := transfers.Container.Resources.Platform.ReadValueStrict(ctx, "creator.payoutSchedule"); err != nil {
		transfers.Container.Resources.Logger.WarnContext(ctx, "could not read creator payout schedule", slog.Any("error", err))
		report.Failed++
		return report
	} else if found {
		var schedule struct {
			AnchorUTC       string `json:"anchorUtc"`
			MinimumNGNMinor int64  `json:"minimumNgnMinor"`
		}
		if err := json.Unmarshal(raw, &schedule); err != nil {
			transfers.Container.Resources.Logger.WarnContext(ctx, "invalid creator payout schedule", slog.Any("error", err))
			report.Failed++
			return report
		}
		anchor = schedule.AnchorUTC
		minimumNGN = schedule.MinimumNGNMinor
	} else {
		return report
	}
	_, ok := CreatorPayoutPeriod(anchor, transfers.Container.Now())
	if !ok {
		transfers.Container.Resources.Logger.WarnContext(ctx, "creator payout schedule is not configured or has not started")
		return report
	}
	database := transfers.Container.Resources.Database
	for currency, minimum := range transfers.Container.Settings.CreatorTransferMinimum {
		if currency == "NGN" {
			minimum = minimumNGN
		}
		if minimum <= 0 {
			transfers.Container.Resources.Logger.WarnContext(ctx, "creator payout minimum is invalid", slog.String("currency", currency))
			report.Failed++
			continue
		}
		balances, err := transfers.Container.Ledger.ListBalancesOfAccountsWithCodePrefix(ctx, database, "creator:", currency)
		if err != nil {
			transfers.Container.Resources.Logger.WarnContext(ctx, "could not list creator earnings", slog.Any("error", err))
			report.Failed++
			continue
		}
		for _, balance := range balances {
			if !strings.HasSuffix(balance.Code, ledgermodels.CreatorEarningsPayableAccountCodeSuffix()) || balance.BalanceMinor < minimum {
				continue
			}
			userId := strings.TrimSuffix(strings.TrimPrefix(balance.Code, "creator:"), ledgermodels.CreatorEarningsPayableAccountCodeSuffix())
			approvedCreator, err := transfers.Container.IsApprovedCreator(ctx, database, userId)
			if err != nil || !approvedCreator {
				report.Skipped++
				continue
			}
			if paused, err := transfers.Holds.IsMonetisationPaused(ctx, database, userId); err != nil || paused {
				report.Skipped++
				continue
			}
			if transfers.Container.Payments.RequirePayoutAccountVerified(ctx, userId) != nil || transfers.Container.Payments.RequireVerificationLevel(ctx, userId, paymentmodels.VerificationLevelPayout) != nil {
				report.Skipped++
				continue
			}
			if err := transfers.moveEarningsToWithdrawable(ctx, userId, currency, minimum, anchor); err != nil {
				if errors.Is(err, errCreatorProgramMembershipRequired) || errors.Is(err, errCreatorPayoutInFlight) {
					report.Skipped++
					continue
				}
				transfers.Container.Resources.Logger.WarnContext(ctx, "creator earnings move failed", slog.String("userId", userId), slog.Any("error", err))
				report.Failed++
				continue
			}
			report.Transferred++
		}
	}
	return report
}

func (transfers CreatorEarningsTransfers) moveEarningsToWithdrawable(ctx context.Context, userId, currency string, minimum int64, anchor string) error {
	return databases.RunInMoneyTransaction(ctx, transfers.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		if err := (coinservices.CoinBalances{Container: transfers.Container}).RequireCreatorCashoutEligibility(ctx, transaction, userId); err != nil {
			return err
		}
		if _, err := transaction.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", "creator-payout:"+userId); err != nil {
			return err
		}
		if minimum <= 0 {
			return errCreatorPayoutInFlight
		}
		balances, err := transfers.Container.Ledger.ListBalancesOfAccountsWithCodePrefix(ctx, transaction, "creator:", currency)
		if err != nil {
			return err
		}
		for _, balance := range balances {
			if balance.Code != ledgermodels.CreatorEarningsPayableAccount(userId, currency).Code {
				continue
			}
			if balance.BalanceMinor < minimum {
				return errCreatorPayoutInFlight
			}
			// Resolve the period under the same lock as the balance and enqueue.
			// The unique movement reference persists the period claim across restarts.
			now := transfers.Container.Now()
			period, valid := CreatorPayoutPeriod(anchor, now)
			if !valid {
				return errCreatorPayoutInFlight
			}
			recent, err := transfers.Container.Payments.HasCreatorPayoutSince(ctx, transaction, userId, currency, now.Add(-14*24*time.Hour))
			if err != nil {
				return err
			}
			if recent {
				return errCreatorPayoutInFlight
			}
			reference := CreatorPayoutPeriodReference(userId, currency, period)
			// Enqueue is idempotent and may return an existing movement. A reused
			// reference must never be counted as a newly queued payout.
			existing, err := transfers.Container.Payments.FindMovementBySubject(ctx, transaction, paymentmodels.MovementCreatorPayout, reference)
			if err != nil {
				return err
			}
			if existing != nil {
				return errCreatorPayoutInFlight
			}
			return transfers.payEarningsIntoProviderWallet(ctx, transaction, userId, currency, balance.BalanceMinor, reference)
		}
		return errCreatorPayoutInFlight
	})
}

func (transfers CreatorEarningsTransfers) HandleTransferSucceeded(context.Context, *sql.Tx, paymentmodels.FinishedTransfer) error {
	return nil
}

func (transfers CreatorEarningsTransfers) HandleTransferFailed(context.Context, *sql.Tx, paymentmodels.FinishedTransfer) error {
	return nil
}

func (transfers CreatorEarningsTransfers) payEarningsIntoProviderWallet(ctx context.Context, transaction *sql.Tx, userId, currency string, amountMinor int64, reference string) error {
	approved, err := transfers.Container.IsApprovedCreator(ctx, transaction, userId)
	if err != nil {
		return err
	}
	if !approved {
		return errCreatorProgramMembershipRequired
	}
	inFlight, err := transfers.Container.Payments.HasOpenMovement(ctx, transaction, paymentmodels.MovementCreatorPayout, userId)
	if err != nil {
		return err
	}
	if inFlight {
		return errCreatorPayoutInFlight
	}
	movement, err := transfers.Container.Payments.EnqueueMovementInTransaction(ctx, transaction, paymentmodels.MovementRequest{
		Reference: reference, Kind: paymentmodels.MovementCreatorPayout, SubjectId: reference, UserId: userId, ToUserId: userId, AmountMinor: amountMinor, Currency: currency,
	})
	if err != nil {
		return err
	}
	if movement.Status != "pending" {
		return errCreatorPayoutInFlight
	}
	return nil
}

// CreatorPayoutPeriodReference identifies the single movement for a UTC period.
func CreatorPayoutPeriodReference(userId, currency, period string) string {
	digest := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%s", userId, currency, period)))
	return fmt.Sprintf("cp-%x", digest[:28])
}
