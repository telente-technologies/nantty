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
	"nantty/modules/payments/src/generated/ent/providermoneyleg"
	"nantty/modules/payments/src/integrations"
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

func (observer gatewayMoneyLegObserver) MoneyLegProviderID(ctx context.Context, intent interfaces.ProviderMoneyLeg) (string, error) {
	leg, err := observer.gateway.Container.Client(observer.gateway.Container.Resources.Database).ProviderMoneyLeg.Query().Where(
		providermoneyleg.OperationType(intent.OperationType),
		providermoneyleg.OperationReference(intent.OperationReference),
		providermoneyleg.Leg(intent.Leg),
	).Only(ctx)
	if err != nil {
		return "", err
	}
	if !providerMoneyLegMatches(leg, intent) {
		return "", fmt.Errorf("provider money leg %q does not match its saved context", intent.Leg)
	}
	return leg.ProviderID, nil
}

func (observer gatewayMoneyLegObserver) MoneyLegSubmitted(ctx context.Context, intent interfaces.ProviderMoneyLeg) (bool, error) {
	leg, err := observer.gateway.Container.Client(observer.gateway.Container.Resources.Database).ProviderMoneyLeg.Query().Where(
		providermoneyleg.OperationType(intent.OperationType),
		providermoneyleg.OperationReference(intent.OperationReference),
		providermoneyleg.Leg(intent.Leg),
	).Only(ctx)
	if err != nil {
		return false, err
	}
	if !providerMoneyLegMatches(leg, intent) {
		return false, fmt.Errorf("provider money leg %q does not match its saved context", intent.Leg)
	}
	return leg.SubmittedAt != nil, nil
}

func (observer gatewayMoneyLegObserver) BeforeMoneyLeg(ctx context.Context, intent interfaces.ProviderMoneyLeg) (int, error) {
	now := observer.gateway.Container.Now().UTC()
	var reconciliationRequired bool
	var attempt int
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
		if leg.SubmittedAt != nil {
			reconciliationRequired = true
			return leg.Update().SetStatus(providermoneyleg.StatusReconciliationRequired).
				SetOutcome("unknown_submission").
				SetReconciliationReason("provider submission outcome is unproven; a missing history entry does not prove absence").
				Exec(ctx)
		}
		attempt = leg.Attempts + 1
		return leg.Update().SetStatus(providermoneyleg.StatusProcessing).SetClaimedAt(now).SetAttempts(attempt).Exec(ctx)
	})
	if err != nil {
		return 0, err
	}
	if reconciliationRequired {
		observer.gateway.Container.Resources.Logger.ErrorContext(ctx, "bachs money leg requires reconciliation",
			"reference", intent.OperationReference, "leg", intent.Leg, "reason", "provider submission outcome is unproven")
		observer.gateway.OpenReconciliationCase(ctx, "bachsMoneyLegOutcomeUnknown", intent.OperationReference, intent.OperationReference,
			intent.AmountMinor, 0, intent.Currency, "provider leg "+intent.Leg+" has an unproven submission and cannot be safely reissued")
		return 0, fmt.Errorf("%w: provider money leg %q requires reconciliation", interfaces.ErrProviderUnavailable, intent.Leg)
	}
	return attempt, nil
}

func (observer gatewayMoneyLegObserver) BeginMoneyLegSubmission(ctx context.Context, intent interfaces.ProviderMoneyLeg, attempt int) error {
	now := observer.gateway.Container.Now().UTC()
	return databases.RunInMoneyTransaction(ctx, observer.gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		leg, err := observer.gateway.Container.Client(transaction).ProviderMoneyLeg.Query().Where(
			providermoneyleg.OperationType(intent.OperationType), providermoneyleg.OperationReference(intent.OperationReference),
			providermoneyleg.Leg(intent.Leg),
		).ForUpdate().Only(ctx)
		if err != nil {
			return err
		}
		if !providerMoneyLegMatches(leg, intent) || leg.Status != providermoneyleg.StatusProcessing ||
			leg.Attempts != attempt || leg.SubmittedAt != nil || leg.ClaimedAt == nil ||
			!leg.ClaimedAt.Add(providerMoneyLegClaimLifetime).After(now) {
			return errProviderMoneyLegClaimed
		}
		return leg.Update().SetSubmittedAt(now).Exec(ctx)
	})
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
		if leg.ProviderID != "" && providerID != "" && leg.ProviderID != providerID {
			return fmt.Errorf("provider money leg %q has a conflicting provider ID", intent.Leg)
		}
		if leg.Status == providermoneyleg.StatusSucceeded || leg.Status == providermoneyleg.StatusFailed {
			return nil
		}
		if leg.Status == providermoneyleg.StatusReconciliationRequired && (providerID == "" || state == providermoneyleg.StatusPending) {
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
		if transfer.AmountMinor <= 0 || transfer.FeeMinor < 0 || transfer.AmountMinor > math.MaxInt64-transfer.FeeMinor {
			return fmt.Errorf("invalid saved payout amount")
		}
		gross := transfer.AmountMinor + transfer.FeeMinor
		if err := gateway.prepareProviderMoneyLeg(ctx, transaction, interfaces.ProviderMoneyLeg{
			OperationType: "payout", OperationReference: transfer.Reference, Provider: transfer.Provider, Leg: "collect",
			IdempotencyKey: transfer.Reference + ":collect", SourceRef: transfer.SourceWalletRef, DestinationRef: "platform",
			AmountMinor: gross, Currency: transfer.Currency,
		}); err != nil {
			return err
		}
		if err := gateway.prepareProviderMoneyLeg(ctx, transaction, interfaces.ProviderMoneyLeg{
			OperationType: "payout", OperationReference: transfer.Reference, Provider: transfer.Provider, Leg: "compensate",
			IdempotencyKey: transfer.Reference + ":compensate", SourceRef: "platform", DestinationRef: transfer.SourceWalletRef,
			AmountMinor: gross, FeeMinor: transfer.FeeMinor, Currency: transfer.Currency,
		}); err != nil {
			return err
		}
	} else if transfer.ConnectedAccountID != "" {
		if transfer.AmountMinor <= 0 || transfer.FeeMinor < 0 || transfer.AmountMinor > math.MaxInt64-transfer.FeeMinor {
			return fmt.Errorf("invalid connected-account payout context")
		}
	}
	source := "platform"
	if transfer.ConnectedAccountID != "" {
		source = transfer.ConnectedAccountID
	}
	return gateway.prepareProviderMoneyLeg(ctx, transaction, interfaces.ProviderMoneyLeg{
		OperationType: "payout", OperationReference: transfer.Reference, Provider: transfer.Provider, Leg: "payout",
		IdempotencyKey: transfer.Reference, SourceRef: source, DestinationRef: transfer.ProviderDestinationID,
		AmountMinor: transfer.AmountMinor, FeeMinor: transfer.FeeMinor, Currency: transfer.Currency,
	})
}
