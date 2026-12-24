package integrations_test

import (
	"context"
	"net/http"
	"testing"

	"nantty/modules/payments/src/interfaces"
)

func TestBachsPayoutCapabilityRequiresVerifiedOwner(t *testing.T) {
	cases := []struct {
		name string
		persons string
		verified bool
	}{
		{"empty", `{"items":[]}`, false},
		{"unverified", `{"items":[{"id":"per_1","relationship":{"owner":true,"representative":true},"verification":{"status":"pending"}}]}`, false},
		{"other representative", `{"items":[{"id":"per_1","relationship":{"owner":false,"representative":true},"verification":{"status":"verified"}}]}`, false},
		{"ambiguous", `{"items":[{"id":"per_1","relationship":{"owner":true,"representative":true},"verification":{"status":"verified"}}],"total":2}`, false},
		{"verified owner", `{"items":[{"id":"per_1","relationship":{"owner":true,"representative":true},"verification":{"status":"verified"}}],"total":1}`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			fake.on(http.MethodGet, "/v1/accounts/acct_1", http.StatusOK, `{"id":"acct_1","is_active":true,"requirements":{}}`)
			fake.on(http.MethodGet, "/v1/accounts/acct_1/capabilities", http.StatusOK, `{"items":[{"name":"payouts","status":"active"}]}`)
			fake.on(http.MethodGet, "/v1/accounts/acct_1/persons", http.StatusOK, tc.persons)
			result, err := provider.ReadAccountVerification(context.Background(), "acct_1")
			if err != nil {
				t.Fatal(err)
			}
			if (result.Status == interfaces.AccountVerificationVerified) != tc.verified {
				t.Fatalf("unexpected verification status %s", result.Status)
			}
		})
	}
}
