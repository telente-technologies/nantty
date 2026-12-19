package services

import (
	"context"
	"fmt"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/payouttransfer"
	"nantty/modules/payments/src/generated/ent/providermoneyleg"
	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/interfaces"
)

func (gateway *PaymentGateway) resumeFailedBachsPayout(ctx context.Context, transfer *ent.PayoutTransfer) (PayoutTransferStatus, bool, error) {
	if transfer.Provider != integrations.BachsProviderName || transfer.Status != payouttransfer.StatusProcessing {
		return PayoutTransferStatus{}, false, nil
	}
	leg, err := gateway.Container.Client(gateway.Container.Resources.Database).ProviderMoneyLeg.Query().Where(
		providermoneyleg.OperationType("payout"), providermoneyleg.OperationReference(transfer.Reference), providermoneyleg.Leg("payout"),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return PayoutTransferStatus{}, false, nil
	}
	if err != nil {
		return PayoutTransferStatus{}, true, err
	}
	if leg.Status != providermoneyleg.StatusFailed {
		return PayoutTransferStatus{}, false, nil
	}
	if leg.Provider != transfer.Provider || leg.AmountMinor != transfer.AmountMinor || leg.FeeMinor != transfer.FeeMinor || leg.Currency != transfer.Currency || leg.DestinationRef != transfer.ProviderDestinationID {
		return PayoutTransferStatus{}, true, fmt.Errorf("failed payout leg does not match its saved transfer")
	}
	status, err := gateway.failOrCompensateBachsPayout(ctx, transfer, leg.FailureReason, leg.ProviderID)
	return status, true, err
}

func (gateway *PaymentGateway) confirmTransferWithProvider(ctx context.Context, transfer *ent.PayoutTransfer, eventType string) error {
	if transfer.Status != payouttransfer.StatusProcessing {
		return nil
	}
	if _, handled, err := gateway.resumeFailedBachsPayout(ctx, transfer); handled {
		return err
	}
	provider, err := gateway.Container.Payouts(transfer.Provider)
	if err != nil {
		return err
	}
	var confirmed interfaces.TransferResult
	if bachs, ok := provider.(*integrations.BachsProvider); ok {
		request := interfaces.TransferRequest{RecipientCode: transfer.ProviderDestinationID, AmountMinor: transfer.AmountMinor, FeeMinor: transfer.FeeMinor,
			ConnectedAccountID: transfer.ConnectedAccountID, Currency: transfer.Currency, Reference: transfer.Reference,
			SourceWalletRef: transfer.SourceWalletRef, LegObserver: gateway.providerMoneyLegObserver()}
		if transfer.SealedDestination != nil {
			var destination sealedPayoutDestination
			if err := gateway.openSensitivePayload(*transfer.SealedDestination, &destination); err != nil {
				return err
			}
			request.BankCode, request.AccountNumber, request.BranchCode = destination.BankCode, destination.AccountNumber, destination.BranchCode
		}
		confirmed, err = bachs.VerifyBachsPayout(ctx, request)
	} else {
		confirmed, err = provider.VerifyTransfer(ctx, transfer.Reference)
	}
	if err != nil {
		if transfer.Provider == integrations.BachsProviderName {
			gateway.requireStaleMoneyLegReconciliation(ctx, "payout", transfer.Reference)
		}
		return convertProviderError(err)
	}
	if transfer.Provider == integrations.BachsProviderName && confirmed.Outcome == interfaces.OutcomeFailed {
		_, err := gateway.failOrCompensateBachsPayout(ctx, transfer, confirmed.FailureReason, confirmed.ProviderTransferId)
		return err
	}
	if confirmed.Outcome == interfaces.OutcomeFailed && eventType == "transfer.reversed" {
		confirmed.FailureReason = "transfer reversed by the bank"
		gateway.Container.Resources.Logger.WarnContext(ctx, "payout transfer reversed", "reference", transfer.Reference)
	}
	_, err = gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{ProviderCode: confirmed.ProviderTransferId, Outcome: confirmed.Outcome, FailureReason: confirmed.FailureReason})
	return err
}

func (gateway *PaymentGateway) FinalizeTransferByReferenceWithProvider(ctx context.Context, reference string) (PayoutTransferStatus, error) {
	transfer, err := gateway.Container.Client(gateway.Container.Resources.Database).PayoutTransfer.Query().Where(payouttransfer.Reference(reference)).Only(ctx)
	if ent.IsNotFound(err) {
		return PayoutTransferStatus{Reference: reference, Status: PayoutTransferMissing}, nil
	}
	if err != nil {
		return PayoutTransferStatus{}, err
	}
	if status, handled, err := gateway.resumeFailedBachsPayout(ctx, transfer); handled {
		return status, err
	}
	if transfer.Status == payouttransfer.StatusProcessing {
		if transfer.Provider == integrations.BachsProviderName && transfer.ConnectedAccountID != "" && transfer.ProviderTransferCode == "" {
			leg, legErr := gateway.Container.Client(gateway.Container.Resources.Database).ProviderMoneyLeg.Query().Where(
				providermoneyleg.OperationType("payout"), providermoneyleg.OperationReference(reference), providermoneyleg.Leg("payout"),
			).Only(ctx)
			if legErr != nil && !ent.IsNotFound(legErr) {
				return PayoutTransferStatus{}, legErr
			}
			if ent.IsNotFound(legErr) || leg.SubmittedAt == nil {
				return gateway.SendPreparedSellerPayout(ctx, reference)
			}
			if err := gateway.confirmTransferWithProvider(ctx, transfer, ""); err != nil {
				return PayoutTransferStatus{}, err
			}
			return gateway.readTransferStatus(ctx, gateway.Container.Resources.Database, reference)
		}
		if transfer.ProviderTransferCode == "" {
			provider, err := gateway.Container.Payouts(transfer.Provider)
			if err != nil {
				return PayoutTransferStatus{}, err
			}
			if _, verifyErr := provider.VerifyTransfer(ctx, transfer.Reference); verifyErr != nil {
				if !isDefinitiveProviderRejection(verifyErr) {
					return PayoutTransferStatus{Reference: reference, Status: string(transfer.Status)}, nil
				}
				return gateway.claimAndSendPayoutToProvider(ctx, provider, transfer)
			}
		}
		if err := gateway.confirmTransferWithProvider(ctx, transfer, ""); err != nil {
			return PayoutTransferStatus{}, err
		}
	}
	return gateway.readTransferStatus(ctx, gateway.Container.Resources.Database, reference)
}

func (gateway *PaymentGateway) readTransferStatus(ctx context.Context, executor databases.ExecutorQuerier, reference string) (PayoutTransferStatus, error) {
	transfer, err := gateway.Container.Client(executor).PayoutTransfer.Query().Where(payouttransfer.Reference(reference)).Only(ctx)
	if err != nil {
		return PayoutTransferStatus{}, err
	}
	return PayoutTransferStatus{Reference: reference, Status: string(transfer.Status)}, nil
}
