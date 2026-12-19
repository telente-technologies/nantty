package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/constants"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/orderpayable"
	"nantty/modules/payments/src/generated/ent/paymentintent"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/modules/gateway/models"
)

func (gateway *PaymentGateway) VerifyAndSettlePaymentIntentByReference(ctx context.Context, reference string) (models.PaymentIntentView, error) {
	return gateway.verifyAndSettlePaymentIntent(ctx, reference, "")
}

func (gateway *PaymentGateway) verifyAndSettlePaymentIntent(ctx context.Context, reference, providerChargeIdHint string) (models.PaymentIntentView, error) {
	database := gateway.Container.Resources.Database
	intent, err := gateway.Container.Client(database).PaymentIntent.Query().Where(paymentintent.Reference(reference)).Only(ctx)
	if ent.IsNotFound(err) {
		return models.PaymentIntentView{}, ErrPaymentNotFound
	}
	if err != nil {
		return models.PaymentIntentView{}, err
	}
	if !isSettleable(intent.Status) {
		return gateway.refundLateChargeOnClosedIntent(ctx, intent, providerChargeIdHint)
	}
	provider, err := gateway.Container.Provider(intent.Provider)
	if err != nil {
		return models.PaymentIntentView{}, err
	}
	verification, err := provider.VerifyCharge(ctx, interfaces.ChargeLookup{Reference: reference, ProviderChargeId: providerChargeIdHint, ProviderCheckoutId: intent.ProviderCheckoutID})
	if isProviderNotFound(err) && providerChargeIdHint == "" {
		verification, err = interfaces.ChargeVerification{Reference: reference, Outcome: interfaces.OutcomePending}, nil
	}
	if err != nil {
		return models.PaymentIntentView{}, convertProviderError(err)
	}
	verification.Reference = reference
	if verification.ProviderChargeId == "" {
		verification.ProviderChargeId = providerChargeIdHint
	} else if providerChargeIdHint != "" && providerChargeIdHint != verification.ProviderChargeId {
		gateway.Container.Resources.Logger.WarnContext(ctx, "webhook charge id differs from the verified charge; keeping the verified id", "reference", reference)
	}
	if verification.Outcome == interfaces.OutcomePending {
		return ConvertPaymentIntentToView(intent), nil
	}
	if intent.Status == paymentintent.StatusCancelled && (verification.AmountMinor != intent.AmountMinor || verification.Currency != intent.Currency) {
		return ConvertPaymentIntentToView(intent), ErrPaymentAmountMismatch
	}
	if verification.Outcome == interfaces.OutcomeSucceeded && (!validProviderFee(verification.ProviderFeeMinor, verification.AmountMinor) ||
		(IsConnectedAccountCharge(intent) && (intent.PlatformFeeMinor < 0 || intent.PlatformFeeMinor > verification.AmountMinor || verification.ProviderFeeMinor > verification.AmountMinor-intent.PlatformFeeMinor))) {
		return models.PaymentIntentView{}, ErrPaymentAmountMismatch
	}
	var settled *ent.PaymentIntent
	var mismatch bool
	var duplicateRefund *RequestedRefund
	err = databases.RunInMoneyTransaction(ctx, database, func(ctx context.Context, transaction *sql.Tx) error {
		duplicateRefund = nil
		settled, mismatch, duplicateRefund, err = gateway.applyVerificationInTransaction(ctx, transaction, intent.ID.String(), verification)
		return err
	})
	if err != nil {
		return models.PaymentIntentView{}, err
	}
	if duplicateRefund != nil {
		_ = gateway.SendPendingRefundToProvider(ctx, duplicateRefund.RefundId)
	}
	if settled != nil && string(settled.Purpose) == constants.PurposeCardVerification && settled.Status == paymentintent.StatusSucceeded {
		gateway.refundCardVerificationImmediately(ctx, settled.ID)
	}
	if mismatch {
		return ConvertPaymentIntentToView(settled), ErrPaymentAmountMismatch
	}
	return ConvertPaymentIntentToView(settled), nil
}

func isSettleable(status paymentintent.Status) bool {
	return status == paymentintent.StatusPending || status == paymentintent.StatusCancelled
}

func (gateway *PaymentGateway) applyVerificationInTransaction(ctx context.Context, transaction *sql.Tx, intentId string, verification interfaces.ChargeVerification) (*ent.PaymentIntent, bool, *RequestedRefund, error) {
	intent, mismatch, err := gateway.applyVerificationToIntent(ctx, transaction, intentId, verification)
	if err == nil && intent != nil && !isSettleable(intent.Status) && verification.Outcome == interfaces.OutcomeSucceeded &&
		verification.ProviderChargeId != "" && verification.ProviderChargeId != intent.ProviderTransactionID {
		refund, err := gateway.recordLateChargeInTransaction(ctx, transaction, intent.ID, verification)
		return intent, false, refund, err
	}
	if err != nil || intent == nil || intent.Status != paymentintent.StatusSucceeded || intent.FailureReason != duplicatePaymentReason {
		return intent, mismatch, nil, err
	}
	refund, err := gateway.refundDuplicatePaymentInTransaction(ctx, transaction, intent)
	return intent, false, &refund, err
}

const duplicatePaymentReason = "duplicatePaymentRefunded"

func (gateway *PaymentGateway) applyVerificationToIntent(ctx context.Context, transaction *sql.Tx, intentId string, verification interfaces.ChargeVerification) (*ent.PaymentIntent, bool, error) {
	client := gateway.Container.Client(transaction)
	subject, err := client.PaymentIntent.Query().Where(paymentintent.Reference(verification.Reference)).Only(ctx)
	if err != nil {
		return nil, false, err
	}
	if err := lockPaymentSubject(ctx, transaction, string(subject.Purpose), subject.SubjectID); err != nil {
		return nil, false, err
	}
	intent, err := client.PaymentIntent.Query().Where(paymentintent.Reference(verification.Reference)).ForUpdate().Only(ctx)
	if err != nil {
		return nil, false, err
	}
	if intent.ID.String() != intentId {
		return nil, false, fmt.Errorf("provider returned reference %q for another payment", verification.Reference)
	}
	if !isSettleable(intent.Status) || (intent.Status == paymentintent.StatusCancelled && verification.Outcome == interfaces.OutcomeFailed) {
		return intent, false, nil
	}
	now := gateway.Container.Now().UTC()
	paidElsewhere, err := client.PaymentIntent.Query().Where(
		paymentintent.PurposeEQ(intent.Purpose), paymentintent.SubjectID(intent.SubjectID), paymentintent.StatusEQ(paymentintent.StatusSucceeded), paymentintent.IDNEQ(intent.ID),
	).Exist(ctx)
	if err != nil {
		return nil, false, err
	}
	chargeReused := false
	if verification.ProviderChargeId != "" {
		if chargeReused, err = client.PaymentIntent.Query().Where(paymentintent.Provider(intent.Provider), paymentintent.ProviderTransactionID(verification.ProviderChargeId), paymentintent.IDNEQ(intent.ID)).Exist(ctx); err != nil {
			return nil, false, err
		}
	}
	customerMatches := intent.CustomerEmail == "" || verification.CustomerEmail == "" || strings.EqualFold(intent.CustomerEmail, verification.CustomerEmail)
	feeMatches := verification.Outcome != interfaces.OutcomeSucceeded || ValidProviderFeeForIntent(intent, verification.ProviderFeeMinor, verification.AmountMinor)
	amountMatches := verification.AmountMinor == intent.AmountMinor && verification.Currency == intent.Currency && !chargeReused && customerMatches && feeMatches
	if verification.Outcome == interfaces.OutcomeFailed || !amountMatches {
		if !amountMatches && intent.Status == paymentintent.StatusCancelled {
			return intent, true, nil
		}
		reason := verification.FailureReason
		if !amountMatches {
			reason = fmt.Sprintf("amountMismatch: provider reported %d %s", verification.AmountMinor, verification.Currency)
		}
		if !customerMatches {
			reason = "customerMismatch: the provider charge was paid by another customer"
		}
		if chargeReused {
			reason = "chargeReused: the provider charge already settled another payment"
		}
		if !feeMatches {
			reason = fmt.Sprintf("amountMismatch: provider fee %d exceeds verified charge capacity", verification.ProviderFeeMinor)
		}
		failed, err := intent.Update().Where(paymentintent.Version(intent.Version)).AddVersion(1).
			SetStatus(paymentintent.StatusFailed).SetFailureReason(truncateReason(reason)).SetFailedAt(now).
			Save(ctx)
		if err != nil {
			return nil, false, err
		}
		if !chargeReused {
			if failed, err = failed.Update().SetProviderTransactionID(verification.ProviderChargeId).Save(ctx); err != nil {
				return nil, false, err
			}
		}
		if err := gateway.notifyPurposeOfFailure(ctx, transaction, failed); err != nil {
			return nil, false, err
		}
		eventType := "payment.failed"
		if !amountMatches {
			eventType = "paymentAmountMismatch.detected"
		}
		return failed, !amountMatches, gateway.Container.Outbox.EnqueueInTransaction(ctx, transaction, eventType, failed.ID.String(), now, paymentEventData(failed))
	}
	update := intent.Update().Where(paymentintent.Version(intent.Version)).AddVersion(1).
		SetStatus(paymentintent.StatusSucceeded).SetPaidAt(now).SetProviderTransactionID(verification.ProviderChargeId).
		SetProviderFeeMinor(verification.ProviderFeeMinor).SetFailureReason("")
	if paidElsewhere {
		update.SetFailureReason(duplicatePaymentReason)
	}
	succeeded, err := update.Save(ctx)
	if err != nil {
		return nil, false, err
	}
	if err := gateway.postCollectionJournalEntries(ctx, transaction, succeeded); err != nil {
		return nil, false, err
	}
	if paidElsewhere {
		return succeeded, false, nil
	}
	handler, err := gateway.purposeHandler(string(succeeded.Purpose))
	if err != nil {
		return nil, false, err
	}
	settledPayment, err := gateway.buildSettledPayment(ctx, client, succeeded)
	if err != nil {
		return nil, false, err
	}
	settledPayment.ProviderCustomerId = verification.ProviderCustomerId
	if card := verification.Authorization; card != nil {
		settledPayment.Authorization = &models.CardAuthorizationHandoff{
			AuthorizationCode: card.AuthorizationCode, Signature: card.Signature, Brand: card.Brand, Last4: card.Last4, ExpiryMonth: card.ExpiryMonth, ExpiryYear: card.ExpiryYear, Reusable: card.Reusable,
			TokenEmail: verification.CustomerEmail,
		}
	}
	if err := gateway.recordProviderCustomerInTransaction(ctx, client, succeeded.OwnerUserID, succeeded.Provider, verification.ProviderCustomerId); err != nil {
		return nil, false, err
	}
	if string(succeeded.Purpose) == constants.PurposeSubscriptionRenewal {
		if settledPayment.BillingAuthorizationId, err = gateway.StoreBillingAuthorizationInTransaction(ctx, transaction, succeeded.OwnerUserID, succeeded.Provider, verification.ProviderCustomerId, settledPayment.Authorization); err != nil {
			return nil, false, err
		}
	}
	if err := handler.HandleSucceededPayment(ctx, transaction, settledPayment); err != nil {
		return nil, false, err
	}
	return succeeded, false, gateway.Container.Outbox.EnqueueInTransaction(ctx, transaction, "payment.succeeded", succeeded.ID.String(), now, paymentEventData(succeeded))
}

func (gateway *PaymentGateway) notifyPurposeOfFailure(ctx context.Context, transaction *sql.Tx, intent *ent.PaymentIntent) error {
	handler, err := gateway.purposeHandler(string(intent.Purpose))
	if err != nil {
		return err
	}
	payment, err := gateway.buildSettledPayment(ctx, gateway.Container.Client(transaction), intent)
	if err != nil {
		return err
	}
	return handler.HandleFailedPayment(ctx, transaction, payment)
}

func (gateway *PaymentGateway) buildSettledPayment(ctx context.Context, client *ent.Client, intent *ent.PaymentIntent) (models.SettledPayment, error) {
	payment := models.SettledPayment{
		IntentId: intent.ID, Reference: intent.Reference, Purpose: string(intent.Purpose), OwnerUserId: intent.OwnerUserID,
		SubjectId: intent.SubjectID, Provider: intent.Provider, AmountMinor: intent.AmountMinor, AppliedAmountMinor: AppliedCollectionAmount(intent), Currency: intent.Currency,
		ConnectedAccountId: intent.ConnectedAccountID, BeneficiaryUserId: intent.BeneficiaryUserID, PlatformFeeMinor: intent.PlatformFeeMinor,
		ProviderFeeMinor: intent.ProviderFeeMinor, ProviderTransactionId: intent.ProviderTransactionID, FailureReason: intent.FailureReason,
		SettledAt: gateway.Container.Now().UTC(),
	}
	if intent.Purpose != constants.PurposeOrderCheckout {
		return payment, nil
	}
	groups := checkoutGroupsOf(intent)
	query := client.OrderPayable.Query().Where(orderpayable.OrderID(intent.SubjectID))
	if len(groups) > 0 {
		query = client.OrderPayable.Query().Where(orderpayable.CheckoutID(intent.SubjectID))
		payment.GroupAllocations = models.SettleCheckoutGroups(groups, intent.ProviderFeeMinor, constants.ProviderCollectsDirectSharesOnPlatform(intent.Provider))
	}
	payables, err := query.Order(ent.Asc(orderpayable.FieldCreatedAt)).All(ctx)
	if err != nil {
		return payment, err
	}
	if len(payables) == 0 {
		return payment, errors.New("order has no registered payable")
	}
	for _, payable := range payables {
		payment.OrderPayables = append(payment.OrderPayables, ConvertOrderPayable(payable))
	}
	return payment, nil
}

func ConvertOrderPayable(payable *ent.OrderPayable) models.OrderPayable {
	return models.OrderPayable{
		CheckoutId: payable.CheckoutID, OrderId: payable.OrderID, OrderReference: payable.OrderReference, BuyerUserId: payable.BuyerUserID,
		StoreId: payable.StoreID, SellerUserId: payable.SellerUserID, AmountMinor: payable.AmountMinor, Currency: payable.Currency, ProductSummary: payable.ProductSummary,
		PaymentMode: string(payable.PaymentMode), StoreVerified: payable.StoreVerified,
	}
}

func paymentEventData(intent *ent.PaymentIntent) map[string]any {
	return map[string]any{
		"paymentId": intent.ID.String(), "reference": intent.Reference, "purpose": string(intent.Purpose), "subjectId": intent.SubjectID,
		"ownerUserId": intent.OwnerUserID, "provider": intent.Provider, "status": string(intent.Status),
		"amount": map[string]any{"amountMinor": intent.AmountMinor, "currency": intent.Currency},
	}
}

func truncateReason(reason string) string {
	if len(reason) > 300 {
		return reason[:300]
	}
	return reason
}
