package payments_test

import (
	"context"
	"errors"
	"testing"

	"nantty/modules/payments/src/interfaces"
	paymentservices "nantty/modules/payments/src/modules/gateway/services"
)

func TestPendingBillingRefundIsReconciledBeforeSuccess(t *testing.T) {
	skipIntegrationWhenShort(t)
	harness, gateway := startBillingRefundHarness(t)
	harness.Flutterwave.RefundStatus = "pending"
	ctx := context.Background()
	request := paymentservices.PartialBillingRefund{BillingReference: "sub-charge-1", Reference: "verification-share:case-pending", AmountMinor: 450_000, Currency: "NGN"}

	result, err := gateway.RefundBillingSubscriptionPartially(ctx, request)
	if !errors.Is(err, paymentservices.ErrBillingRefundPending) || result.Outcome != interfaces.OutcomePending || result.ProviderRefundId == "" {
		t.Fatalf("provider pending must not be reported as success: %+v err=%v", result, err)
	}
	result, err = gateway.RefundBillingSubscriptionPartially(ctx, request)
	if !errors.Is(err, paymentservices.ErrBillingRefundPending) || result.Outcome != interfaces.OutcomePending {
		t.Fatalf("a pending lookup must remain pending: %+v err=%v", result, err)
	}

	// A temporarily absent lookup must not trigger a second refund after a pending response.
	refunds := harness.Flutterwave.Refunds
	harness.Flutterwave.Refunds = nil
	_, err = gateway.RefundBillingSubscriptionPartially(ctx, request)
	if !errors.Is(err, paymentservices.ErrBillingRefundPending) {
		t.Fatalf("missing pending refund must not be resent: %v", err)
	}
	harness.Flutterwave.Refunds = refunds
	if _, _, ok := harness.Flutterwave.RefundWebhookForCharge("sub-charge-1", "successful"); !ok {
		t.Fatal("expected the pending provider refund")
	}
	result, err = gateway.RefundBillingSubscriptionPartially(ctx, request)
	if err != nil || result.Outcome != interfaces.OutcomeSucceeded {
		t.Fatalf("a confirmed refund must succeed: %+v err=%v", result, err)
	}
	if calls := harness.Flutterwave.CallCounts["POST /transactions"]; calls != 1 {
		t.Fatalf("expected exactly one provider refund, got %d", calls)
	}
	assertLedgerHealthy(t, harness)
}

func TestPendingFullBillingRefundCanResolveToFailure(t *testing.T) {
	skipIntegrationWhenShort(t)
	harness, gateway := startBillingRefundHarness(t)
	harness.Flutterwave.RefundStatus = "pending"
	ctx := context.Background()

	_, err := gateway.RefundBillingSubscriptionCharge(ctx, "sub-charge-1", "verification-refund:case-pending-failure", "verification rejected")
	if !errors.Is(err, paymentservices.ErrBillingRefundPending) {
		t.Fatalf("full refund must remain pending: %v", err)
	}
	if _, _, ok := harness.Flutterwave.RefundWebhookForCharge("sub-charge-1", "failed"); !ok {
		t.Fatal("expected the pending provider refund")
	}
	result, err := gateway.RefundBillingSubscriptionCharge(ctx, "sub-charge-1", "verification-refund:case-pending-failure", "verification rejected")
	if !paymentservices.IsDefinitiveProviderRejection(err) || result.Outcome != interfaces.OutcomeFailed {
		t.Fatalf("provider failure must not be reported as success: %+v err=%v", result, err)
	}
	if calls := harness.Flutterwave.CallCounts["POST /transactions"]; calls != 1 {
		t.Fatalf("expected exactly one provider refund, got %d", calls)
	}
}
