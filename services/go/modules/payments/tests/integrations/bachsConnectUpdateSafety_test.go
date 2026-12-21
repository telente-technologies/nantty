package integrations_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"nantty/modules/payments/src/interfaces"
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
