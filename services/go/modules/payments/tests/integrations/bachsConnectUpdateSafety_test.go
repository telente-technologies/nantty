package integrations_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/integrations"
)

func TestBachsRejectsNonNigerianBvnBeforeAccountUpdate(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodPost, "/v1/accounts/acct_existing", http.StatusOK, `{"id":"acct_other"}`)
	_, err := provider.RequestPayoutIdentityCheck(context.Background(), interfaces.PayoutIdentityRequest{
		SubjectId: "acct_existing", Country: "GB", Bvn: "22212345678",
	})
	if !errors.Is(err, interfaces.ErrCapabilityNotSupported) {
		t.Fatalf("expected unsupported BVN rejection: %v", err)
	}
	if fake.count() != 0 {
		t.Fatal("must not continue after account mismatch")
	}
}

func TestBachsRejectsMismatchedPayoutAccountUpdate(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodPost, "/v1/accounts/acct_existing", http.StatusOK, `{"id":"acct_other"}`)
	_, err := provider.EnsurePayoutDestinationAccount(context.Background(), integrations.BachsPayoutAccountOwner{
		UserID: "user-1", AccountID: "acct_existing", IdempotencyKey: "owner-key",
		Email: "ada@example.com", FirstName: "Ada", LastName: "Obi", DateOfBirth: "1990-04-12",
		Country: "GH", AddressLine1: "1 Main Street", City: "Accra", State: "Greater Accra",
	})
	if !errors.Is(err, interfaces.ErrProviderUnavailable) {
		t.Fatalf("expected mismatched payout account rejection: %v", err)
	}
	if len(fake.calls(http.MethodGet, "/v1/accounts/acct_existing/persons")) != 0 {
		t.Fatal("must not continue after account mismatch")
	}
}
