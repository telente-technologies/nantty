package integrations_test

import (
	"context"
	"net/http"
	"testing"

	"nantty/modules/payments/src/interfaces"
)

func TestBachsDeliveryUsesAuthoritativeStatusAfterPost(t *testing.T) {
	for _, tc := range []struct {
		post, read string
		outcome interfaces.ProviderOutcome
	}{
		{"paid", "failed", interfaces.OutcomeFailed},
		{"failed", "paid", interfaces.OutcomeSucceeded},
		{"paid", "processing", interfaces.OutcomePending},
	} {
		t.Run(tc.post+"-"+tc.read, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			fake.on(http.MethodGet, "/v1/accounts/acct_destination", http.StatusOK, `{"id":"acct_destination","capabilities":{"platform_transfers":{"status":"active"}}}`)
			fake.on(http.MethodGet, "/v1/accounts/acct_destination/capabilities", http.StatusOK, `{"items":[{"name":"platform_transfers","status":"active"}]}`)
			fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
			body := func(status string) string {
				return `{"id":"tr_delivery","source":"acct_platform","destination":"acct_destination","amount":"10.00","currency":"NGN","status":"`+status+`","transfer_group":"move-1","metadata":{"reference":"move-1","leg":"deliver","final":"true"}}`
			}
			fake.on(http.MethodPost, "/v1/transfers", http.StatusCreated, body(tc.post))
			fake.on(http.MethodGet, "/v1/transfers/tr_delivery", http.StatusOK, body(tc.read))
			result, err := provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{
				FromPlatformBalance: true, ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN", Reference: "move-1",
			})
			if err != nil || result.Outcome != tc.outcome {
				t.Fatalf("authoritative status must win: %+v %v", result, err)
			}
		})
	}
}
