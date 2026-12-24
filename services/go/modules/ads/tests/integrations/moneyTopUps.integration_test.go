package integrations_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"nantty/modules/ads/src/integrations"
	"nantty/modules/ads/src/interfaces"
)

func TestNewTopUpRequiresActiveProvider(t *testing.T) {
	for _, provider := range []string{"", "flutterwave", "unknown", "bachs"} {
		t.Run("provider_"+provider, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{"id": "topup-1", "reference": "ref-1", "provider": provider, "status": "pending", "checkoutUrl": "https://checkout.bachs.io/c/1"})
			}))
			defer server.Close()
			gateway := integrations.HttpMoneyTopUpGateway{BaseUrl: server.URL, Http: server.Client()}
			started, err := gateway.StartTopUp(context.Background(), interfaces.TopUpStartRequest{AdAccountId: "account-1"})
			if provider == "bachs" {
				if err != nil || started.Provider != provider {
					t.Fatalf("active checkout: %v %v", started, err)
				}
			} else if err == nil || started.CheckoutUrl != "" {
				t.Fatalf("unexpected checkout for %q: %v %v", provider, started, err)
			}
			historical, err := gateway.ReadTopUp(context.Background(), "account-1", "ref-1")
			if err != nil || historical.Status != "pending" {
				t.Fatalf("historical read: %v %v", historical, err)
			}
		})
	}
}
