package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/payouttransfer"
	"nantty/modules/payments/src/generated/ent/providermoneyleg"
	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/integrations/providerHttp"
	"nantty/modules/payments/src/interfaces"
)

const (
	providerMoneyLegClaimLifetime = 2 * time.Minute
	bachsIdempotencyLifetime      = 24 * time.Hour
)

var errProviderMoneyLegClaimed = errors.New("provider money leg is already claimed")

type gatewayMoneyLegObserver struct {
	gateway *PaymentGateway
}

func (gateway *PaymentGateway) providerMoneyLegObserver() interfaces.MoneyLegObserver {
	return gatewayMoneyLegObserver{gateway: gateway}
}

func (gateway *PaymentGateway) prepareProviderMoneyLeg(ctx context.Context, transaction *sql.Tx, intent interfaces.ProviderMoneyLeg) error {
	if intent.OperationType == "" || intent.OperationReference == "" || intent.Leg == "" || intent.IdempotencyKey == "" ||
		intent.Provider == "" || intent.AmountMinor <= 0 || intent.FeeMinor < 0 || intent.Currency == "" {
		return fmt.Errorf("invalid provider money leg %q", intent.Leg)
	}
	client := gateway.Container.Client(transaction)
	existing, err := client.ProviderMoneyLeg.Query().Where(
		providermoneyleg.OperationType(intent.OperationType),
		providermoneyleg.OperationReference(intent.OperationReference),
		providermoneyleg.Leg(intent.Leg),
	).Only(ctx)
	if err == nil {
		if !providerMoneyLegMatches(existing, intent) {
			return fmt.Errorf("provider money leg %q does not match its saved context", intent.Leg)
		}
		return nil
	}
	if !ent.IsNotFound(err) {
		return err
	}
	_, err = client.ProviderMoneyLeg.Create().
		SetOperationType(intent.OperationType).SetOperationReference(intent.OperationReference).SetProvider(intent.Provider).
		SetLeg(intent.Leg).SetIdempotencyKey(intent.IdempotencyKey).SetSourceRef(intent.SourceRef).SetDestinationRef(intent.DestinationRef).
		SetAmountMinor(intent.AmountMinor).SetFeeMinor(intent.FeeMinor).SetCurrency(intent.Currency).
		SetCreatedAt(gateway.Container.Now().UTC()).Save(ctx)
	return err
}

func providerMoneyLegMatches(leg *ent.ProviderMoneyLeg, intent interfaces.ProviderMoneyLeg) bool {
	return leg.OperationType == intent.OperationType && leg.OperationReference == intent.OperationReference &&
		leg.Provider == intent.Provider && leg.Leg == intent.Leg && leg.IdempotencyKey == intent.IdempotencyKey &&
		leg.SourceRef == intent.SourceRef && leg.DestinationRef == intent.DestinationRef &&
		leg.AmountMinor == intent.AmountMinor && leg.FeeMinor == intent.FeeMinor && leg.Currency == intent.Currency
}

func (observer gatewayMoneyLegObserver) BeforeMoneyLeg(ctx context.Context, intent interfaces.ProviderMoneyLeg) error {
	now := observer.gateway.Container.Now().UTC()
	var reconciliationRequired bool
	err := databases.RunInMoneyTransaction(ctx, observer.gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		client := observer.gateway.Container.Client(transaction)
		leg, err := client.ProviderMoneyLeg.Query().Where(
			providermoneyleg.OperationType(intent.OperationType),
			providermoneyleg.OperationReference(intent.OperationReference),
			providermoneyleg.Leg(intent.Leg),
		).ForUpdate().Only(ctx)
		if err != nil {
			return err
		}
		if !providerMoneyLegMatches(leg, intent) {
			return fmt.Errorf("provider money leg %q does not match its saved context", intent.Leg)
		}
		if leg.Status == providermoneyleg.StatusSucceeded || leg.Status == providermoneyleg.StatusFailed ||
			leg.Status == providermoneyleg.StatusReconciliationRequired {
			return fmt.Errorf("provider money leg %q is already terminal", intent.Leg)
		}
		if leg.Status == providermoneyleg.StatusProcessing && leg.ClaimedAt != nil && leg.ClaimedAt.Add(providerMoneyLegClaimLifetime).After(now) {
			return errProviderMoneyLegClaimed
		}
		if leg.SubmittedAt != nil && now.Sub(*leg.SubmittedAt) >= bachsIdempotencyLifetime {
			reconciliationRequired = true
			return leg.Update().SetStatus(providermoneyleg.StatusReconciliationRequired).
				SetOutcome("unknown_after_idempotency_expiry").
				SetReconciliationReason("provider submission is older than the 24-hour idempotency window and cannot be proven absent").
				Exec(ctx)
		}
		update := leg.Update().SetStatus(providermoneyleg.StatusProcessing).SetClaimedAt(now).AddAttempts(1)
		if leg.SubmittedAt == nil {
			update.SetSubmittedAt(now)
		}
		return update.Exec(ctx)
	})
	if err != nil {
		return err
	}
	if reconciliationRequired {
		observer.gateway.Container.Resources.Logger.ErrorContext(ctx, "bachs money leg requires reconciliation after idempotency expiry",
			"reference", intent.OperationReference, "leg", intent.Leg, "reason", "provider submission is older than the 24-hour idempotency window and cannot be proven absent")
		observer.gateway.OpenReconciliationCase(ctx, "bachsMoneyLegIdempotencyExpired", intent.OperationReference, intent.OperationReference,
			intent.AmountMinor, 0, intent.Currency, "provider leg "+intent.Leg+" cannot be safely reissued after the 24-hour idempotency window")
		return fmt.Errorf("%w: provider money leg %q requires reconciliation", interfaces.ErrProviderUnavailable, intent.Leg)
	}
	return nil
}

func (observer gatewayMoneyLegObserver) AfterMoneyLeg(ctx context.Context, intent interfaces.ProviderMoneyLeg, providerID, status, reason string) error {
	outcome := "pending"
	state := providermoneyleg.StatusPending
	switch strings.ToLower(status) {
	case "paid", "completed", "succeeded", "success":
		outcome, state = "succeeded", providermoneyleg.StatusSucceeded
	case "failed", "rejected":
		outcome, state = "failed", providermoneyleg.StatusFailed
	}
	now := observer.gateway.Container.Now().UTC()
	return databases.RunInMoneyTransaction(ctx, observer.gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		leg, err := observer.gateway.Container.Client(transaction).ProviderMoneyLeg.Query().Where(
			providermoneyleg.OperationType(intent.OperationType),
			providermoneyleg.OperationReference(intent.OperationReference),
			providermoneyleg.Leg(intent.Leg),
		).ForUpdate().Only(ctx)
		if err != nil {
			return err
		}
		if !providerMoneyLegMatches(leg, intent) {
			return fmt.Errorf("provider money leg %q does not match its saved context", intent.Leg)
		}
		if leg.Status == providermoneyleg.StatusSucceeded || leg.Status == providermoneyleg.StatusFailed ||
			leg.Status == providermoneyleg.StatusReconciliationRequired {
			return nil
		}
		update := leg.Update().SetStatus(state).SetOutcome(outcome).SetFailureReason(truncateReason(reason))
		if providerID != "" {
			update.SetProviderID(providerID)
		}
		if state == providermoneyleg.StatusSucceeded || state == providermoneyleg.StatusFailed {
			update.SetFinishedAt(now)
		}
		return update.Exec(ctx)
	})
}

func (gateway *PaymentGateway) prepareMovementMoneyLegs(ctx context.Context, transaction *sql.Tx, movement *ent.ProviderMovement) error {
	if movement.Provider != integrations.BachsProviderName {
		return nil
	}
	if movement.FromWalletRef != "" {
		if err := gateway.prepareProviderMoneyLeg(ctx, transaction, interfaces.ProviderMoneyLeg{
			OperationType: "movement", OperationReference: movement.Reference, Provider: movement.Provider, Leg: "collect",
			IdempotencyKey: movement.Reference + ":collect", SourceRef: movement.FromWalletRef, DestinationRef: "platform",
			AmountMinor: movement.AmountMinor, Currency: movement.Currency,
		}); err != nil {
			return err
		}
	}
	if !movement.ToPlatform {
		if err := gateway.prepareProviderMoneyLeg(ctx, transaction, interfaces.ProviderMoneyLeg{
			OperationType: "movement", OperationReference: movement.Reference, Provider: movement.Provider, Leg: "deliver",
			IdempotencyKey: movement.Reference + ":deliver", SourceRef: "platform", DestinationRef: movement.ToBarterID,
			AmountMinor: movement.AmountMinor, Currency: movement.Currency,
		}); err != nil {
			return err
		}
		if movement.FromWalletRef != "" {
			return gateway.prepareProviderMoneyLeg(ctx, transaction, interfaces.ProviderMoneyLeg{
				OperationType: "movement", OperationReference: movement.Reference, Provider: movement.Provider, Leg: "compensate",
				IdempotencyKey: movement.Reference + ":compensate", SourceRef: "platform", DestinationRef: movement.FromWalletRef,
				AmountMinor: movement.AmountMinor, Currency: movement.Currency,
			})
		}
	}
	return nil
}

func (gateway *PaymentGateway) preparePayoutMoneyLegs(ctx context.Context, transaction *sql.Tx, transfer *ent.PayoutTransfer) error {
	if transfer.Provider != integrations.BachsProviderName {
		return nil
	}
	if transfer.SourceWalletRef != "" {
		if err := gateway.prepareProviderMoneyLeg(ctx, transaction, interfaces.ProviderMoneyLeg{
			OperationType: "payout", OperationReference: transfer.Reference, Provider: transfer.Provider, Leg: "collect",
			IdempotencyKey: transfer.Reference + ":collect", SourceRef: transfer.SourceWalletRef, DestinationRef: "platform",
			AmountMinor: transfer.AmountMinor + transfer.FeeMinor, Currency: transfer.Currency,
		}); err != nil {
			return err
		}
		if err := gateway.prepareProviderMoneyLeg(ctx, transaction, interfaces.ProviderMoneyLeg{
			OperationType: "payout", OperationReference: transfer.Reference, Provider: transfer.Provider, Leg: "compensate",
			IdempotencyKey: transfer.Reference + ":compensate", SourceRef: "platform", DestinationRef: transfer.SourceWalletRef,
			AmountMinor: transfer.AmountMinor + transfer.FeeMinor, FeeMinor: transfer.FeeMinor, Currency: transfer.Currency,
		}); err != nil {
			return err
		}
	}
	return gateway.prepareProviderMoneyLeg(ctx, transaction, interfaces.ProviderMoneyLeg{
		OperationType: "payout", OperationReference: transfer.Reference, Provider: transfer.Provider, Leg: "payout",
		IdempotencyKey: transfer.Reference, SourceRef: "platform", DestinationRef: transfer.ProviderDestinationID,
		AmountMinor: transfer.AmountMinor, FeeMinor: transfer.FeeMinor, Currency: transfer.Currency,
	})
}

func (gateway *PaymentGateway) compensateFailedBachsMovement(ctx context.Context, movement *ent.ProviderMovement, reason string) error {
	if movement.FromWalletRef == "" || movement.ToPlatform {
		return gateway.applyMovementOutcome(ctx, movement.Reference, interfaces.OutcomeFailed, reason, "")
	}
	collection, err := gateway.Container.Client(gateway.Container.Resources.Database).ProviderMoneyLeg.Query().Where(
		providermoneyleg.OperationType("movement"), providermoneyleg.OperationReference(movement.Reference), providermoneyleg.Leg("collect"),
	).Only(ctx)
	if ent.IsNotFound(err) || (err == nil && collection.Status != providermoneyleg.StatusSucceeded) {
		return gateway.applyMovementOutcome(ctx, movement.Reference, interfaces.OutcomeFailed, reason, "")
	}
	if err != nil {
		return err
	}
	wallets, err := gateway.Container.Wallets(movement.Provider)
	if err != nil {
		return err
	}
	compensation := interfaces.WalletMove{
		OperationType: "movement", FromAccountRef: movement.FromWalletRef, FromPlatformBalance: true,
		ToBarterId: movement.FromWalletRef, AmountMinor: movement.AmountMinor, Currency: movement.Currency,
		Reference: movement.Reference, Leg: "compensate", LegObserver: gateway.providerMoneyLegObserver(),
	}
	result, err := wallets.MoveBetweenWallets(ctx, compensation)
	if err != nil {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs movement compensation remains unresolved",
			"reference", movement.Reference, "reason", providerhttp.RedactSecrets(err.Error()))
		return nil
	}
	bachs, ok := wallets.(*integrations.BachsProvider)
	if !ok {
		return fmt.Errorf("bachs movement compensation provider type is unavailable")
	}
	verified, verifyErr := bachs.VerifyBachsMovement(ctx, compensation)
	if verifyErr != nil || verified.Outcome != interfaces.OutcomeSucceeded || result.Outcome == interfaces.OutcomeFailed {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs movement compensation is not verified",
			"reference", movement.Reference, "outcome", verified.Outcome, "error", providerhttp.RedactSecrets(errorString(verifyErr)))
		if verified.Outcome == interfaces.OutcomeFailed || result.Outcome == interfaces.OutcomeFailed {
			gateway.OpenReconciliationCase(ctx, "bachsMovementCompensationFailed", movement.Reference, movement.Reference,
				movement.AmountMinor, 0, movement.Currency, "provider reported a failed compensation; the original hold remains in place")
		}
		return nil
	}
	return gateway.applyMovementOutcome(ctx, movement.Reference, interfaces.OutcomeFailed, reason, verified.ProviderTransferId)
}

func (gateway *PaymentGateway) failOrCompensateBachsPayout(ctx context.Context, transfer *ent.PayoutTransfer, reason, providerCode string) (PayoutTransferStatus, error) {
	fail := func() (PayoutTransferStatus, error) {
		return gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{
			ProviderCode: providerCode, Outcome: interfaces.OutcomeFailed, FailureReason: reason,
		})
	}
	if transfer.SourceWalletRef == "" {
		return fail()
	}
	collection, err := gateway.Container.Client(gateway.Container.Resources.Database).ProviderMoneyLeg.Query().Where(
		providermoneyleg.OperationType("payout"), providermoneyleg.OperationReference(transfer.Reference), providermoneyleg.Leg("collect"),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return fail()
	}
	if err != nil {
		return PayoutTransferStatus{}, err
	}
	switch collection.Status {
	case providermoneyleg.StatusIntent, providermoneyleg.StatusFailed:
		if collection.Status == providermoneyleg.StatusFailed || collection.SubmittedAt == nil {
			return fail()
		}
	case providermoneyleg.StatusSucceeded:
	default:
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout collection is unresolved; retaining the payout hold",
			"reference", transfer.Reference, "status", collection.Status)
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
	}
	if transfer.AmountMinor <= 0 || transfer.FeeMinor < 0 || transfer.AmountMinor > math.MaxInt64-transfer.FeeMinor {
		return PayoutTransferStatus{}, fmt.Errorf("invalid saved payout compensation amount")
	}
	gross := transfer.AmountMinor + transfer.FeeMinor
	wallets, err := gateway.Container.Wallets(transfer.Provider)
	if err != nil {
		return PayoutTransferStatus{}, err
	}
	compensation := interfaces.WalletMove{
		OperationType: "payout", FromAccountRef: transfer.SourceWalletRef, FromPlatformBalance: true,
		ToBarterId: transfer.SourceWalletRef, AmountMinor: gross, FeeMinor: transfer.FeeMinor,
		Currency: transfer.Currency, Reference: transfer.Reference, Leg: "compensate",
		LegObserver: gateway.providerMoneyLegObserver(),
	}
	result, err := wallets.MoveBetweenWallets(ctx, compensation)
	if err != nil {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout compensation remains unresolved",
			"reference", transfer.Reference, "reason", providerhttp.RedactSecrets(err.Error()))
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
	}
	bachs, ok := wallets.(*integrations.BachsProvider)
	if !ok {
		return PayoutTransferStatus{}, fmt.Errorf("bachs payout compensation provider type is unavailable")
	}
	verified, verifyErr := bachs.VerifyBachsMovement(ctx, compensation)
	if verifyErr != nil || verified.Outcome != interfaces.OutcomeSucceeded || result.Outcome == interfaces.OutcomeFailed {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout compensation is not verified",
			"reference", transfer.Reference, "outcome", verified.Outcome, "error", providerhttp.RedactSecrets(errorString(verifyErr)))
		if verified.Outcome == interfaces.OutcomeFailed || result.Outcome == interfaces.OutcomeFailed {
			gateway.OpenReconciliationCase(ctx, "bachsPayoutCompensationFailed", transfer.Reference, transfer.Reference,
				gross, 0, transfer.Currency, "provider reported a failed gross-amount compensation; the original hold remains in place")
		}
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
	}
	return gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{
		ProviderCode: providerCode, Outcome: interfaces.OutcomeFailed, FailureReason: reason,
	})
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
	now := gateway.Container.Now().UTC()
	legs, err := gateway.Container.Client(gateway.Container.Resources.Database).ProviderMoneyLeg.Query().Where(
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
		err := gateway.Container.Client(gateway.Container.Resources.Database).ProviderMoneyLeg.UpdateOneID(leg.ID).
			SetStatus(providermoneyleg.StatusReconciliationRequired).SetOutcome("unknown_after_idempotency_expiry").
			SetReconciliationReason(reason).Exec(ctx)
		if err != nil {
			gateway.Container.Resources.Logger.WarnContext(ctx, "could not mark stale provider money leg for reconciliation",
				"reference", reference, "leg", leg.Leg, "error", err)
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
