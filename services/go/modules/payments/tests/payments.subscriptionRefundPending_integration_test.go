package payments_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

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
