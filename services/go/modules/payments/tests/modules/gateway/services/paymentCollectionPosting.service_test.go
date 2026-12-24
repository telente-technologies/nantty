package services_test

import (
	"context"
	"errors"
	"math"
	"net/http"
	"testing"

	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/modules/gateway/services"
	"nantty/platform/httpserver"
)

func TestProviderFeeMustFitVerifiedChargeAndSellerProceeds(t *testing.T) {
	intent := &ent.PaymentIntent{AmountMinor: 10_000}
	cases := []struct {
		name string
		fee  int64
		want bool
	}{
		{name: "zero fee", fee: 0, want: true},
		{name: "fee equals amount", fee: 10_000, want: true},
		{name: "negative rebate", fee: -1, want: false},
		{name: "fee exceeds gross", fee: 10_001, want: false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := services.ValidProviderFeeForIntent(intent, test.fee, intent.AmountMinor); got != test.want {
				t.Fatalf("ValidProviderFeeForIntent(%d) = %v, want %v", test.fee, got, test.want)
			}
		})
	}

	connected := &ent.PaymentIntent{AmountMinor: 10_000, PlatformFeeMinor: 1_000, ConnectedAccountID: "sub", BeneficiaryUserID: "seller"}
	if services.ValidProviderFeeForIntent(connected, 9_001, connected.AmountMinor) {
		t.Fatal("provider fee above gross less platform fee must not create negative seller proceeds")
	}
	if !services.ValidProviderFeeForIntent(connected, 9_000, connected.AmountMinor) {
		t.Fatal("provider fee equal to gross less platform fee leaves zero seller proceeds and is valid")
	}
}

func TestStoreFeeRoundedUpAvoidsOverflowForLargeVerifiedQuantityPrice(t *testing.T) {
	cases := []struct {
		price, basisPoints, want int64
	}{
		{price: 100_000, basisPoints: 300, want: 3_000},
		{price: 1, basisPoints: 1, want: 1},
		{price: math.MaxInt64, basisPoints: 9_999, want: 9_222_449_699_651_090_330},
	}
	for _, testCase := range cases {
		if got := services.StoreFeeRoundedUp(testCase.price, testCase.basisPoints); got != testCase.want {
			t.Fatalf("StoreFeeRoundedUp(%d, %d) = %d, want %d", testCase.price, testCase.basisPoints, got, testCase.want)
		}
	}
}

func TestPartialGooglePlayRefundFailsClosedBeforeChangingPurchase(t *testing.T) {
	gateway := services.NewPaymentGateway(nil)
	err := gateway.ApplyVerifiedStoreRefund(context.Background(), "google_play", interfaces.StoreRefundNotification{
		NotificationId: "partial-refund", StoreTransactionId: "order-1", RefundType: 2,
	})
	var apiError *httpserver.ApiError
	if !errors.As(err, &apiError) || apiError.Status != http.StatusServiceUnavailable || apiError.Code != "PARTIAL_STORE_REFUND_REQUIRES_RECONCILIATION" {
		t.Fatalf("partial refund should be explicitly deferred without mutating a full purchase: %v", err)
	}
}

func TestLateChargeMustMatchIntentAmountCurrencyAndProviderCharge(t *testing.T) {
	intent := &ent.PaymentIntent{AmountMinor: 10_000, Currency: "NGN"}
	verification := interfaces.ChargeVerification{AmountMinor: 10_000, Currency: "NGN", ProviderChargeId: "charge-1"}
	if !services.LateChargeMatchesIntent(intent, verification, "charge-1") {
		t.Fatal("matching late charge should be refundable")
	}
	for _, test := range []struct {
		name string
		edit func(*interfaces.ChargeVerification)
	}{
		{name: "amount mismatch", edit: func(v *interfaces.ChargeVerification) { v.AmountMinor++ }},
		{name: "currency mismatch", edit: func(v *interfaces.ChargeVerification) { v.Currency = "USD" }},
		{name: "provider charge mismatch", edit: func(v *interfaces.ChargeVerification) { v.ProviderChargeId = "other" }},
		{name: "negative provider fee", edit: func(v *interfaces.ChargeVerification) { v.ProviderFeeMinor = -1 }},
		{name: "over-rebate", edit: func(v *interfaces.ChargeVerification) { v.ProviderFeeMinor = v.AmountMinor + 1 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			invalid := verification
			test.edit(&invalid)
			if services.LateChargeMatchesIntent(intent, invalid, "charge-1") {
				t.Fatal("invalid late charge must not be recorded or refunded")
			}
		})
	}
}
