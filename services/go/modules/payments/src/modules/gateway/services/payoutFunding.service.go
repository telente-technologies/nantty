package services

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"math"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/payouttransfer"
	"nantty/modules/payments/src/generated/ent/providermovement"
	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/modules/gateway/models"
)

func payoutFundingReference(prefix, reference string) string {
	digest := sha256.Sum256([]byte(reference))
	return prefix + hex.EncodeToString(digest[:24])
}

func (gateway *PaymentGateway) prepareDirectPayoutFundingMovement(ctx context.Context, transaction *sql.Tx, transfer *ent.PayoutTransfer) error {
	if transfer.ConnectedAccountID == "" || transfer.Provider != integrations.BachsProviderName || transfer.AmountMinor <= 0 ||
		transfer.FeeMinor < 0 || transfer.AmountMinor > math.MaxInt64-transfer.FeeMinor {
		return fmt.Errorf("invalid connected-account payout funding context")
	}
	reference := payoutFundingReference("pfd_", transfer.Reference)
	amount := transfer.AmountMinor + transfer.FeeMinor
	client := gateway.Container.Client(transaction)
	movement, err := client.ProviderMovement.Query().Where(providermovement.Reference(reference)).Only(ctx)
	if err == nil {
		if movement.Provider != transfer.Provider || movement.Kind != models.MovementDirectPayoutFunding ||
			movement.ToUserID != transfer.BeneficiaryUserID || movement.ToBarterID != transfer.ConnectedAccountID ||
			movement.ToWalletRef != transfer.ConnectedAccountID || movement.AmountMinor != amount || movement.Currency != transfer.Currency ||
			movement.ToPlatform {
			return fmt.Errorf("connected-account payout funding does not match its saved context")
		}
		return nil
	}
	if !ent.IsNotFound(err) {
		return err
	}
	_, err = client.ProviderMovement.Create().SetReference(reference).SetProvider(transfer.Provider).
		SetKind(models.MovementDirectPayoutFunding).SetSubjectID(transfer.Reference).SetUserID(transfer.BeneficiaryUserID).
		SetToUserID(transfer.BeneficiaryUserID).SetToBarterID(transfer.ConnectedAccountID).SetToWalletRef(transfer.ConnectedAccountID).
		SetAmountMinor(amount).SetCurrency(transfer.Currency).SetMetadata([]byte("{}")).SetCreatedAt(gateway.Container.Now()).Save(ctx)
	return err
}

func (gateway *PaymentGateway) ensureDirectPayoutFunding(ctx context.Context, transfer *ent.PayoutTransfer) (bool, error) {
	if transfer.ConnectedAccountID == "" {
		return true, nil
	}
	reference := payoutFundingReference("pfd_", transfer.Reference)
	client := gateway.Container.Client(gateway.Container.Resources.Database)
	movement, err := client.ProviderMovement.Query().Where(providermovement.Reference(reference)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			gateway.Container.Resources.Logger.ErrorContext(ctx, "connected-account payout has no durable funding movement", "reference", transfer.Reference)
			gateway.OpenReconciliationCase(ctx, "directPayoutFundingMissing", transfer.Reference, reference,
				transfer.AmountMinor+transfer.FeeMinor, 0, transfer.Currency, "payout is held because its funding movement is missing")
			return false, nil
		}
		return false, err
	}
	switch movement.Status {
	case providermovement.StatusPending:
		if err := gateway.SendMovement(ctx, reference); err != nil {
			gateway.Container.Resources.Logger.WarnContext(ctx, "connected-account payout funding remains pending", "reference", transfer.Reference, "error", err)
		}
	case providermovement.StatusProcessing:
		if err := gateway.ConfirmMovement(ctx, reference, ""); err != nil {
			gateway.Container.Resources.Logger.WarnContext(ctx, "connected-account payout funding could not be reconciled", "reference", transfer.Reference, "error", err)
		}
	}
	movement, err = client.ProviderMovement.Query().Where(providermovement.Reference(reference)).Only(ctx)
	if err != nil {
		return false, err
	}
	if movement.Status == providermovement.StatusSucceeded {
		return true, nil
	}
	if movement.Status == providermovement.StatusFailed {
		_, err := gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{
			Outcome: interfaces.OutcomeFailed, FailureReason: "connected-account payout funding failed",
		})
		return false, err
	}
	return false, nil
}

func (gateway *PaymentGateway) compensateConnectedPayoutFunding(ctx context.Context, transfer *ent.PayoutTransfer, reason, providerCode string) (PayoutTransferStatus, error) {
	if transfer.AmountMinor <= 0 || transfer.FeeMinor < 0 || transfer.AmountMinor > math.MaxInt64-transfer.FeeMinor {
		return PayoutTransferStatus{}, fmt.Errorf("invalid saved payout compensation amount")
	}
	fundingRef := payoutFundingReference("pfd_", transfer.Reference)
	client := gateway.Container.Client(gateway.Container.Resources.Database)
	funding, err := client.ProviderMovement.Query().Where(providermovement.Reference(fundingRef)).Only(ctx)
	if ent.IsNotFound(err) {
		gateway.Container.Resources.Logger.ErrorContext(ctx, "connected-account payout funding is missing; retaining the payout hold", "reference", transfer.Reference)
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
	}
	if err != nil {
		return PayoutTransferStatus{}, err
	}
	if funding.Status == providermovement.StatusFailed {
		return gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{
			ProviderCode: providerCode, Outcome: interfaces.OutcomeFailed, FailureReason: reason,
		})
	}
	if funding.Status != providermovement.StatusSucceeded {
		gateway.Container.Resources.Logger.WarnContext(ctx, "connected-account payout funding is unresolved; retaining the payout hold",
			"reference", transfer.Reference, "status", funding.Status)
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
	}
	returnRef := payoutFundingReference("pfr_", transfer.Reference)
	err = databases.RunInMoneyTransaction(ctx, gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		client := gateway.Container.Client(transaction)
		existing, err := client.ProviderMovement.Query().Where(providermovement.Reference(returnRef)).Only(ctx)
		if err == nil {
			if existing.Provider != transfer.Provider || existing.Kind != models.MovementDirectPayoutFunding ||
				existing.FromUserID != transfer.BeneficiaryUserID || existing.FromWalletRef != transfer.ConnectedAccountID ||
				existing.AmountMinor != transfer.AmountMinor+transfer.FeeMinor || existing.Currency != transfer.Currency || !existing.ToPlatform {
				return fmt.Errorf("connected-account payout return does not match its saved context")
			}
			return nil
		}
		if !ent.IsNotFound(err) {
			return err
		}
		_, err = client.ProviderMovement.Create().SetReference(returnRef).SetProvider(transfer.Provider).
			SetKind(models.MovementDirectPayoutFunding).SetSubjectID(transfer.Reference).SetUserID(transfer.BeneficiaryUserID).
			SetFromUserID(transfer.BeneficiaryUserID).SetFromWalletRef(transfer.ConnectedAccountID).SetToPlatform(true).
			SetAmountMinor(transfer.AmountMinor + transfer.FeeMinor).SetCurrency(transfer.Currency).SetMetadata([]byte("{}")).SetCreatedAt(gateway.Container.Now()).Save(ctx)
		return err
	})
	if err != nil {
		return PayoutTransferStatus{}, err
	}
	movement, err := client.ProviderMovement.Query().Where(providermovement.Reference(returnRef)).Only(ctx)
	if err != nil {
		return PayoutTransferStatus{}, err
	}
	switch movement.Status {
	case providermovement.StatusPending:
		err = gateway.SendMovement(ctx, returnRef)
	case providermovement.StatusProcessing:
		err = gateway.ConfirmMovement(ctx, returnRef, "")
	case providermovement.StatusFailed:
		gateway.Container.Resources.Logger.ErrorContext(ctx, "connected-account payout return failed; retaining the payout hold", "reference", transfer.Reference)
		gateway.OpenReconciliationCase(ctx, "directPayoutFundingReturnFailed", transfer.Reference, returnRef,
			transfer.AmountMinor+transfer.FeeMinor, 0, transfer.Currency, "verified payout failure could not return the funded gross amount")
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
	}
	if err != nil {
		gateway.Container.Resources.Logger.WarnContext(ctx, "connected-account payout return remains unresolved",
			"reference", transfer.Reference, "error", err)
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
	}
	movement, err = client.ProviderMovement.Query().Where(providermovement.Reference(returnRef)).Only(ctx)
	if err != nil {
		return PayoutTransferStatus{}, err
	}
	if movement.Status != providermovement.StatusSucceeded {
		if movement.Status == providermovement.StatusFailed {
			gateway.Container.Resources.Logger.ErrorContext(ctx, "connected-account payout return failed; retaining the payout hold", "reference", transfer.Reference)
			gateway.OpenReconciliationCase(ctx, "directPayoutFundingReturnFailed", transfer.Reference, returnRef,
				transfer.AmountMinor+transfer.FeeMinor, 0, transfer.Currency, "verified payout failure could not return the funded gross amount")
		}
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
	}
	return gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{
		ProviderCode: providerCode, Outcome: interfaces.OutcomeFailed, FailureReason: reason,
	})
}
