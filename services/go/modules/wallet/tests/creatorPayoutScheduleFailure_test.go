package wallet_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"nantty/modules/ledger/src/loaders"
)

func TestCreatorPayoutScheduleFailuresAreReported(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: needs Postgres")
	}
	harness := startWalletHarness(t, true)
	for _, tc := range []struct {
		name string
		raw  json.RawMessage
		err  error
	}{
		{name: "unavailable", err: errors.New("settings unavailable")},
		{name: "malformed", raw: json.RawMessage(`{"anchorUtc":`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			harness.wallet.Coins.Container.Resources.Platform = loaders.NewPlatformSettingsSourceFromFetcher(
				func(context.Context, string) (json.RawMessage, error) { return tc.raw, tc.err }, time.Minute, nil,
			)
			report := harness.wallet.Payouts.Creators.TransferCreatorEarningsToConnectedAccounts(context.Background(), "settings-failure")
			if report.Failed != 1 || report.Transferred != 0 {
				t.Fatalf("expected a reported failure without a transfer: %+v", report)
			}
		})
	}
}
