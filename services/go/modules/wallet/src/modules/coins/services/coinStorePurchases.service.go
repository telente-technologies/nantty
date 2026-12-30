package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	paymentconstants "nantty/modules/payments/src/constants"
	"nantty/modules/payments/src/interfaces"
	paymentmodels "nantty/modules/payments/src/modules/gateway/models"
	"nantty/modules/wallet/src/generated/ent/coinpackage"
	"nantty/modules/wallet/src/generated/ent/coinpurchase"
	"nantty/modules/wallet/src/modules/coins/dtos"
	"nantty/platform/httpserver"
)

var ErrStoreCoinQuantityInvalid = httpserver.NewApiError(http.StatusUnprocessableEntity, "STORE_COIN_QUANTITY_INVALID", "Coin purchases require exactly one store unit.")

// StoreCoinPlatform validates the store and single-unit purchase quantity.
func StoreCoinPlatform(store string, quantity int64) (coinpackage.ClientPlatform, error) {
	if quantity != 1 {
		return "", ErrStoreCoinQuantityInvalid
	}
	switch store {
	case paymentconstants.StoreAppleIap:
		return coinpackage.ClientPlatformIos, nil
	case paymentconstants.StoreGooglePlay:
		return coinpackage.ClientPlatformAndroid, nil
	default:
		return "", ErrCoinPackageNotFound
	}
}

var sourceByStore = map[string]coinpurchase.Source{paymentconstants.StoreAppleIap: coinpurchase.SourceApple, paymentconstants.StoreGooglePlay: coinpurchase.SourceGoogle}

func (purchases CoinPurchases) RedeemVerifiedStorePurchaseInTransaction(ctx context.Context, transaction *sql.Tx, userId, store string, verified interfaces.VerifiedStorePurchase) (dtos.VerifiedCoinPurchaseDto, error) {
	client := purchases.Container.Client(transaction)
	platform, err := StoreCoinPlatform(store, verified.Quantity)
	if err != nil {
		return dtos.VerifiedCoinPurchaseDto{}, err
	}
	if verified.IsSubscription {
		return dtos.VerifiedCoinPurchaseDto{}, ErrCoinPackageNotFound
	}
	table := pgx.Identifier{purchases.Container.Settings.Money.DatabaseSchema, "coin_store_sku_archive"}.Sanitize()
	var packageID string
	var coins, bonusCoins int64
	err = transaction.QueryRowContext(ctx, "SELECT package_id, coins, bonus_coins FROM "+table+" WHERE platform = $1 AND product_id = $2", string(platform), verified.ProductId).Scan(&packageID, &coins, &bonusCoins)
	if errors.Is(err, sql.ErrNoRows) {
		return dtos.VerifiedCoinPurchaseDto{}, ErrCoinPackageNotFound
	}
	if err != nil {
		return dtos.VerifiedCoinPurchaseDto{}, err
	}
	purchaseId := uuid.Must(uuid.NewV7())
	recorded, err := purchases.Container.Payments.RecordVerifiedStorePurchaseInTransaction(ctx, transaction, store, userId, paymentconstants.PurposeCoinPurchase, purchaseId.String(), verified)
	if err != nil {
		return dtos.VerifiedCoinPurchaseDto{}, err
	}
	if recorded.Replayed {
		existing, err := client.CoinPurchase.Get(ctx, uuid.MustParse(recorded.SubjectId))
		if err != nil {
			return dtos.VerifiedCoinPurchaseDto{}, err
		}
		return purchases.receiptForPurchase(ctx, transaction, existing.UserID, ConvertCoinPurchase(existing))
	}
	now := purchases.Container.Now().UTC()
	flags, err := CoinRiskRules{Container: purchases.Container}.FlagsForPurchase(ctx, transaction, userId, purchaseId)
	if err != nil {
		return dtos.VerifiedCoinPurchaseDto{}, err
	}
	purchase, err := client.CoinPurchase.Create().SetReviewStatus(ReviewStateForPurchaseFlags(flags)).SetReviewFlags(flags).SetID(purchaseId).SetUserID(userId).SetPackageID(packageID).SetCoins(coins + bonusCoins).
		SetChannel(coinpurchase.ChannelStoreIap).SetSource(sourceByStore[store]).SetProvider(store).
		SetReference(store + ":" + verified.StoreTransactionId).SetAmountMinor(recorded.PriceMinor).SetCurrency(recorded.Currency).
		SetStoreFeeMinor(recorded.StoreFeeMinor).SetStatus(coinpurchase.StatusSucceeded).SetCreditedAt(now).SetCreatedAt(now).Save(ctx)
	if err != nil {
		return dtos.VerifiedCoinPurchaseDto{}, err
	}
	lines := []ledgermodels.JournalLineRequest{
		{Account: ledgermodels.CoinSalesRevenueAccount(purchase.Currency), Direction: ledgermodels.Credit, AmountMinor: purchase.AmountMinor},
		{Account: ledgermodels.CoinsInCirculationAccount(), Direction: ledgermodels.Debit, AmountMinor: purchase.Coins},
		{Account: ledgermodels.UserSpendableCoinsAccount(userId), Direction: ledgermodels.Credit, AmountMinor: purchase.Coins},
	}
	if net := purchase.AmountMinor - purchase.StoreFeeMinor; net > 0 {
		lines = append(lines, ledgermodels.JournalLineRequest{Account: ledgermodels.PlatformProviderBalanceAccount(store, purchase.Currency), Direction: ledgermodels.Debit, AmountMinor: net})
	}
	if purchase.StoreFeeMinor > 0 {
		lines = append(lines, ledgermodels.JournalLineRequest{Account: ledgermodels.AppStoreFeeExpenseAccount(store, purchase.Currency), Direction: ledgermodels.Debit, AmountMinor: purchase.StoreFeeMinor})
	}
	if _, err := purchases.Container.Ledger.PostBalancedJournalEntry(ctx, transaction, ledgermodels.JournalEntryRequest{
		Reference: "coin-purchase:" + purchase.ID.String(), Kind: "coins.purchased", ExternalReference: verified.StoreTransactionId,
		Description: fmt.Sprintf("Bought %d coins in the app", purchase.Coins), Lines: lines,
		Metadata: map[string]any{"coinPurchaseId": purchase.ID.String(), "store": store, "storeFeeMinor": purchase.StoreFeeMinor},
	}); err != nil {
		return dtos.VerifiedCoinPurchaseDto{}, err
	}
	if err := purchases.Container.Outbox.EnqueueInTransaction(ctx, transaction, "coinPurchase.completed", purchase.ID.String(), now, coinPurchaseEventData(purchase)); err != nil {
		return dtos.VerifiedCoinPurchaseDto{}, err
	}
	return purchases.receiptForPurchase(ctx, transaction, userId, ConvertCoinPurchase(purchase))
}

func (purchases CoinPurchases) receiptForPurchase(ctx context.Context, transaction *sql.Tx, userId string, purchase dtos.CoinPurchaseDto) (dtos.VerifiedCoinPurchaseDto, error) {
	balance, err := purchases.Container.Ledger.ReadAccountBalance(ctx, transaction, ledgermodels.UserSpendableCoinsAccount(userId))
	return dtos.VerifiedCoinPurchaseDto{Status: purchase.Status, Coins: purchase.Coins, Balance: balance, Purchase: purchase}, err
}

func (purchases CoinPurchases) HandleStorePurchaseRefunded(ctx context.Context, transaction *sql.Tx, refunded paymentmodels.RefundedStorePurchase) error {
	client := purchases.Container.Client(transaction)
	purchase, err := lockCoinPurchase(ctx, client, refunded.SubjectId)
	if err != nil || purchase.Status != coinpurchase.StatusSucceeded {
		return err
	}
	clawback, err := purchases.unspentCoinsFromLedgerCredit(ctx, transaction, purchase.UserID, purchase.ID.String(), "coin-purchase:"+purchase.ID.String(), purchase.Coins)
	if err != nil {
		return err
	}
	now := purchases.Container.Now().UTC()
	refundUpdate := purchase.Update().SetStatus(coinpurchase.StatusRefunded).SetRefundedAt(now).SetClawbackShortfallCoins(clawback.ShortfallCoins)
	if clawback.ShortfallCoins > 0 && (purchase.ReviewStatus == coinpurchase.ReviewStatusNotRequired || purchase.ReviewStatus == coinpurchase.ReviewStatusReviewed) {
		refundUpdate.SetReviewStatus(coinpurchase.ReviewStatusPendingReview).SetReviewFlags(append(append([]string{}, purchase.ReviewFlags...), RuleStoreRefundAfterSpend))
	}
	if err := refundUpdate.Exec(ctx); err != nil {
		return err
	}
	lines := []ledgermodels.JournalLineRequest{
		{Account: ledgermodels.CoinSalesRevenueAccount(purchase.Currency), Direction: ledgermodels.Debit, AmountMinor: purchase.AmountMinor},
		{Account: ledgermodels.CoinsInCirculationAccount(), Direction: ledgermodels.Credit, AmountMinor: purchase.Coins},
	}
	if net := purchase.AmountMinor - purchase.StoreFeeMinor; net > 0 {
		lines = append(lines, ledgermodels.JournalLineRequest{Account: ledgermodels.PlatformProviderBalanceAccount(purchase.Provider, purchase.Currency), Direction: ledgermodels.Credit, AmountMinor: net})
	}
	if purchase.StoreFeeMinor > 0 {
		lines = append(lines, ledgermodels.JournalLineRequest{Account: ledgermodels.AppStoreFeeExpenseAccount(purchase.Provider, purchase.Currency), Direction: ledgermodels.Credit, AmountMinor: purchase.StoreFeeMinor})
	}
	if clawback.RecoveredCoins > 0 {
		lines = append(lines, ledgermodels.JournalLineRequest{Account: ledgermodels.UserSpendableCoinsAccount(purchase.UserID), Direction: ledgermodels.Debit, AmountMinor: clawback.RecoveredCoins})
	}
	if clawback.ShortfallCoins > 0 {
		lines = append(lines, ledgermodels.JournalLineRequest{Account: ledgermodels.PlatformUnrecoveredCoinClawbackAccount(), Direction: ledgermodels.Debit, AmountMinor: clawback.ShortfallCoins})
	}
	if _, err := purchases.Container.Ledger.PostBalancedJournalEntry(ctx, transaction, ledgermodels.JournalEntryRequest{
		Reference: "coin-purchase-refund:" + purchase.ID.String(), Kind: "coins.refundClawedBack", ExternalReference: refunded.StoreTransactionId,
		Description: "Store refund: coins clawed back", Lines: lines,
		Metadata: map[string]any{"clawbackSourceReference": "coin-purchase:" + purchase.ID.String(), "recoveredCoins": clawback.RecoveredCoins, "shortfallCoins": clawback.ShortfallCoins},
	}); err != nil {
		return err
	}
	if clawback.ShortfallCoins > 0 {
		if err := client.WalletRiskFlag.Create().SetUserID(purchase.UserID).SetReason("storeRefundAfterCoinsSpent").SetSubjectID(purchase.ID.String()).
			SetCoinsShortfall(clawback.ShortfallCoins).SetCreatedAt(now).Exec(ctx); err != nil {
			return err
		}
	}
	data := coinPurchaseEventData(purchase)
	data["recoveredCoins"], data["shortfallCoins"] = clawback.RecoveredCoins, clawback.ShortfallCoins
	return purchases.Container.Outbox.EnqueueInTransaction(ctx, transaction, "coinPurchase.refunded", purchase.ID.String(), now, data)
}
