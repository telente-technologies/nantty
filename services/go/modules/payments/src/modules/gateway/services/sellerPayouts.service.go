package services

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"time"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/payouttransfer"
	"nantty/modules/payments/src/generated/ent/providermoneyleg"
	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/integrations/providerHttp"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/modules/gateway/models"
)

var providerTransferReferencePattern = regexp.MustCompile(`^[a-z0-9_-]{16,100}$`)

const PayoutTransferMissing = "missing"

type PayoutTransferStatus struct {
	Reference string
	Status    string
}

func (gateway *PaymentGateway) QuotePayoutFee(currency string, amountMinor int64) (int64, error) {
	provider, err := gateway.Container.DefaultPayouts()
	if err != nil {
		return 0, err
	}
	fee, err := provider.QuotePayoutFee(currency, amountMinor)
	if errors.Is(err, interfaces.ErrCurrencyNotSupported) {
		return 0, ErrCurrencyNotSupported
	}
	return fee, err
}

func (gateway *PaymentGateway) ReadProviderAvailableBalanceForUser(ctx context.Context, userId string, currency string) (int64, error) {
	return gateway.readUserWalletBalance(ctx, userId, currency)
}

func (gateway *PaymentGateway) InitiateSellerPayout(ctx context.Context, instruction models.SellerPayoutInstruction) (PayoutTransferStatus, error) {
	var prepared PayoutTransferStatus
	err := databases.RunInMoneyTransaction(ctx, gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		var prepareErr error
		prepared, prepareErr = gateway.PrepareSellerPayoutInTransaction(ctx, transaction, instruction)
		return prepareErr
	})
	if err != nil {
		return PayoutTransferStatus{}, err
	}
	return gateway.SendPreparedSellerPayout(ctx, prepared.Reference)
}

func (gateway *PaymentGateway) PrepareSellerPayoutInTransaction(ctx context.Context, transaction *sql.Tx, instruction models.SellerPayoutInstruction) (PayoutTransferStatus, error) {
	if !providerTransferReferencePattern.MatchString(instruction.Reference) {
		return PayoutTransferStatus{}, errors.New("a payout reference must be 16 to 100 lowercase letters, digits, - or _")
	}
	client := gateway.Container.Client(transaction)
	if existing, err := client.PayoutTransfer.Query().Where(payouttransfer.Reference(instruction.Reference)).Only(ctx); err == nil {
		return PayoutTransferStatus{Reference: existing.Reference, Status: string(existing.Status)}, nil
	} else if !ent.IsNotFound(err) {
		return PayoutTransferStatus{}, err
	}
	return gateway.prepareWalletPayoutInTransaction(ctx, transaction, instruction)
}

func (gateway *PaymentGateway) SendPreparedSellerPayout(ctx context.Context, reference string) (PayoutTransferStatus, error) {
	transfer, err := gateway.Container.Client(gateway.Container.Resources.Database).PayoutTransfer.Query().Where(payouttransfer.Reference(reference)).Only(ctx)
	if err != nil {
		return PayoutTransferStatus{}, err
	}
	if transfer.Status != payouttransfer.StatusProcessing || transfer.ProviderTransferCode != "" {
		return PayoutTransferStatus{Reference: reference, Status: string(transfer.Status)}, nil
	}
	provider, err := gateway.Container.Payouts(transfer.Provider)
	if err != nil {
		return PayoutTransferStatus{}, err
	}
	if err := databases.RunInMoneyTransaction(ctx, gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		current, err := gateway.Container.Client(transaction).PayoutTransfer.Query().Where(payouttransfer.Reference(reference)).ForUpdate().Only(ctx)
		if err != nil {
			return err
		}
		if err := gateway.checkClaimedPayoutJournal(ctx, transaction, current); err != nil {
			return err
		}
		return gateway.preparePayoutMoneyLegs(ctx, transaction, current)
	}); err != nil {
		return PayoutTransferStatus{}, err
	}
	funded, err := gateway.ensureDirectPayoutFunding(ctx, transfer)
	if err != nil {
		return PayoutTransferStatus{}, err
	}
	if !funded {
		return gateway.readTransferStatus(ctx, gateway.Container.Resources.Database, reference)
	}
	return gateway.claimAndSendPayoutToProvider(ctx, provider, transfer)
}

const payoutSendClaimLifetime = 15 * time.Minute

func (gateway *PaymentGateway) claimAndSendPayoutToProvider(ctx context.Context, provider interfaces.PayoutProvider, transfer *ent.PayoutTransfer) (PayoutTransferStatus, error) {
	now := gateway.Container.Now().UTC()
	update := gateway.Container.Client(gateway.Container.Resources.Database).PayoutTransfer.Update().
		Where(payouttransfer.ID(transfer.ID), payouttransfer.StatusEQ(payouttransfer.StatusProcessing), payouttransfer.ProviderTransferCode(""))
	update.Where(payouttransfer.Or(payouttransfer.SendClaimedAtIsNil(), payouttransfer.SendClaimedAtLT(now.Add(-payoutSendClaimLifetime))))
	claimed, err := update.SetSendClaimedAt(now).Save(ctx)
	if err != nil {
		return PayoutTransferStatus{}, err
	}
	if claimed == 0 {
		return gateway.readTransferStatus(ctx, gateway.Container.Resources.Database, transfer.Reference)
	}
	return gateway.sendPayoutToProvider(ctx, provider, transfer)
}

func (gateway *PaymentGateway) sendPayoutToProvider(ctx context.Context, provider interfaces.PayoutProvider, transfer *ent.PayoutTransfer) (PayoutTransferStatus, error) {
	request := interfaces.TransferRequest{
		RecipientCode: transfer.ProviderDestinationID, ConnectedAccountID: transfer.ConnectedAccountID,
		AmountMinor: transfer.AmountMinor, FeeMinor: transfer.FeeMinor, Currency: transfer.Currency, Reference: transfer.Reference,
		Reason: "Nantty payout " + transfer.Purpose, SourceWalletRef: transfer.SourceWalletRef, LegObserver: gateway.providerMoneyLegObserver(),
	}
	if transfer.SealedDestination != nil {
		if refusal, err := gateway.completeWalletPayoutRequest(ctx, transfer, &request); err != nil || refusal != "" {
			if refusal != "" {
				if transfer.Provider == integrations.BachsProviderName {
					return gateway.failOrCompensateBachsPayout(ctx, transfer, refusal, "")
				}
				return gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{Outcome: interfaces.OutcomeFailed, FailureReason: refusal})
			}
			return PayoutTransferStatus{}, err
		}
	}
	if bachs, ok := provider.(*integrations.BachsProvider); ok {
		leg, legErr := gateway.Container.Client(gateway.Container.Resources.Database).ProviderMoneyLeg.Query().Where(
			providermoneyleg.OperationType("payout"), providermoneyleg.OperationReference(transfer.Reference), providermoneyleg.Leg("payout"),
		).Only(ctx)
		if legErr != nil && !ent.IsNotFound(legErr) {
			return PayoutTransferStatus{}, legErr
		}
		if (legErr == nil && leg.SubmittedAt != nil) || transfer.ProviderTransferCode != "" {
			recovered, verifyErr := bachs.VerifyBachsPayout(ctx, request)
			if verifyErr != nil || recovered.ProviderTransferId == "" {
				gateway.requireStaleMoneyLegReconciliation(ctx, "payout", transfer.Reference)
				gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout could not be reconciled before resubmission",
					"reference", transfer.Reference, "error", providerhttp.RedactSecrets(errorString(verifyErr)))
				return gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{Outcome: interfaces.OutcomePending})
			}
			if recovered.Outcome == interfaces.OutcomeFailed {
				return gateway.failOrCompensateBachsPayout(ctx, transfer, recovered.FailureReason, recovered.ProviderTransferId)
			}
			return gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{
				ProviderCode: recovered.ProviderTransferId, Outcome: recovered.Outcome, FailureReason: recovered.FailureReason,
			})
		}
	}
	result, err := provider.CreateTransfer(ctx, request)
	if transfer.Provider == integrations.BachsProviderName && err != nil {
		var requestError *integrations.ProviderRequestError
		if errors.As(err, &requestError) && requestError.Code == "UNSUPPORTED_BRANCH" {
			return gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{Outcome: interfaces.OutcomePending, FailureReason: requestError.Error()})
		}
		if isDefinitiveProviderRejection(err) {
			return gateway.failOrCompensateBachsPayout(ctx, transfer, truncateReason(providerhttp.RedactSecrets(err.Error())), result.ProviderTransferId)
		}
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout needs reconciliation before releasing its hold", "reference", transfer.Reference)
		return gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{ProviderCode: result.ProviderTransferId, Outcome: interfaces.OutcomePending})
	}
	if transfer.Provider == integrations.BachsProviderName && result.Outcome == interfaces.OutcomeFailed {
		return gateway.failOrCompensateBachsPayout(ctx, transfer, result.FailureReason, result.ProviderTransferId)
	}
	switch {
	case errors.Is(err, interfaces.ErrTransferNeedsOtp):
		gateway.Container.Resources.Logger.ErrorContext(ctx, "the provider asked for a transfer OTP; disable transfer OTP on the dashboard", "reference", transfer.Reference)
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
	case errors.Is(err, interfaces.ErrInsufficientProviderBalance):
		return gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{Outcome: interfaces.OutcomeFailed, FailureReason: "provider balance too low"})
	case err != nil && !isDefinitiveProviderRejection(err):
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
	case err != nil:
		vResult, vErr := provider.VerifyTransfer(ctx, transfer.Reference)
		switch {
		case vErr == nil && vResult.Outcome != interfaces.OutcomeFailed:
			return gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{ProviderCode: vResult.ProviderTransferId, Outcome: vResult.Outcome, FailureReason: vResult.FailureReason})
		case vErr == nil || isDefinitiveProviderRejection(vErr):
			return gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{Outcome: interfaces.OutcomeFailed, FailureReason: truncateReason(err.Error())})
		}
		return PayoutTransferStatus{Reference: transfer.Reference, Status: string(payouttransfer.StatusProcessing)}, nil
	}
	if result.Outcome == interfaces.OutcomeSucceeded {
		result.Outcome = interfaces.OutcomePending
	}
	return gateway.recordTransferOutcome(ctx, transfer.Reference, transferOutcome{ProviderCode: result.ProviderTransferId, Outcome: result.Outcome, FailureReason: result.FailureReason})
}

func isDefinitiveProviderRejection(err error) bool {
	if errors.Is(err, interfaces.ErrProviderNotConfigured) {
		return true
	}
	var requestError *integrations.ProviderRequestError
	return errors.As(err, &requestError) && requestError.IsDefinitiveRejection()
}

func (gateway *PaymentGateway) HandleTransferNotification(ctx context.Context, notification interfaces.WebhookNotification) error {
	transfer, err := gateway.Container.Client(gateway.Container.Resources.Database).PayoutTransfer.Query().Where(payouttransfer.Reference(notification.Reference)).Only(ctx)
	if ent.IsNotFound(err) {
		return gateway.ConfirmMovement(ctx, notification.Reference, "")
	}
	if err != nil {
		return err
	}
	return gateway.confirmTransferWithProvider(ctx, transfer, notification.EventType)
}

func (gateway *PaymentGateway) confirmTransferWithProvider(ctx context.Context, transfer *ent.PayoutTransfer, eventType string) error {
	if transfer.Status != payouttransfer.StatusProcessing {
		return nil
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
