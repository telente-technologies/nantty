package integrations_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"nantty/modules/payments/src/constants"
	"nantty/modules/payments/src/interfaces"
)

func TestBachsBillingCheckoutRetainsItsSavedPaymentMethod(t *testing.T) {
	for _, purpose := range []string{constants.PurposeCardVerification, constants.PurposeSubscription, constants.PurposeSubscriptionRenewal, constants.PurposeCreatorSubscription} {
		t.Run(purpose, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			fake.on(http.MethodPost, "/v1/checkout-sessions", http.StatusCreated, bachsCheckoutCreated)
			request := bachsChargeRequest()
			request.Metadata["purpose"] = purpose
			if _, err := provider.InitializeCharge(context.Background(), request); err != nil {
				t.Fatal(err)
			}
			sent := fake.last(http.MethodPost, "/v1/checkout-sessions")
			if sent.body["save_payment_method"] != true || sent.body["customer_creation"] != "always" || !reflect.DeepEqual(sent.body["payment_method_types"], []any{"NGN_CARD"}) {
				t.Fatalf("billing must explicitly collect a saved card: %v", sent.body)
			}
			fake.on(http.MethodGet, "/v1/checkout-sessions/chk_1", http.StatusOK, bachsCheckout("completed", "succeeded", purpose))
			fake.on(http.MethodGet, "/v1/payments/pay_1", http.StatusOK, bachsPayment("succeeded", "750.50", "0.00"))
			verification, err := provider.VerifyCharge(context.Background(), interfaces.ChargeLookup{Reference: request.Reference, ProviderCheckoutId: "chk_1"})
			if err != nil || verification.Authorization == nil || !verification.Authorization.Reusable || verification.ProviderCustomerId != "cust_1" {
				t.Fatalf("the verified saved method must reach Nantty billing: %+v %v", verification, err)
			}
		})
	}
}
