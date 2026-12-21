package services

import (
	"context"
	"fmt"
	"math"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/payouttransfer"
	"nantty/modules/payments/src/generated/ent/providermoneyleg"
	"nantty/modules/payments/src/integrations"
	providerhttp "nantty/modules/payments/src/integrations/providerHttp"
	"nantty/modules/payments/src/interfaces"
)

func (gateway *PaymentGateway) compensateFailedBachsMovement(ctx context.Context, movement *ent.ProviderMovement, reason string) error {
	if movement.FromWalletRef == "" {
		return gateway.applyMovementOutcome(ctx, movement.Reference, interfaces.OutcomeFailed, reason, "")
	}
	collection, err := gateway.Container.Client(gateway.Container.Resources.Database).ProviderMoneyLeg.Query().Where(
		providermoneyleg.OperationType("movement"), providermoneyleg.OperationReference(movement.Reference), providermoneyleg.Leg("collect"),
	).Only(ctx)
	if ent.IsNotFound(err) {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs movement collection is missing; retaining the hold", "reference", movement.Reference)
		return nil
	}
	if err != nil {
		return err
	}
	if collection.Status == providermoneyleg.StatusFailed || (collection.Status == providermoneyleg.StatusIntent && collection.SubmittedAt == nil) {
		return gateway.applyMovementOutcome(ctx, movement.Reference, interfaces.OutcomeFailed, reason, "")
	}
	if collection.Status != providermoneyleg.StatusSucceeded {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs movement collection is unresolved; retaining the hold", "reference", movement.Reference, "status", collection.Status)
		return nil
	}
	if movement.ToPlatform {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs platform collection succeeded despite a failure outcome; retaining the hold", "reference", movement.Reference)
		return nil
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
	bachs, ok := wallets.(*integrations.BachsProvider)
	if !ok {
		return fmt.Errorf("bachs movement compensation provider type is unavailable")
	}
	recovered, recoverErr := bachs.VerifyBachsMovement(ctx, compensation)
	if recoverErr != nil || recovered.Outcome == interfaces.OutcomeFailed {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs movement compensation recovery is not verified",
			"reference", movement.Reference, "outcome", recovered.Outcome, "error", providerhttp.RedactSecrets(errorString(recoverErr)))
		if recoverErr == nil && recovered.Outcome == interfaces.OutcomeFailed {
			gateway.OpenReconciliationCase(ctx, "bachsMovementCompensationFailed", movement.Reference, movement.Reference,
				movement.AmountMinor, 0, movement.Currency, "provider reported a failed compensation; the original hold remains in place")
		}
		return nil
	}
	if recovered.Outcome == interfaces.OutcomeSucceeded {
		return gateway.applyMovementOutcome(ctx, movement.Reference, interfaces.OutcomeFailed, reason, recovered.ProviderTransferId)
	}
	result, err := wallets.MoveBetweenWallets(ctx, compensation)
	if err != nil {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs movement compensation remains unresolved",
			"reference", movement.Reference, "reason", providerhttp.RedactSecrets(err.Error()))
		return nil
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
	if transfer.ConnectedAccountID != "" {
		return gateway.compensateConnectedPayoutFunding(ctx, transfer, reason, providerCode)
	}
	if transfer.SourceWalletRef == "" {
		return fail()
	}
	collection, err := gateway.Container.Client(gateway.Container.Resources.Database).ProviderMoneyLeg.Query().Where(
		providermoneyleg.OperationType("payout"), providermoneyleg.OperationReference(transfer.Reference), providermoneyleg.Leg("collect"),
	).Only(ctx)
	if ent.IsNotFound(err) {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout collection is missing; retaining the payout hold", "reference", transfer.Reference)
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
	}
	if err != nil {
		return PayoutTransferStatus{}, err
	}
	switch collection.Status {
	case providermoneyleg.StatusIntent, providermoneyleg.StatusFailed:
		if collection.Status == providermoneyleg.StatusFailed || collection.SubmittedAt == nil {
			return fail()
		}
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout collection submission is unresolved; retaining the payout hold",
			"reference", transfer.Reference)
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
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
	bachs, ok := wallets.(*integrations.BachsProvider)
	if !ok {
		return PayoutTransferStatus{}, fmt.Errorf("bachs payout compensation provider type is unavailable")
	}
	recovered, recoverErr := bachs.VerifyBachsMovement(ctx, compensation)
	if recoverErr != nil || recovered.Outcome == interfaces.OutcomeFailed {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout compensation recovery is not verified",
			"reference", transfer.Reference, "outcome", recovered.Outcome, "error", providerhttp.RedactSecrets(errorString(recoverErr)))
		if recoverErr == nil && recovered.Outcome == interfaces.OutcomeFailed {
			gateway.OpenReconciliationCase(ctx, "bachsPayoutCompensationFailed", transfer.Reference, transfer.Reference,
				gross, 0, transfer.Currency, "provider reported a failed gross-amount compensation; the original hold remains in place")
		}
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
	}
	if recovered.Outcome == interfaces.OutcomeSucceeded {
		return fail()
	}
	result, err := wallets.MoveBetweenWallets(ctx, compensation)
	if err != nil {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout compensation remains unresolved",
			"reference", transfer.Reference, "reason", providerhttp.RedactSecrets(err.Error()))
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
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
