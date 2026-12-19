package services

import (
	"context"
	"database/sql"

	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/providermoneyleg"
	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/interfaces"
)

func (gateway *PaymentGateway) checkClaimedPayoutJournal(ctx context.Context, transaction *sql.Tx, transfer *ent.PayoutTransfer) error {
	if transfer.Provider != integrations.BachsProviderName || transfer.SendClaimedAt == nil {
		return nil
	}
	leg := "payout"
	if transfer.SourceWalletRef != "" {
		leg = "collect"
	}
	exists, err := gateway.Container.Client(transaction).ProviderMoneyLeg.Query().Where(
		providermoneyleg.OperationType("payout"), providermoneyleg.OperationReference(transfer.Reference), providermoneyleg.Leg(leg),
	).Exist(ctx)
	if err != nil {
		return err
	}
	if !exists {
		gateway.Container.Resources.Logger.ErrorContext(ctx, "bachs payout journal is missing; retaining the hold", "reference", transfer.Reference, "leg", leg)
		return interfaces.ErrProviderUnavailable
	}
	return nil
}

func (gateway *PaymentGateway) reconcileProviderMoneyLegs(ctx context.Context, operationType, reference string) {
	legs, err := gateway.Container.Client(gateway.Container.Resources.Database).ProviderMoneyLeg.Query().Where(
		providermoneyleg.OperationType(operationType), providermoneyleg.OperationReference(reference),
	).All(ctx)
	if err != nil {
		gateway.Container.Resources.Logger.WarnContext(ctx, "could not read provider money leg outcomes", "reference", reference, "error", err)
		return
	}
	for _, leg := range legs {
		if leg.Status == providermoneyleg.StatusReconciliationRequired {
			gateway.Container.Resources.Logger.ErrorContext(ctx, "provider money leg remains reconciliation-required",
				"reference", reference, "leg", leg.Leg, "reason", leg.ReconciliationReason)
		}
	}
}

func (gateway *PaymentGateway) requireStaleMoneyLegReconciliation(ctx context.Context, operationType, reference string) {
	gateway.requireStaleMoneyLegReconciliationWithClient(ctx, gateway.Container.Client(gateway.Container.Resources.Database), operationType, reference)
}

func (gateway *PaymentGateway) requireStaleMoneyLegReconciliationWithClient(ctx context.Context, client *ent.Client, operationType, reference string) {
	now := gateway.Container.Now().UTC()
	legs, err := client.ProviderMoneyLeg.Query().Where(
		providermoneyleg.OperationType(operationType), providermoneyleg.OperationReference(reference),
		providermoneyleg.StatusIn(providermoneyleg.StatusProcessing, providermoneyleg.StatusPending),
		providermoneyleg.SubmittedAtNotNil(),
	).All(ctx)
	if err != nil {
		gateway.Container.Resources.Logger.WarnContext(ctx, "could not inspect stale provider money legs", "reference", reference, "error", err)
		return
	}
	for _, leg := range legs {
		if leg.SubmittedAt == nil || now.Sub(*leg.SubmittedAt) < bachsIdempotencyLifetime {
			continue
		}
		reason := "provider outcome cannot be proven after the 24-hour idempotency window"
		changed, err := client.ProviderMoneyLeg.Update().Where(
			providermoneyleg.ID(leg.ID),
			providermoneyleg.StatusIn(providermoneyleg.StatusProcessing, providermoneyleg.StatusPending),
			providermoneyleg.SubmittedAtLTE(now.Add(-bachsIdempotencyLifetime)),
		).
			SetStatus(providermoneyleg.StatusReconciliationRequired).SetOutcome("unknown_after_idempotency_expiry").
			SetReconciliationReason(reason).Save(ctx)
		if err != nil {
			gateway.Container.Resources.Logger.WarnContext(ctx, "could not mark stale provider money leg for reconciliation",
				"reference", reference, "leg", leg.Leg, "error", err)
			continue
		}
		if changed == 0 {
			continue
		}
		gateway.Container.Resources.Logger.ErrorContext(ctx, "provider money leg requires reconciliation after idempotency expiry",
			"reference", reference, "leg", leg.Leg, "provider_id", leg.ProviderID, "reason", reason)
		gateway.OpenReconciliationCase(ctx, "bachsMoneyLegIdempotencyExpired", reference, reference,
			leg.AmountMinor, 0, leg.Currency, "provider leg "+leg.Leg+" cannot be safely reconciled after the 24-hour idempotency window")
	}
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
