package integrations

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestConnectedAccountCapabilityWrites(t *testing.T) {
	for _, country := range []string{"NG", "GH"} {
		for _, existing := range []bool{false, true} {
			t.Run(country+"/"+map[bool]string{false: "create", true: "update"}[existing], func(t *testing.T) {
				calls := 0
				server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
					calls++
					var body map[string]any
					if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
						t.Error(err)
					}
					payouts := map[string]any{"requested": true}
					if country != "NG" {
						payouts["international"] = true
					}
					want := map[string]any{"payouts": payouts, "platform_transfers": map[string]any{"requested": true}}
					if country == "NG" {
						want["ngn_virtual_accounts"] = map[string]any{"requested": true}
					}
					if !reflect.DeepEqual(body["capabilities"], want) || body["configuration"] != nil {
						t.Errorf("exact capability request: %v, want %v", body, want)
					}
					path, key := "/v1/accounts", "account:user-1"
					if existing {
						path, key = "/v1/accounts/acct_existing", "account-international:acct_existing"
					}
					if request.Method != http.MethodPost || request.URL.Path != path || request.Header.Get("Idempotency-Key") != key {
						t.Errorf("account write routing/idempotency changed: %s %s %v", request.Method, request.URL.Path, request.Header)
					}
					writer.Header().Set("Content-Type", "application/json")
					_, _ = writer.Write([]byte(`{"id":"acct_created"}`))
				}))
				t.Cleanup(server.Close)
				provider, err := NewBachsProvider(BachsSettings{
					Environment: BachsSandbox, SecretKey: "sk_sandbox_test", BaseUrl: server.URL, SupportedCurrencies: []string{"NGN", "USD"},
				})
				if err != nil {
					t.Fatal(err)
				}
				owner := bachsAccountOwner{UserId: "user-1", Email: "ada@example.com", Country: country}
				if existing {
					owner.AccountId = "acct_existing"
				}
				id, err := provider.ensureConnectedAccount(context.Background(), owner)
				if err != nil || id == "" {
					t.Fatalf("connected account: %q %v", id, err)
				}
				if existing && (id != owner.AccountId || (country == "NG" && calls != 0)) {
					t.Fatal("existing account ID must remain immutable and domestic reuse must not write")
				}
				if (!existing || country != "NG") && calls != 1 {
					t.Fatalf("expected one account write, got %d", calls)
				}
			})
		}
	}
}
