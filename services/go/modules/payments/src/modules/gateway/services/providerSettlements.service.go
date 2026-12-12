package services

import (
	"context"
	"time"

	"nantty/modules/payments/src/generated/ent/paymentintent"
)

const providerSettlementBatch = 500

func ProviderSettlementLag(currency string) time.Duration {
	if currency == "NGN" {
		return 0
	}
	return 72 * time.Hour
}

func (gateway *PaymentGateway) ProcessProviderSettlements(ctx context.Context, report *WalletReconciliationReport) int {
	now := gateway.Container.Now().UTC()
	client := gateway.Container.Client(gateway.Container.Resources.Database)
	due, err := client.PaymentIntent.Query().Where(paymentintent.StatusEQ(paymentintent.StatusSucceeded), paymentintent.ProviderSettledAtIsNil(), paymentintent.PaidAtNotNil()).
		Limit(providerSettlementBatch).All(ctx)
	if err != nil {
		if report != nil {
			report.Issues = append(report.Issues, "could not list unsettled payments")
		}
		return 0
	}
	applied := 0
	for _, intent := range due {
		if intent.PaidAt.Add(ProviderSettlementLag(intent.Currency)).After(now) {
			continue
		}
		updated, err := client.PaymentIntent.Update().Where(paymentintent.ID(intent.ID), paymentintent.ProviderSettledAtIsNil()).SetProviderSettledAt(now).AddVersion(1).Save(ctx)
		if err != nil {
			gateway.Container.Resources.Logger.WarnContext(ctx, "could not mark a payment as settled", "reference", intent.Reference, "error", err)
			continue
		}
		applied += updated
	}
	return applied
}
