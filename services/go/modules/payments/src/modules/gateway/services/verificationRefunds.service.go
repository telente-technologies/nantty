package services

import (
	"context"
	"errors"
	"net/http"

	"nantty/modules/payments/src/constants"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/billingsubscription"
	"nantty/modules/payments/src/generated/ent/paymentintent"
	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/interfaces"
	"nantty/platform/httpserver"
)

var ErrStoreRefundNotSupported = httpserver.NewApiError(http.StatusUnprocessableEntity, "STORE_REFUND_NOT_SUPPORTED", "This store does not let us refund the purchase for you.")

type storeSubscriptionRevoker interface {
	RevokeSubscriptionWithFullRefund(ctx context.Context, purchaseToken string) error
}

func (gateway *PaymentGateway) RefundBillingSubscriptionCharge(ctx context.Context, billingReference, reference, reason string) (interfaces.RefundResult, error) {
	if reference == "" {
		return interfaces.RefundResult{}, errors.New("a refund needs an idempotency reference")
	}
	provider, err := gateway.billingRefundProvider(ctx, billingReference)
	if err != nil {
		return interfaces.RefundResult{}, err
	}
	result, err := gateway.refundBillingChargeOnce(ctx, provider, interfaces.RefundRequest{ChargeReference: billingReference, ProviderCheckoutId: gateway.billingCheckoutId(ctx, billingReference), RefundReference: reference, FullRefund: true, Reason: reason}, nil)
	if err != nil {
		return result, err
	}
	if cancelErr := gateway.CancelBillingSubscription(ctx, billingReference); cancelErr != nil && !errors.Is(cancelErr, ErrPaymentNotFound) {
		return result, cancelErr
	}
	return result, nil
}

func (gateway *PaymentGateway) billingRefundProvider(ctx context.Context, reference string) (interfaces.PaymentProvider, error) {
	row, err := gateway.Container.Client(gateway.Container.Resources.Database).BillingSubscription.Query().
		Where(billingsubscription.Reference(reference)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrPaymentNotFound
	}
	if err != nil {
		return nil, err
	}
	return gateway.Container.Provider(row.Provider)
}

// ProviderForBillingReference returns the provider persisted with the original
// payment intent or subscription checkout. It deliberately does not consult
// current configuration, which may have changed since the charge was created.
func (gateway *PaymentGateway) ProviderForBillingReference(ctx context.Context, reference string) (string, error) {
	client := gateway.Container.Client(gateway.Container.Resources.Database)
	intent, err := client.PaymentIntent.Query().Where(paymentintent.Reference(reference)).Only(ctx)
	if err == nil {
		return intent.Provider, nil
	}
	if !ent.IsNotFound(err) {
		return "", err
	}
	row, err := client.BillingSubscription.Query().Where(billingsubscription.Reference(reference)).Only(ctx)
	if err == nil {
		return row.Provider, nil
	}
	if ent.IsNotFound(err) {
		return "", ErrPaymentNotFound
	}
	return "", err
}

func IsDefinitiveProviderRejection(err error) bool {
	if errors.Is(err, errBillingRefundRejected) {
		return true
	}
	var requestError *integrations.ProviderRequestError
	return errors.As(err, &requestError) && requestError.IsDefinitiveRejection()
}

func (gateway *PaymentGateway) RevokeStoreSubscriptionWithRefund(ctx context.Context, store, purchaseToken string) error {
	if store != constants.StoreGooglePlay {
		return ErrStoreRefundNotSupported
	}
	verifier, err := gateway.Container.StoreVerifier(store)
	if err != nil {
		return err
	}
	revoker, supported := verifier.(storeSubscriptionRevoker)
	if !supported {
		return ErrStoreRefundNotSupported
	}
	return revoker.RevokeSubscriptionWithFullRefund(ctx, purchaseToken)
}

func (gateway *PaymentGateway) billingCheckoutId(ctx context.Context, billingReference string) string {
	row, err := gateway.Container.Client(gateway.Container.Resources.Database).BillingSubscription.Query().Where(billingsubscription.Reference(billingReference)).Only(ctx)
	if err != nil {
		return ""
	}
	return row.ProviderCheckoutID
}
