package wallet_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"nantty/modules/ledger/src/loaders"
	"nantty/modules/wallet/src"
	"time"
)

func configureCreatorPayoutTestSchedule(module *src.Module) {
	module.Coins.Container.Resources.Platform = loaders.NewPlatformSettingsSourceFromFetcher(func(_ context.Context, key string) (json.RawMessage, error) {
		if key != "creator.payoutSchedule" {
			return nil, sql.ErrNoRows
		}
		return json.RawMessage(fmt.Sprintf(`{"anchorUtc":"2020-01-01","minimumNgnMinor":%d}`, module.Coins.Container.Settings.CreatorTransferMinimum["NGN"])), nil
	}, time.Minute, nil)
}
