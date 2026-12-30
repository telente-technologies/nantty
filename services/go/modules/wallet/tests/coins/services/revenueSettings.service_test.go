package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"

	"nantty/modules/ledger/src/loaders"
	"nantty/modules/wallet/src/configs"
	"nantty/modules/wallet/src/container"
	"nantty/modules/wallet/src/modules/coins/services"
)

func TestCoinTransferFeeAndCashValuesFollowTheAdminRevenueSetting(t *testing.T) {
	revenue := ""
	platform := loaders.NewPlatformSettingsSourceFromFetcher(func(context.Context, string) (json.RawMessage, error) {
		return json.RawMessage(revenue), nil
	}, 0, slog.New(slog.NewTextHandler(io.Discard, nil)))
	walletContainer := &container.Container{
		Resources: loaders.MoneyModuleResources{Platform: platform},
		Settings:  configs.WalletSettings{CoinTransferFeeBps: 200, CoinCashValueMinorByCurrency: map[string]int64{"NGN": 1000}},
	}
	transfers := services.CoinTransfers{Container: walletContainer}
	ctx := context.Background()

	revenue = `not json`
	quote, err := transfers.QuoteTransfer(ctx, 100)
	if err == nil {
		t.Fatalf("unreadable fee setting must block transfers, got %+v", quote)
	}
	if walletContainer.CoinCashValuesMinor(ctx)["NGN"] != 1000 {
		t.Fatal("cash value fallback changed unexpectedly")
	}
	revenue = `{"coinTransferFeeBasisPoints":1000,"coinUnitValues":[{"amountMinor":1500,"currency":"NGN"}]}`
	quote, err = transfers.QuoteTransfer(ctx, 100)
	if err != nil || quote.FeeCoins != 10 || quote.FeePercent != 10 || walletContainer.CoinCashValuesMinor(ctx)["NGN"] != 1500 {
		t.Fatalf("a changed setting must take effect, got %+v %v", quote, err)
	}
}

func TestCoinTransferFeeFailsClosedOnSettingsFailureOrInvalidRate(t *testing.T) {
	for _, test := range []struct {
		name string
		raw  string
		err  error
	}{
		{"unavailable", "", errors.New("settings unavailable")},
		{"negative", `{"coinTransferFeeBasisPoints":-1}`, nil},
		{"excessive", `{"coinTransferFeeBasisPoints":10000}`, nil},
		{"null settings", "null", nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			platform := loaders.NewPlatformSettingsSourceFromFetcher(func(context.Context, string) (json.RawMessage, error) {
				return json.RawMessage(test.raw), test.err
			}, 0, slog.New(slog.NewTextHandler(io.Discard, nil)))
			wallet := &container.Container{Resources: loaders.MoneyModuleResources{Platform: platform}, Settings: configs.WalletSettings{CoinTransferFeeBps: 200}}
			if _, err := (services.CoinTransfers{Container: wallet}).QuoteTransfer(context.Background(), 100); err == nil {
				t.Fatal("unverified fee must not produce a quote")
			}
		})
	}
}
