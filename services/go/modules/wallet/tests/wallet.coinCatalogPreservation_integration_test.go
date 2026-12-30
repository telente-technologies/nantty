package wallet_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestCoinCatalogSeedPreservesCountryPricesAndRestoresMissingPack(t *testing.T) {
	if testing.Short() {
		t.Skip("requires PostgreSQL")
	}
	harness := startWalletHarness(t, true)
	schema := harness.wallet.Coins.Container.Settings.Money.DatabaseSchema
	table := pgx.Identifier{schema, "coin_packages"}.Sanitize()
	const custom = `{"NGN":12345,"@NG:NGN":23456}`
	tag, err := harness.Database.Exec("UPDATE "+table+" SET prices=$1::jsonb, name=$2, bonus_coins=17, active=false, sort_order=99 WHERE id=$3", custom, "Admin price", "web-coins-1")
	if err != nil {
		t.Fatal(err)
	}
	if affected, err := tag.RowsAffected(); err != nil || affected != 1 {
		t.Fatalf("update: %v %v", tag, err)
	}
	tag, err = harness.Database.Exec("DELETE FROM "+table+" WHERE id=$1", "web-coins-2")
	if err != nil {
		t.Fatal(err)
	}
	if affected, err := tag.RowsAffected(); err != nil || affected != 1 {
		t.Fatalf("delete: %v %v", tag, err)
	}
	for range 2 {
		if err := harness.wallet.Coins.Catalog.SeedDefaultCoinPackagesWhenMissing(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	var prices []byte
	var name string
	var bonus int64
	var active bool
	var order int
	if err := harness.Database.QueryRow("SELECT prices, name, bonus_coins, active, sort_order FROM "+table+" WHERE id=$1", "web-coins-1").Scan(&prices, &name, &bonus, &active, &order); err != nil {
		t.Fatal(err)
	}
	var actual map[string]int64
	if err := json.Unmarshal(prices, &actual); err != nil {
		t.Fatal(err)
	}
	if len(actual) != 2 || actual["NGN"] != 12345 || actual["@NG:NGN"] != 23456 || name != "Admin price" || bonus != 17 || active || order != 99 {
		t.Fatalf("admin configuration changed: %s %s %d %v %d", prices, name, bonus, active, order)
	}
	var restored bool
	if err := harness.Database.QueryRow("SELECT active FROM "+table+" WHERE id=$1", "web-coins-2").Scan(&restored); err != nil || !restored {
		t.Fatalf("missing default not restored: %v", err)
	}
}
