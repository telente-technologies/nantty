package integrations_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"nantty/modules/payments/src/interfaces"
)

func TestBachsSecondChargeUsesItsOwnVerifiedCheckout(t *testing.T) {
	for _, reference := range []string{"chk-ref-1", "another-reference"} {
		t.Run(reference, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			fake.on(http.MethodGet, "/v1/checkout-sessions/chk_1", http.StatusOK, bachsCheckout("completed", "succeeded", "card_verification"))
			secondCheckout := strings.NewReplacer("chk_1", "chk_2", "pay_1", "pay_2", "chk-ref-1", reference).Replace(bachsCheckout("completed", "succeeded", "card_verification"))
			secondPayment := strings.NewReplacer("chk_1", "chk_2", "pay_1", "pay_2").Replace(bachsPayment("succeeded", "750.50", "0.00"))
			fake.on(http.MethodGet, "/v1/checkout-sessions/chk_2", http.StatusOK, secondCheckout)
			fake.on(http.MethodGet, "/v1/payments/pay_2", http.StatusOK, secondPayment)
			verification, err := provider.VerifyCharge(context.Background(), interfaces.ChargeLookup{Reference: "chk-ref-1", ProviderCheckoutId: "chk_1", ProviderChargeId: "pay_2"})
			if reference != "chk-ref-1" {
				if err == nil {
					t.Fatal("a second checkout for another reference must be rejected")
				}
				return
			}
			if err != nil || verification.Outcome != interfaces.OutcomeSucceeded || verification.ProviderChargeId != "pay_2" {
				t.Fatalf("the independently verified second charge must be available for refund: %+v %v", verification, err)
			}
		})
	}
}
