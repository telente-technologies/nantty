package payments_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/interfaces"
)

type trackedSubscriptionProvider struct {
	interfaces.PaymentProvider
	interfaces.SubscriptionProvider
	verified []string
	disabled []string
}

func (provider *trackedSubscriptionProvider) VerifyCharge(_ context.Context, lookup interfaces.ChargeLookup) (interfaces.ChargeVerification, error) {
	provider.verified = append(provider.verified, lookup.Reference)
	return interfaces.ChargeVerification{Outcome: interfaces.OutcomeSucceeded, ProviderCustomerId: "customer-original"}, nil
}

func (provider *trackedSubscriptionProvider) DisableSubscription(_ context.Context, subscriptionCode, _ string) error {
	provider.disabled = append(provider.disabled, subscriptionCode)
	return nil
}

func TestSubscriptionOperationsUseStoredProvider(t *testing.T) {
	skipIntegrationWhenShort(t)
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	gateway := harness.Payments.Application.Gateway
	container := gateway.Container
	original := &trackedSubscriptionProvider{PaymentProvider: container.Providers["flutterwave"]}
	replacement := &trackedSubscriptionProvider{PaymentProvider: container.Providers["flutterwave"]}
	container.Providers["flutterwave"] = original
	container.Providers["replacement"] = replacement
	container.Settings.DefaultProvider = "replacement"
	ctx := context.Background()
	client := container.Client(harness.Database)
	row, err := client.BillingSubscription.Create().
		SetOwnerUserID(uuid.NewString()).SetPlanCode("plan").SetProvider("flutterwave").
		SetReference("sub-provider-pinned").SetProviderProductID("product").
		SetProviderSubscriptionID("subscription-original").SetEmailToken("token").Save(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if err := gateway.HandleSubscriptionChargeNotification(ctx, interfaces.WebhookNotification{Reference: row.Reference}); err != nil {
		t.Fatal(err)
	}
	if err := gateway.CancelBillingSubscription(ctx, row.Reference); err != nil {
		t.Fatal(err)
	}
	if len(original.verified) != 1 || original.verified[0] != row.Reference || len(original.disabled) != 1 || original.disabled[0] != "subscription-original" {
		t.Fatalf("original provider did not receive subscription operations: %+v", original)
	}
	if len(replacement.verified) != 0 || len(replacement.disabled) != 0 {
		t.Fatalf("default provider must not receive historical operations: %+v", replacement)
	}
	updated, err := client.BillingSubscription.Get(ctx, row.ID)
	if err != nil || updated.ProviderCustomerID != "customer-original" {
		t.Fatalf("verified customer must be saved: %+v err=%v", updated, err)
	}

	delete(container.Providers, "flutterwave")
	if err := gateway.CancelBillingSubscription(ctx, row.Reference); err == nil {
		t.Fatal("an unavailable original provider must fail rather than use the default")
	}
	if err := gateway.HandleSubscriptionChargeNotification(ctx, interfaces.WebhookNotification{Reference: row.Reference}); err == nil {
		t.Fatal("verification must fail when the original provider is unavailable")
	}
	if len(replacement.verified) != 0 || len(replacement.disabled) != 0 {
		t.Fatal("missing original provider must not trigger fallback")
	}
}
