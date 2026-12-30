package payments_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/modules/gateway/services"
)

type blockingPayoutIdentityVerifier struct {
	interfaces.PaymentProvider
	interfaces.IdentityVerifier
	started chan struct{}
	release chan struct{}
}

func (provider *blockingPayoutIdentityVerifier) RequestPayoutIdentityCheck(ctx context.Context, request interfaces.PayoutIdentityRequest) (string, error) {
	close(provider.started)
	<-provider.release
	return "new_identity_reference", nil
}

func TestPayoutIdentityProviderRequestDoesNotHoldOnboardingLock(t *testing.T) {
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	container := harness.Payments.Application.Container
	container.Settings.CustomerValidationMode = "required"
	gateway := harness.Payments.Application.Gateway
	ctx := context.Background()
	user := uuid.NewString()
	harness.PreparePayoutOnboarding(user, false)
	original := container.Providers[container.Settings.DefaultProvider]
	blocking := &blockingPayoutIdentityVerifier{
		PaymentProvider:  original,
		IdentityVerifier: original.(interfaces.IdentityVerifier),
		started:          make(chan struct{}),
		release:          make(chan struct{}),
	}
	container.Providers[container.Settings.DefaultProvider] = blocking
	done := make(chan error, 1)
	go func() {
		_, err := gateway.StartBankAccountValidation(ctx, user)
		done <- err
	}()
	select {
	case <-blocking.started:
	case <-time.After(10 * time.Second):
		t.Fatal("identity provider request did not start")
	}
	changedIdentity := services.OnboardingIdentityInput{
		Role: "creator", LegalName: "Temitope Adeyemi", DateOfBirth: "1994-02-03", AddressLine1: "4 Allen Avenue",
		City: "Ikeja", State: "Lagos", IdType: "bvn", IdNumber: "33312345678",
	}
	if err := gateway.SavePayoutOnboardingIdentity(ctx, user, changedIdentity); err != nil {
		close(blocking.release)
		t.Fatalf("identity update was blocked by provider request: %v", err)
	}
	close(blocking.release)
	if err := <-done; !errors.Is(err, services.ErrBankValidationUnavailable) {
		t.Fatalf("stale provider response must not bind to changed identity: %v", err)
	}
}
