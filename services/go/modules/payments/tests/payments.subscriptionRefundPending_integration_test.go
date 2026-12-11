package payments_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"

	"nantty/modules/payments/src/generated/ent/paymentintent"
	"nantty/modules/payments/src/generated/ent/paymentrefund"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/interfaces"
	paymentservices "nantty/modules/payments/src/modules/gateway/services"
)

func TestSubscriptionRenewalRefundWaitsForProviderConfirmation(t *testing.T) {
	skipIntegrationWhenShort(t)
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	harness.Flutterwave.RefundStatus = "pending"
	gateway := harness.Payments.Application.Gateway
	ctx := context.Background()
	client := gateway.Container.Client(harness.Database)
	reference := "ren-" + uuid.NewString()
	charge := harness.Flutterwave.SeedSuccessfulCharge(reference, 450_000, "NGN")
	client.PaymentIntent.Create().SetReference(reference).SetPurpose(paymentintent.PurposeSubscriptionRenewal).
		SetOwnerUserID(uuid.NewString()).SetSubjectID(uuid.NewString()).SetProvider("flutterwave").
		SetProviderTransactionID(strconv.FormatInt(charge.Id, 10)).SetAmountMinor(450_000).
		SetCurrency("NGN").SetStatus(paymentintent.StatusSucceeded).SetMetadata([]byte(`{}`)).SaveX(ctx)
	request := paymentservices.SubscriptionPaymentRefund{PaymentReference: reference, Reference: "verification-share:" + uuid.NewString(), AmountMinor: 450_000, Reason: "verification rejected"}

	status, err := gateway.RefundSubscriptionPayment(ctx, request)
	if status != paymentservices.BillingChargePending || !errors.Is(err, paymentservices.ErrBillingRefundPending) {
		t.Fatalf("processing refund must not be reported as succeeded: status=%q err=%v", status, err)
	}

	status, err = gateway.RefundSubscriptionPayment(ctx, request)
	if status != paymentservices.BillingChargePending || !errors.Is(err, paymentservices.ErrBillingRefundPending) {
		t.Fatalf("retry must remain pending until confirmation: status=%q err=%v", status, err)
	}
	refund := client.PaymentRefund.Query().Where(paymentrefund.Reference(request.Reference)).OnlyX(ctx)
	if refund.ProviderRefundID == "" {
		t.Fatal("expected the provider refund id")
	}
	refund.Update().SetStatus(paymentrefund.StatusAwaitingBankDetails).SaveX(ctx)
	status, err = gateway.RefundSubscriptionPayment(ctx, request)
	if status != paymentservices.BillingChargePending || !errors.Is(err, paymentservices.ErrBillingRefundPending) {
		t.Fatalf("refund awaiting bank details must remain pending: status=%q err=%v", status, err)
	}
	if err := gateway.HandleRefundNotification(ctx, interfaces.WebhookNotification{ProviderObjectId: refund.ProviderRefundID, EventType: "refund.processed"}); err != nil {
		t.Fatal(err)
	}
	status, err = gateway.RefundSubscriptionPayment(ctx, request)
	if err != nil || status != paymentservices.BillingChargeSucceeded {
		t.Fatalf("confirmed refund must succeed: status=%q err=%v", status, err)
	}
	if calls := harness.Flutterwave.CallCount("POST /transactions"); calls != 1 {
		t.Fatalf("expected one provider refund, got %d", calls)
	}
	assertLedgerHealthy(t, harness)
}

func TestSubscriptionRefundReconcilesPendingOutcomeWithoutWebhook(t *testing.T) {
	skipIntegrationWhenShort(t)
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	harness.Flutterwave.RefundStatus = "pending"
	gateway := harness.Payments.Application.Gateway
	ctx := context.Background()
	client := gateway.Container.Client(harness.Database)
	reference := "ren-" + uuid.NewString()
	charge := harness.Flutterwave.SeedSuccessfulCharge(reference, 450_000, "NGN")
	client.PaymentIntent.Create().SetReference(reference).SetPurpose(paymentintent.PurposeSubscriptionRenewal).
		SetOwnerUserID(uuid.NewString()).SetSubjectID(uuid.NewString()).SetProvider("flutterwave").
		SetProviderTransactionID(strconv.FormatInt(charge.Id, 10)).SetAmountMinor(450_000).
		SetCurrency("NGN").SetStatus(paymentintent.StatusSucceeded).SetMetadata([]byte(`{}`)).SaveX(ctx)
	request := paymentservices.SubscriptionPaymentRefund{PaymentReference: reference, Reference: "verification-share:" + uuid.NewString(), AmountMinor: 450_000, Reason: "verification rejected"}

	if _, err := gateway.RefundSubscriptionPayment(ctx, request); !errors.Is(err, paymentservices.ErrBillingRefundPending) {
		t.Fatalf("refund must remain pending: %v", err)
	}
	refund := client.PaymentRefund.Query().Where(paymentrefund.Reference(request.Reference)).OnlyX(ctx)
	if refund.ProviderRefundID == "" {
		t.Fatal("expected a provider refund id")
	}
	originalRefundID := refund.ProviderRefundID
	if _, _, ok := harness.Flutterwave.RefundWebhookForCharge(reference, "successful"); !ok {
		t.Fatal("expected the provider refund")
	}
	providerID := harness.Flutterwave.Refunds[0]["id"]
	harness.Flutterwave.Refunds[0]["id"] = int64(999999)
	refund.Update().SetUpdatedAt(gateway.Container.Now().Add(-11 * time.Minute)).SaveX(ctx)
	if retried := gateway.RetryPendingRefunds(ctx, 10); retried != 1 {
		t.Fatalf("expected one reconciliation attempt, got %d", retried)
	}
	refund = client.PaymentRefund.GetX(ctx, refund.ID)
	if refund.Status != paymentrefund.StatusProcessing || refund.ProviderRefundID != originalRefundID {
		t.Fatalf("a different provider refund must not be adopted: status=%q providerID=%q", refund.Status, refund.ProviderRefundID)
	}
	harness.Flutterwave.Refunds[0]["id"] = providerID
	refund.Update().SetUpdatedAt(gateway.Container.Now().Add(-11 * time.Minute)).SaveX(ctx)
	if retried := gateway.RetryPendingRefunds(ctx, 10); retried != 1 {
		t.Fatalf("expected reconciliation of the original refund, got %d", retried)
	}
	status, err := gateway.RefundSubscriptionPayment(ctx, request)
	if err != nil || status != paymentservices.BillingChargeSucceeded {
		t.Fatalf("reconciled refund must succeed: status=%q err=%v", status, err)
	}
	if calls := harness.Flutterwave.CallCount("POST /transactions"); calls != 1 {
		t.Fatalf("reconciliation must not submit another refund, got %d", calls)
	}
	assertLedgerHealthy(t, harness)
}
