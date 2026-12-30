package wallet_test

import (
	"context"
	"sync"
	"testing"

	"nantty/modules/wallet/src/modules/coins/dtos"
)

func TestCoinCatalogSeedPreservesConcurrentAdminUpdate(t *testing.T) {
	if testing.Short() {
		t.Skip("requires PostgreSQL")
	}
	harness := startWalletHarness(t, true)
	ctx := context.Background()
	row := dtos.CoinPackagePriceRowDto{
		Id: "web-coins-1", Name: "Admin price", ClientPlatform: "web",
		Coins: 100, BonusCoins: 17, Prices: map[string]int64{"NGN": 12345},
		Active: false, SortOrder: 99,
	}
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make(chan error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for range 10 {
			if err := harness.wallet.Coins.Catalog.SeedDefaultCoinPackagesWhenMissing(ctx); err != nil {
				errs <- err
				return
			}
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		_, err := harness.wallet.Coins.Catalog.UpsertCoinPriceRow(ctx, row)
		if err != nil {
			errs <- err
		}
	}()
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	rows, err := harness.wallet.Coins.Catalog.ListCoinPriceTable(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, actual := range rows {
		if actual.Id != row.Id {
			continue
		}
		if actual.Name != row.Name || actual.Coins != row.Coins || actual.BonusCoins != row.BonusCoins ||
			actual.Active || actual.SortOrder != row.SortOrder || len(actual.Prices) != 1 ||
			actual.Prices["NGN"] != 12345 || len(actual.CountryPrices) != 0 {
			t.Fatalf("admin update was not preserved: %+v", actual)
		}
		return
	}
	t.Fatal("admin package missing")
}
