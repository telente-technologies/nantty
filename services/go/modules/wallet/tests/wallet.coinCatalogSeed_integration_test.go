package wallet_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestCoinCatalogSeedPreservesAdminPrices(t *testing.T) {
	harness := startWalletHarness(t, true)
	schema := harness.wallet.Coins.Container.Settings.Money.DatabaseSchema
	table := pgx.Identifier{schema, "coin_packages"}.Sanitize()
	if _, err := harness.Database.Exec("UPDATE "+table+" SET prices = $1::jsonb, active = false WHERE id = $2", `{"NGN":12345}`, "web-coins-1"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := harness.wallet.Coins.Catalog.SeedDefaultCoinPackagesWhenMissing(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	var prices []byte
	var active bool
	if err := harness.Database.QueryRow("SELECT prices, active FROM "+table+" WHERE id = $1", "web-coins-1").Scan(&prices, &active); err != nil {
		t.Fatal(err)
	}
	var actual map[string]int64
	if err := json.Unmarshal(prices, &actual); err != nil {
		t.Fatal(err)
	}
	if len(actual) != 1 || actual["NGN"] != 12345 || active {
		t.Fatalf("startup changed administrator configuration: %s active=%v", prices, active)
	}
}
