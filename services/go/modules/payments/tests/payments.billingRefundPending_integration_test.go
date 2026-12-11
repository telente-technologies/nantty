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

func TestPendingBillingRefundRejectsMismatchedProviderRefundID(t *testing.T) {
	skipIntegrationWhenShort(t)
	harness, gateway := startBillingRefundHarness(t)
	harness.Flutterwave.RefundStatus = "pending"
	ctx := context.Background()
	request := paymentservices.PartialBillingRefund{BillingReference: "sub-charge-1", Reference: "verification-share:case-mismatch", AmountMinor: 450_000, Currency: "NGN"}

	result, err := gateway.RefundBillingSubscriptionPartially(ctx, request)
	if !errors.Is(err, paymentservices.ErrBillingRefundPending) || result.ProviderRefundId == "" {
		t.Fatalf("expected a pending refund with an ID: %+v err=%v", result, err)
	}
	originalID := harness.Flutterwave.Refunds[0]["id"]
	harness.Flutterwave.Refunds[0]["id"] = 987654321
	harness.Flutterwave.Refunds[0]["status"] = "successful"
	if _, err := gateway.RefundBillingSubscriptionPartially(ctx, request); err == nil {
		t.Fatal("a different provider refund must not resolve the pending refund")
	}
	harness.Flutterwave.Refunds[0]["id"] = originalID
	result, err = gateway.RefundBillingSubscriptionPartially(ctx, request)
	if err != nil || result.Outcome != interfaces.OutcomeSucceeded || result.ProviderRefundId == "" {
		t.Fatalf("the original refund should still reconcile: %+v err=%v", result, err)
	}
	if calls := harness.Flutterwave.CallCounts["POST /transactions"]; calls != 1 {
		t.Fatalf("the mismatched lookup must not trigger another refund, got %d calls", calls)
	}
	assertLedgerHealthy(t, harness)
}

func TestMissingAmbiguousBillingRefundIsNotResent(t *testing.T) {
	skipIntegrationWhenShort(t)
	harness, gateway := startBillingRefundHarness(t)
	harness.Flutterwave.LoseNextRefundReply = true
	ctx := context.Background()
	request := paymentservices.PartialBillingRefund{BillingReference: "sub-charge-1", Reference: "verification-share:case-unknown", AmountMinor: 450_000, Currency: "NGN"}

	if _, err := gateway.RefundBillingSubscriptionPartially(ctx, request); err == nil {
		t.Fatal("a lost provider response must remain unresolved")
	}
	refunds := harness.Flutterwave.Refunds
	harness.Flutterwave.Refunds = nil
	if _, err := gateway.RefundBillingSubscriptionPartially(ctx, request); err == nil {
		t.Fatal("an absent lookup cannot prove the original refund was not accepted")
	}
	harness.Flutterwave.Refunds = refunds
	if calls := harness.Flutterwave.CallCounts["POST /transactions"]; calls != 1 {
		t.Fatalf("ambiguous refund must not be sent twice, got %d calls", calls)
	}
	result, err := gateway.RefundBillingSubscriptionPartially(ctx, request)
	if err != nil || result.Outcome != interfaces.OutcomeSucceeded {
		t.Fatalf("later reconciliation must adopt the original refund: %+v err=%v", result, err)
	}
}
