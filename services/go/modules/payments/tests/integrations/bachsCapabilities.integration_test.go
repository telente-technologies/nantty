package integrations_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"nantty/modules/payments/src/interfaces"
)

func TestBachsFreshAccountOverridesStaleActivePayoutList(t *testing.T) {
	for _, status := range []string{"restricted", "pending", "unsupported", "rejected", ""} {
		t.Run(status, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			fake.on(http.MethodGet, "/v1/accounts/acct_1", http.StatusOK, fmt.Sprintf(`{"id":"acct_1","capabilities":{"payouts":{"status":%q}}}`, status))
			fake.on(http.MethodGet, "/v1/accounts/acct_1/capabilities", http.StatusOK, `{"items":[{"name":"payouts","status":"active"}]}`)
			fake.on(http.MethodGet, "/v1/accounts/acct_1/persons", http.StatusOK, `{"items":[],"total":0}`)
			got, err := provider.ReadAccountVerification(context.Background(), "acct_1")
			if err != nil || got.PayoutsEnabled || got.Status == interfaces.AccountVerificationVerified {
				t.Fatalf("stale active list must not override account state: %+v %v", got, err)
			}
		})
	}
}

func TestBachsPayoutCapabilityDoesNotProvePersonVerification(t *testing.T) {
	for _, representative := range []bool{false, true} {
		for _, status := range []string{"", "unverified", "pending", "not_required", "failed", "verified"} {
			t.Run(fmt.Sprintf("%t/%s", representative, status), func(t *testing.T) {
				fake, provider := startBachsFake(t, "")
				fake.on(http.MethodGet, "/v1/accounts/acct_1", http.StatusOK, `{"id":"acct_1","capabilities":{"payouts":{"status":"active"}}}`)
				fake.on(http.MethodGet, "/v1/accounts/acct_1/capabilities", http.StatusOK, `{"items":[{"name":"payouts","status":"active"}]}`)
				fake.on(http.MethodGet, "/v1/accounts/acct_1/persons", http.StatusOK, fmt.Sprintf(`{"items":[{"id":"per_1","relationship":{"representative":%t,"owner":%t},"verification":{"status":%q}}]}`, representative, representative, status))
				got, err := provider.ReadAccountVerification(context.Background(), "acct_1")
				if err != nil || (got.Status == interfaces.AccountVerificationVerified) != (representative && status == "verified") {
					t.Fatalf("verified representative required: %+v %v", got, err)
				}
			})
		}
	}
}

type capabilityLegObserver struct{ before, submit int }

func (observer *capabilityLegObserver) BeforeMoneyLeg(context.Context, interfaces.ProviderMoneyLeg) (int, error) {
	observer.before++
	return 1, nil
}

func (observer *capabilityLegObserver) BeginMoneyLegSubmission(context.Context, interfaces.ProviderMoneyLeg, int) error {
	observer.submit++
	return nil
}

func (observer *capabilityLegObserver) AfterMoneyLeg(context.Context, interfaces.ProviderMoneyLeg, string, string, string) error {
	return nil
}

func TestBachsRestrictedSourceDoesNotStartMoneyLeg(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/accounts/acct_source", http.StatusOK, `{"id":"acct_source","capabilities":{"platform_transfers":{"status":"restricted"}}}`)
	fake.on(http.MethodGet, "/v1/accounts/acct_source/capabilities", http.StatusOK, `{"items":[{"name":"transfers","status":"active"}]}`)
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[],"pagination":{"has_more":false}}`)
	observer := &capabilityLegObserver{}
	_, err := provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{
		FromAccountRef: "acct_source", ToPlatformBalance: true, AmountMinor: 1000, Currency: "NGN", Reference: "move-1", LegObserver: observer,
	})
	if !errors.Is(err, interfaces.ErrProviderUnavailable) || observer.before != 0 || observer.submit != 0 || len(fake.calls(http.MethodPost, "/v1/transfers")) != 0 {
		t.Fatalf("restricted source must not start a financial leg: %v %+v", err, observer)
	}
}

func TestBachsInvalidAccountEvidenceDoesNotStartTransfer(t *testing.T) {
	for _, response := range []bachsReply{
		{http.StatusNotFound, `{"error_code":"NOT_FOUND"}`},
		{http.StatusOK, `{`},
		{http.StatusOK, `{"id":"acct_other","capabilities":{"platform_transfers":{"status":"active"}}}`},
		{http.StatusOK, `{"id":"acct_1","is_active":false,"capabilities":{"platform_transfers":{"status":"active"}}}`},
	} {
		fake, provider := startBachsFake(t, "")
		fake.on(http.MethodGet, "/v1/accounts/acct_1", response.status, response.body)
		fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
		fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[],"pagination":{"has_more":false}}`)
		observer := &capabilityLegObserver{}
		_, err := provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{
			FromPlatformBalance: true, ToBarterId: "acct_1", AmountMinor: 1000, Currency: "USD", Reference: "move-1", LegObserver: observer,
		})
		if !errors.Is(err, interfaces.ErrProviderUnavailable) || isDefinitive(err) || observer.before != 0 || observer.submit != 0 || len(fake.calls(http.MethodPost, "/v1/transfers")) != 0 {
			t.Fatalf("invalid account evidence must hold safely: %v %+v", err, observer)
		}
	}
}

func TestBachsFreshCapabilityGatesConnectedMoneyWrites(t *testing.T) {
	for _, capability := range []string{"platform_transfers", "payouts"} {
		for _, status := range []string{"restricted", "pending", "unsupported", "rejected", "", "missing"} {
			t.Run(capability+"/"+status, func(t *testing.T) {
				fake, provider := startBachsFake(t, "")
				caps := `{}`
				if status != "missing" {
					caps = fmt.Sprintf(`{"%s":{"status":%q}}`, capability, status)
				}
				fake.on(http.MethodGet, "/v1/accounts/acct_1", http.StatusOK, fmt.Sprintf(`{"id":"acct_1","capabilities":%s}`, caps))
				fake.on(http.MethodGet, "/v1/accounts/acct_1/capabilities", http.StatusOK, `{"items":[{"name":"payouts","status":"active"},{"name":"transfers","status":"active"}]}`)
				fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
				fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[],"pagination":{"has_more":false}}`)
				fake.on(http.MethodGet, "/v1/payouts/destinations/dst_1", http.StatusOK, `{"id":"dst_1","account_id":"acct_1","currency":"USD","status":"approved","is_usable":true}`)
				var err error
				if capability == "platform_transfers" {
					_, err = provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{
						FromPlatformBalance: true, ToBarterId: "acct_1", AmountMinor: 1000, Currency: "USD", Reference: "move-1",
					})
				} else {
					_, err = provider.CreateTransfer(context.Background(), interfaces.TransferRequest{
						ConnectedAccountID: "acct_1", RecipientCode: "dst_1", AmountMinor: 1000, Currency: "USD", Reference: "payout-1",
					})
				}
				if !errors.Is(err, interfaces.ErrProviderUnavailable) || len(fake.calls(http.MethodPost, "/v1/transfers")) != 0 || len(fake.calls(http.MethodPost, "/v1/payouts")) != 0 {
					t.Fatalf("unconfirmed capability must hold before financial POST: %v", err)
				}
			})
		}
	}
}
