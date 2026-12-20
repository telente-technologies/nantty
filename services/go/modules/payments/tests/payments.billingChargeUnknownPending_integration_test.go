package payments_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"nantty/modules/payments/src/generated/ent/paymentintent"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/modules/gateway/services"
)

func TestAmbiguousOldBillingChargeRemainsPending(t *testing.T) {
	skipIntegrationWhenShort(t)
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	gateway := harness.Payments.Application.Gateway
	ctx := context.Background()
	reference := "renewal-ambiguous-" + uuid.NewString()
	intent := gateway.Container.Client(harness.Database).PaymentIntent.Create().SetReference(reference).SetPurpose(paymentintent.PurposeSubscriptionRenewal).
		SetOwnerUserID(uuid.NewString()).SetSubjectID(uuid.NewString()).SetProvider("bachs").SetAmountMinor(1000).SetCurrency("NGN").
		SetStatus(paymentintent.StatusPending).SetMetadata([]byte(`{}`)).SetCreatedAt(gateway.Container.Now().Add(-2 * time.Hour)).SaveX(ctx)
	harness.Bachs.SetIncompletePaymentHistory(true)

	status, err := gateway.ConfirmPreviousBillingCharge(ctx, reference)
	if err != nil || status != services.BillingChargePending {
		t.Fatalf("an inconclusive provider lookup must remain pending, not permit another charge: status=%q err=%v", status, err)
	}
	stored := gateway.Container.Client(harness.Database).PaymentIntent.GetX(ctx, intent.ID)
	if stored.Status != paymentintent.StatusPending {
		t.Fatalf("inconclusive lookup changed the payment intent status to %q", stored.Status)
	}
}
