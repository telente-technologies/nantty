package services

import (
	"context"
	"database/sql"
	"net/http"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/wallet/src/generated/ent"
	"nantty/modules/wallet/src/generated/ent/coinpackage"
	"nantty/modules/wallet/src/modules/coins/dtos"
	"nantty/platform/httpserver"
)

var ErrStoreCoinPackageBinding = httpserver.NewApiError(http.StatusConflict, "STORE_COIN_PACKAGE_BINDING", "This package ID or store product is already bound. Use a new product for a different coin amount.")

func (catalog CoinCatalog) saveCoinPriceRow(ctx context.Context, row dtos.CoinPackagePriceRowDto, platform coinpackage.ClientPlatform, prices []byte) error {
	return databases.RunInMoneyTransaction(ctx, catalog.Container.Resources.Database, func(ctx context.Context, tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", int64(0x434f494e50524943)); err != nil {
			return err
		}
		client := catalog.Container.Client(tx)
		existing, err := client.CoinPackage.Get(ctx, row.Id)
		if err != nil && !ent.IsNotFound(err) {
			return err
		}
		if err == nil {
			if row.CreateOnly {
				return ErrStoreCoinPackageBinding
			}
			if existing.ClientPlatform != platform {
				return ErrStoreCoinPackageBinding
			}
			if platform != coinpackage.ClientPlatformWeb && (existing.StoreProductID != row.StoreProductId || existing.Coins != row.Coins || existing.BonusCoins != row.BonusCoins) {
				return ErrStoreCoinPackageBinding
			}
		}
		if platform != coinpackage.ClientPlatformWeb {
			count, err := client.CoinPackage.Query().Where(
				coinpackage.ClientPlatformEQ(platform), coinpackage.StoreProductID(row.StoreProductId), coinpackage.IDNEQ(row.Id),
			).Count(ctx)
			if err != nil {
				return err
			}
			if count != 0 {
				return ErrStoreCoinPackageBinding
			}
		}
		return client.CoinPackage.Create().
			SetID(row.Id).SetName(row.Name).SetClientPlatform(platform).SetPurchaseChannel(purchaseChannelForPlatform(platform)).
			SetCoins(row.Coins).SetBonusCoins(row.BonusCoins).SetPrices(prices).SetStoreProductID(row.StoreProductId).SetActive(row.Active).SetSortOrder(row.SortOrder).
			OnConflictColumns(coinpackage.FieldID).UpdateName().UpdateClientPlatform().UpdatePurchaseChannel().UpdateCoins().UpdateBonusCoins().
			UpdatePrices().UpdateStoreProductID().UpdateActive().UpdateSortOrder().UpdateUpdatedAt().Exec(ctx)
	})
}
