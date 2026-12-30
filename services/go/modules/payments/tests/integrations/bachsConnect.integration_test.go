package integrations_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/interfaces"
)

func TestBachsConnectCreatesCurrentCapabilitiesAndFreshBvnPerson(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodPost, "/v1/accounts", http.StatusCreated, `{"id":"acct_1"}`)
	fake.on(http.MethodGet, "/v1/accounts/acct_1/persons", http.StatusOK, `{"items":[],"total":0}`)
	fake.on(http.MethodPost, "/v1/accounts/acct_1/persons", http.StatusCreated, `{"id":"per_1","bvn_provided":true}`)
	id, err := provider.RequestPayoutIdentityCheck(context.Background(), interfaces.PayoutIdentityRequest{
		UserId: "user-1", Email: "ada@example.com", FirstName: "Ada", LastName: "Obi", Country: " ng ", Bvn: "22212345678",
	})
	if err != nil || id != "acct_1" {
		t.Fatalf("fresh identity: %q %v", id, err)
	}
	account := fake.last(http.MethodPost, "/v1/accounts")
	wantCapabilities := map[string]any{
		"payouts": map[string]any{"requested": true}, "platform_transfers": map[string]any{"requested": true},
		"ngn_virtual_accounts": map[string]any{"requested": true},
	}
	if !reflect.DeepEqual(account.body["capabilities"], wantCapabilities) || account.body["country"] != "NG" || account.body["configuration"] != nil {
		t.Fatalf("current top-level account contract: %v", account.body)
	}
	if account.header.Get("Idempotency-Key") != "account:user-1" {
		t.Fatal("account idempotency key changed")
	}
	person := fake.last(http.MethodPost, "/v1/accounts/acct_1/persons")
	wantPerson := map[string]any{
		"first_name": "Ada", "last_name": "Obi", "email": "ada@example.com", "nationality": "NG", "bvn": "22212345678",
		"relationship": map[string]any{"representative": true, "owner": true},
	}
	if !reflect.DeepEqual(person.body, wantPerson) || person.header.Get("Idempotency-Key") != "person:acct_1" {
		t.Fatalf("person must use bvn, not legacy identity fields: %v %v", person.body, person.header)
	}
}

func TestBachsConnectRefusesUnsupportedCountryBeforeRequests(t *testing.T) {
	for _, country := range []string{"", "GH", "US", "NGA"} {
		t.Run(country, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			_, err := provider.CreateWallet(context.Background(), interfaces.WalletOwner{
				UserId: "user-1", AccountName: "Ada Obi", AliasEmail: "ada@example.com", Country: country,
			})
			if !errors.Is(err, interfaces.ErrCapabilityNotSupported) {
				t.Fatalf("NGN virtual account country must be explicit and eligible: %v", err)
			}
			_, err = provider.RequestPayoutIdentityCheck(context.Background(), interfaces.PayoutIdentityRequest{
				UserId: "user-1", Country: country, Bvn: "22212345678",
			})
			if !errors.Is(err, interfaces.ErrCapabilityNotSupported) || fake.count() != 0 {
				t.Fatalf("unsupported BVN verification must not reach Bachs: %v", err)
			}
		})
	}
}

func TestBachsConnectInternationalPayoutRequestsExcludeNgnVirtualAccounts(t *testing.T) {
	for _, existing := range []bool{false, true} {
		t.Run(fmt.Sprint(existing), func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			owner := integrations.BachsPayoutAccountOwner{
				UserID: "user-1", IdempotencyKey: "owner-key", Email: "ada@example.com", FirstName: "Ada", LastName: "Obi",
				DateOfBirth: "1990-04-12", Country: "GH", AddressLine1: "1 Main Street", City: "Accra", State: "Greater Accra",
			}
			path := "/v1/accounts"
			if existing {
				owner.AccountID, path = "acct_1", "/v1/accounts/acct_1"
			}
			fake.on(http.MethodPost, path, http.StatusOK, `{"id":"acct_1"}`)
			fake.onSequence(http.MethodGet, "/v1/accounts/acct_1/persons",
				bachsReply{http.StatusOK, `{"items":[]}`},
				bachsReply{http.StatusOK, `{"items":[{"id":"per_1","first_name":"Ada","last_name":"Obi","dob":"1990-04-12","relationship":{"representative":true,"owner":true},"verification":{"status":"verified"}}]}`})
			fake.on(http.MethodPost, "/v1/accounts/acct_1/persons", http.StatusCreated, `{"id":"per_1"}`)
			fake.on(http.MethodGet, "/v1/accounts/acct_1", http.StatusOK, `{"id":"acct_1","country":"GH","capabilities":{"payouts":{"international":true,"status":"active"}}}`)
			fake.on(http.MethodGet, "/v1/accounts/acct_1/capabilities", http.StatusOK, `{"items":[{"name":"payouts","status":"active"}]}`)
			id, err := provider.EnsurePayoutDestinationAccount(context.Background(), owner)
			if err != nil || id != "acct_1" {
				t.Fatalf("international payout account: %q %v", id, err)
			}
			sent := fake.last(http.MethodPost, path)
			want := map[string]any{
				"payouts": map[string]any{"requested": true, "international": true}, "platform_transfers": map[string]any{"requested": true},
			}
			if !reflect.DeepEqual(sent.body["capabilities"], want) {
				t.Fatalf("international capabilities must not include legacy or NGN-only names: %v", sent.body)
			}
			if !existing {
				wantResponsibilities := map[string]any{"fees": map[string]any{"collector": "platform"}, "losses": map[string]any{"collector": "platform"}}
				if !reflect.DeepEqual(sent.body["responsibilities"], wantResponsibilities) {
					t.Fatalf("responsibilities must preserve platform losses without setting the read-only collector: %v", sent.body)
				}
			}
			person := fake.last(http.MethodPost, "/v1/accounts/acct_1/persons")
			address, _ := person.body["address"].(map[string]any)
			if person.body["nationality"] != "GH" || address["country"] != "GH" || person.body["bvn"] != nil || person.header.Get("X-Account-Id") != id {
				t.Fatalf("international person country and scope: %v %v", person.body, person.header)
			}
		})
	}
}

func TestBachsPayoutOnlyOnboardingUsesScopedDestinationLink(t *testing.T) {
	fake, provider := startBachsFake(t, "acct_platform")
	path := "/v1/accounts/acct_1/account-links"
	fake.on(http.MethodPost, path, http.StatusOK, `{"account":"acct_1","url":"https://connect.bachs.io/payout_destination/acct_1","expires_at":"2026-12-15T13:00:00Z"}`)
	link, err := provider.CreatePayoutDestinationLink(context.Background(), "acct_1", "https://nantty.com/return", "https://nantty.com/refresh")
	if err != nil || link.ExpiresAt == nil {
		t.Fatalf("payout-only link: %+v %v", link, err)
	}
	sent := fake.last(http.MethodPost, path)
	if !reflect.DeepEqual(sent.body, map[string]any{
		"type": "payout_destination", "return_url": "https://nantty.com/return", "refresh_url": "https://nantty.com/refresh",
	}) || sent.header.Get("X-Account-Id") != "acct_1" {
		t.Fatalf("payout-only request must not use seller onboarding: %v %v", sent.body, sent.header)
	}
	for _, body := range []string{
		`{"account":"acct_other","url":"https://connect.bachs.io/payout_destination/acct_1"}`,
		`{"account":"acct_1","url":"https://evil.example/link"}`,
	} {
		fake.on(http.MethodPost, path, http.StatusOK, body)
		if _, err := provider.CreatePayoutDestinationLink(context.Background(), "acct_1", "https://nantty.com/return", "https://nantty.com/refresh"); !errors.Is(err, interfaces.ErrProviderUnavailable) {
			t.Fatalf("untrusted link response: %v", err)
		}
	}
}

func TestBachsCapabilityResponsesKeepLegacyNamesAndCurrentStatusSemantics(t *testing.T) {
	for _, names := range [][2]string{{"transfers", "virtual_accounts"}, {"platform_transfers", "ngn_virtual_accounts"}} {
		for _, test := range []struct {
			status, resolution string
			want               interfaces.AccountVerificationStatus
			enabled            bool
		}{
			{"active", "", interfaces.AccountVerificationVerified, true},
			{"pending", "no_resolution", interfaces.AccountVerificationPending, false},
			{"restricted", "provide_info", interfaces.AccountVerificationPending, false},
			{"restricted", "no_resolution", interfaces.AccountVerificationRejected, false},
			{"unsupported", "no_resolution", interfaces.AccountVerificationRejected, false},
			{"rejected", "contact_support", interfaces.AccountVerificationRejected, false},
			{"unrequested", "", interfaces.AccountVerificationPending, false},
		} {
			t.Run(names[0]+"/"+test.status+"/"+test.resolution, func(t *testing.T) {
				fake, provider := startBachsFake(t, "")
				fake.on(http.MethodGet, "/v1/accounts/acct_1", http.StatusOK, fmt.Sprintf(`{"id":"acct_1","is_active":true,"capabilities":{"payouts":{"status":%q}},"requirements":{"currently_due":[],"past_due":[]}}`, test.status))
				fake.on(http.MethodGet, "/v1/accounts/acct_1/persons", http.StatusOK, `{"items":[{"id":"per_1","relationship":{"representative":true,"owner":true},"verification":{"status":"verified"}}]}`)
				fake.on(http.MethodGet, "/v1/accounts/acct_1/capabilities", http.StatusOK, fmt.Sprintf(
					`{"items":[{"name":%q,"status":"active"},{"name":%q,"status":"active"},{"name":"payouts","status":%q,"status_details":[{"resolution":%q}]}]}`,
					names[0], names[1], test.status, test.resolution))
				got, err := provider.ReadAccountVerification(context.Background(), "acct_1")
				if err != nil || got.Status != test.want || got.PayoutsEnabled != test.enabled {
					t.Fatalf("capability status must not infer payout readiness: %+v %v", got, err)
				}
			})
		}
	}
}

func TestBachsCapabilityWebhooksAcceptOldAndNewNames(t *testing.T) {
	_, provider := startBachsFake(t, "")
	for _, name := range []string{"transfers", "platform_transfers", "virtual_accounts", "ngn_virtual_accounts"} {
		body := []byte(fmt.Sprintf(`{"id":"evt_1","type":"capability.updated","data":{"account":"acct_1","capability":%q,"status":"active"}}`, name))
		got, err := provider.VerifyWebhookSignatureAndParse(body, signBachsWebhook(body, bachsTestNow))
		if err != nil || got.Kind != interfaces.WebhookKindAccount || got.ProviderCustomerId != "acct_1" {
			t.Fatalf("capability webhook %s: %+v %v", name, got, err)
		}
	}
}

func TestBachsHostedIdentityBeforePayoutDestination(t *testing.T) {
	fake, provider := startBachsFake(t, "acct_platform")
	people := "/v1/accounts/acct_1/persons"
	identity := people + "/per_1/identity_link"
	destination := "/v1/accounts/acct_1/account-links"
	fake.on(http.MethodGet, people, http.StatusOK, `{"items":[{"id":"per_1","relationship":{"representative":true,"owner":true},"verification":{"status":"pending"}}]}`)
	fake.on(http.MethodPost, identity, http.StatusOK, `{"person_id":"per_1","link":"https://app.bachs.io/verify/test"}`)
	link, err := provider.CreateOnboardingLink(context.Background(), "acct_1", "https://nantty.com/return", "https://nantty.com/refresh")
	if err != nil || link.Url != "https://app.bachs.io/verify/test" || len(fake.calls("POST", destination)) != 0 {
		t.Fatalf("unverified owner must receive identity link only: %+v %v", link, err)
	}
	if fake.last("POST", identity).header.Get("X-Account-Id") != "acct_1" {
		t.Fatal("identity link must be scoped to the connected account")
	}
	fake.on(http.MethodGet, people, http.StatusOK, `{"items":[{"id":"per_1","relationship":{"representative":true,"owner":true},"verification":{"status":"verified"}}]}`)
	fake.on(http.MethodPost, destination, http.StatusOK, `{"account":"acct_1","url":"https://connect.bachs.io/payout_destination/acct_1"}`)
	link, err = provider.CreateOnboardingLink(context.Background(), "acct_1", "https://nantty.com/return", "https://nantty.com/refresh")
	if err != nil || link.Url == "" || len(fake.calls("POST", destination)) != 1 {
		t.Fatalf("verified owner must receive destination link: %+v %v", link, err)
	}
}

func TestBachsHostedIdentityRejectsUntrustedResponses(t *testing.T) {
	for _, body := range []string{
		`{"person_id":"per_other","link":"https://app.bachs.io/verify/test"}`,
		`{"person_id":"per_1","link":"https://bachs.io.evil.example/verify"}`,
		`{"person_id":"per_1","link":"https://app.bachs.io:4443/verify/test"}`,
		`{"person_id":"per_1","link":"http://app.bachs.io/verify/test"}`,
	} {
		fake, provider := startBachsFake(t, "")
		fake.on(http.MethodGet, "/v1/accounts/acct_1/persons", http.StatusOK, `{"items":[{"id":"per_1","relationship":{"representative":true,"owner":true}}]}`)
		fake.on(http.MethodPost, "/v1/accounts/acct_1/persons/per_1/identity_link", http.StatusOK, body)
		_, err := provider.CreateOnboardingLink(context.Background(), "acct_1", "https://nantty.com/return", "https://nantty.com/refresh")
		if !errors.Is(err, interfaces.ErrProviderUnavailable) {
			t.Fatalf("untrusted identity link must fail closed: %v", err)
		}
	}
}
