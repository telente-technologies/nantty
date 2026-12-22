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
	configureCreatorPayoutTestScheduleAt(module, "2020-01-01")
}

func configureCreatorPayoutTestScheduleAt(module *src.Module, anchor string) {
	module.Coins.Container.Resources.Platform = loaders.NewPlatformSettingsSourceFromFetcher(func(_ context.Context, key string) (json.RawMessage, error) {
		if key != "creator.payoutSchedule" {
			return nil, sql.ErrNoRows
		}
		return json.RawMessage(fmt.Sprintf(`{"anchorUtc":"%s","minimumNgnMinor":%d}`, anchor, module.Coins.Container.Settings.CreatorTransferMinimum["NGN"])), nil
	}, time.Minute, nil)
}
