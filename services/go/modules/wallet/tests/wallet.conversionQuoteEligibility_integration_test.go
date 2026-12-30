package wallet_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestConversionQuoteRequiresVerifiedCreatorAndShowsPayableBreakdown(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: needs Postgres")
	}
	harness := startWalletHarness(t, true)
	user := uuid.NewString()
	token := harness.Tokens.UserAccessToken(user)
	headers := http.Header{"CloudFront-Viewer-Country": {"NG"}}
	response := harness.Call(http.MethodGet, "/api/v1/creators/earnings/convert/quote?coins=180", token, "", nil, headers)
	if response.Status != http.StatusForbidden {
		t.Fatalf("unverified quote: %d %s", response.Status, response.Raw)
	}
	harness.OnboardConnectedAccount(user, false)
	response = harness.Call(http.MethodGet, "/api/v1/creators/earnings/convert/quote?coins=180", token, "", nil, headers)
	if response.Status != http.StatusForbidden {
		t.Fatalf("seller quote without creator approval: %d %s", response.Status, response.Raw)
	}
	harness.approveCreatorProgramMember(user)
	response = harness.Call(http.MethodGet, "/api/v1/creators/earnings/convert/quote?coins=180", token, "", nil, headers)
	if response.Status != http.StatusOK {
		t.Fatalf("creator quote: %d %s", response.Status, response.Raw)
	}
	for field, amount := range map[string]float64{"cash": 180_000, "conversionFee": 0, "held": 0, "netPayable": 180_000} {
		value, ok := response.Body[field].(map[string]any)
		if !ok || value["amountMinor"] != amount || value["currency"] != "NGN" {
			t.Fatalf("%s: %v", field, response.Body[field])
		}
	}
}
