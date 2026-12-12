package paymentstesting_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"nantty/modules/payments/src/interfaces"
)

func TestFlutterwaveRefundMarksFailuresBeforeTheRefundRequestAsNotSubmitted(t *testing.T) {
	fake, adapter := newFakeFlutterwaveAdapter(t)
	ctx := context.Background()
	charge := fake.SeedSuccessfulCharge("billing-not-sent", 500_000, "NGN")
	fake.FailNextRequests = 3
	_, err := adapter.RefundCharge(ctx, interfaces.RefundRequest{ChargeReference: charge.TxRef, AmountMinor: 450_000, Currency: "NGN", RefundReference: "not-sent-1", Reason: "test"})
	if !errors.Is(err, interfaces.ErrRefundNotSubmitted) {
		t.Fatalf("a failed charge lookup happens before any refund is sent: %v", err)
	}
	if amounts := fake.RefundAmountsMinor(); len(amounts) != 0 {
		t.Fatalf("no refund may reach the provider: %v", amounts)
	}
	fake.FailNextRequests = 3
	_, err = adapter.RefundCharge(ctx, interfaces.RefundRequest{ProviderChargeId: strconv.FormatInt(charge.Id, 10), AmountMinor: 450_000, Currency: "NGN", RefundReference: "not-sent-2", Reason: "test"})
	if err == nil || errors.Is(err, interfaces.ErrRefundNotSubmitted) {
		t.Fatalf("a failed refund request has an unknown outcome and must not be marked unsent: %v", err)
	}
}
