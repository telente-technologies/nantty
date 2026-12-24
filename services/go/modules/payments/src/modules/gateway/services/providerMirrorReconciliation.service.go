package services

import (
	"context"
	"log/slog"
	"time"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/payments/src/generated/ent/paymentintent"
	"nantty/modules/payments/src/generated/ent/payouttransfer"
)

type ProviderMirrorReport struct {
	AccountsChecked        int            `json:"accountsChecked"`
	PendingIntentsVerified int            `json:"pendingIntentsVerified"`
	TransfersConfirmed     int            `json:"transfersConfirmed"`
	BalanceBreaks          []BalanceBreak `json:"balanceBreaks"`
	Failures               int            `json:"failures"`
}

type BalanceBreak struct {
	Currency      string `json:"currency"`
	ProviderMinor int64  `json:"providerMinor"`
	LedgerMinor   int64  `json:"ledgerMinor"`
}

func (gateway *PaymentGateway) ReconcileProviderHeldSellerFundsAgainstProviderBalances(ctx context.Context) (int, error) {
	report, err := gateway.ReconcileProviderMirror(ctx)
	return len(report.BalanceBreaks) + report.Failures, err
}

func (gateway *PaymentGateway) ReconcileProviderMirror(ctx context.Context) (ProviderMirrorReport, error) {
	report := ProviderMirrorReport{BalanceBreaks: []BalanceBreak{}}
	provider, err := gateway.Container.DefaultPayouts()
	if err != nil {
		return report, err
	}
	database := gateway.Container.Resources.Database
	client := gateway.Container.Client(database)
	now := gateway.Container.Now().UTC()
	pending, err := client.PaymentIntent.Query().Where(paymentintent.StatusEQ(paymentintent.StatusPending), paymentintent.ProviderCheckoutIDNEQ(""), paymentintent.CreatedAtLT(now.Add(-15*time.Minute)), paymentintent.CreatedAtGT(now.Add(-pendingIntentReconcileWindow))).Limit(200).All(ctx)
	if err != nil {
		return report, err
	}
	for _, intent := range pending {
		if _, err := gateway.VerifyAndSettlePaymentIntentByReference(ctx, intent.Reference); err == nil {
			report.PendingIntentsVerified++
		} else {
			report.Failures++
		}
	}
	processing, err := client.PayoutTransfer.Query().Where(payouttransfer.StatusEQ(payouttransfer.StatusProcessing), payouttransfer.CreatedAtLT(now.Add(-10*time.Minute))).Limit(200).All(ctx)
	if err != nil {
		return report, err
	}
	for _, transfer := range processing {
		if _, err := gateway.FinalizeTransferByReferenceWithProvider(ctx, transfer.Reference); err == nil {
			report.TransfersConfirmed++
		} else {
			report.Failures++
		}
	}
	balances, err := provider.ReadPlatformBalances(ctx)
	if err != nil {
		return report, convertProviderError(err)
	}
	for _, balance := range balances {
		ledgerBalance, err := gateway.Container.Ledger.ReadAccountBalance(ctx, database, ledgermodels.PlatformProviderBalanceAccount(gateway.Container.Settings.DefaultProvider, balance.Currency))
		if err != nil {
			return report, err
		}
		if ledgerBalance != balance.AvailableMinor {
			report.BalanceBreaks = append(report.BalanceBreaks, BalanceBreak{Currency: balance.Currency, ProviderMinor: balance.AvailableMinor, LedgerMinor: ledgerBalance})
		}
	}
	if len(report.BalanceBreaks) > 0 {
		gateway.Container.Resources.Logger.WarnContext(ctx, "provider balance does not match the ledger", slog.Any("breaks", report.BalanceBreaks))
	}
	return report, nil
}

const pendingIntentReconcileWindow = 30 * 24 * time.Hour
