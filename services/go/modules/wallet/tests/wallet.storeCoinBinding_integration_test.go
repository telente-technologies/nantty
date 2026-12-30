package wallet_test

import (
	"net/http"
	"testing"
)

func TestStoreCoinProductBindingCannotChangeOrBeDuplicated(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: needs Postgres")
	}
	harness := startWalletHarness(t, true)
	staff := harness.Tokens.StaffTokens("pricing-editor", "money.monetization.manage", "money.monetization.read")
	row := map[string]any{
		"name": "100 coins", "clientPlatform": "ios", "coins": 100, "bonusCoins": 0,
		"prices": map[string]int64{"USD": 99}, "countryPrices": map[string]any{},
		"storeProductId": "com.nantty.app.coins.tier1", "active": true, "sortOrder": 1, "reason": "verify store binding",
	}
	put := func(id string) int {
		response := harness.Call(http.MethodPut, "/api/v1/admin/coins/price-table/"+id, staff.AccessToken, "", row, staff.StepUp())
		return response.Status
	}
	row["coins"] = 101
	if status := put("ios-coins-1"); status != http.StatusConflict {
		t.Fatalf("changing an existing store amount: %d", status)
	}
	row["coins"] = 100
	row["bonusCoins"] = 1
	if status := put("ios-coins-1"); status != http.StatusConflict {
		t.Fatalf("changing an existing store bonus: %d", status)
	}
	row["bonusCoins"] = 0
	row["storeProductId"] = "com.nantty.app.coins.other"
	if status := put("ios-coins-1"); status != http.StatusConflict {
		t.Fatalf("changing an existing store product: %d", status)
	}
	row["storeProductId"] = "com.nantty.app.coins.tier1"
	if status := put("ios-coins-duplicate"); status != http.StatusConflict {
		t.Fatalf("duplicating a store product: %d", status)
	}
	row["createOnly"] = true
	if status := put("ios-coins-1"); status != http.StatusConflict {
		t.Fatalf("creating an existing package: %d", status)
	}
	row["storeProductId"] = "com.nantty.app.coins.tier2.new"
	if status := put("ios-coins-new"); status != http.StatusOK {
		t.Fatalf("creating a new store product: %d", status)
	}
	if status := put("ios-coins-new"); status != http.StatusConflict {
		t.Fatalf("duplicate creation: %d", status)
	}
	row["storeProductId"] = "com.nantty.app.coins.tier1"
	delete(row, "createOnly")
	if status := put("ios-coins-1"); status != http.StatusOK {
		t.Fatalf("updating non-binding fields: %d", status)
	}
}
