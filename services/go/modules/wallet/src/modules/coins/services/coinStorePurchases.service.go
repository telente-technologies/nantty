package services

import (
	"context"
	"database/sql"
	"fmt"
	"math"

	"github.com/google/uuid"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	paymentconstants "nantty/modules/payments/src/constants"
	"nantty/modules/payments/src/interfaces"
	paymentmodels "nantty/modules/payments/src/modules/gateway/models"
	"nantty/modules/wallet/src/generated/ent/coinpackage"
	"nantty/modules/wallet/src/generated/ent"
	"nantty/modules/wallet/src/generated/ent/coinpurchase"
	"nantty/modules/wallet/src/modules/coins/dtos"
	coinmodels "nantty/modules/wallet/src/modules/coins/models"
)

var sourceByStore = map[string]coinpurchase.Source{paymentconstants.StoreAppleIap: coinpurchase.SourceApple, paymentconstants.StoreGooglePlay: coinpurchase.SourceGoogle}

func (purchases CoinPurchases) RedeemVerifiedStorePurchaseInTransaction(ctx context.Context, transaction *sql.Tx, userId, store string, verified interfaces.VerifiedStorePurchase) (dtos.VerifiedCoinPurchaseDto, error) {
	client := purchases.Container.Client(transaction)
	platform := map[string]coinpackage.ClientPlatform{paymentconstants.StoreAppleIap: coinpackage.ClientPlatformIos, paymentconstants.StoreGooglePlay: coinpackage.ClientPlatformAndroid}[store]
	pack, err := client.CoinPackage.Query().Where(coinpackage.StoreProductID(verified.ProductId), coinpackage.PurchaseChannelEQ(coinpackage.PurchaseChannelStoreIap), coinpackage.ClientPlatformEQ(platform)).First(ctx)
	if err != nil {
		return dtos.VerifiedCoinPurchaseDto{}, ErrCoinPackageNotFound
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
	quantity := verified.Quantity
	if quantity == 0 {
		quantity = 1
	}
	if pack.Coins < 0 || pack.BonusCoins < 0 || pack.Coins > math.MaxInt64-pack.BonusCoins {
		return dtos.VerifiedCoinPurchaseDto{}, interfaces.ErrStoreReceiptInvalid
	}
	coinsPerPackage := pack.Coins + pack.BonusCoins
	if quantity < 1 || coinsPerPackage < 0 || (quantity > 0 && coinsPerPackage > math.MaxInt64/quantity) {
		return dtos.VerifiedCoinPurchaseDto{}, interfaces.ErrStoreReceiptInvalid
	}
	purchasedCoins := coinsPerPackage * quantity
	now := purchases.Container.Now().UTC()
	flags, err := CoinRiskRules{Container: purchases.Container}.FlagsForPurchase(ctx, transaction, userId, purchaseId)
	if err != nil {
		return dtos.VerifiedCoinPurchaseDto{}, err
	}
	purchase, err := client.CoinPurchase.Create().SetReviewStatus(ReviewStateForPurchaseFlags(flags)).SetReviewFlags(flags).SetID(purchaseId).SetUserID(userId).SetPackageID(pack.ID).SetCoins(purchasedCoins).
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
	if err != nil {
		return err
	}
	if !MatchesStoreRefundPurchase(purchase, refunded) {
		return interfaces.ErrStoreReceiptInvalid
	}
	if purchase.Status != coinpurchase.StatusSucceeded && purchase.Status != coinpurchase.StatusPartiallyRefunded {
		return interfaces.ErrStoreReceiptInvalid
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

func (purchases CoinPurchases) HandleStorePurchaseQuantityRefunded(ctx context.Context, transaction *sql.Tx, refunded paymentmodels.RefundedStorePurchase) error {
	if refunded.PurchasedQuantity < 1 || refunded.PreviousRefundedQuantity < 0 || refunded.CumulativeRefundedQuantity <= refunded.PreviousRefundedQuantity || refunded.CumulativeRefundedQuantity > refunded.PurchasedQuantity {
		return interfaces.ErrStoreReceiptInvalid
	}
	client := purchases.Container.Client(transaction)
	purchase, err := lockCoinPurchase(ctx, client, refunded.SubjectId)
	if err != nil {
		return err
	}
	if !MatchesStoreRefundPurchase(purchase, refunded) {
		return interfaces.ErrStoreReceiptInvalid
	}
	if purchase.Status != coinpurchase.StatusSucceeded && purchase.Status != coinpurchase.StatusPartiallyRefunded {
		return interfaces.ErrStoreReceiptInvalid
	}
	targetCoins, err := coinmodels.ProportionalCoinChargeback(refunded.CumulativeRefundedQuantity, purchase.Coins, refunded.PurchasedQuantity)
	if err != nil {
		return err
	}
	previousCoins, err := coinmodels.ProportionalCoinChargeback(refunded.PreviousRefundedQuantity, purchase.Coins, refunded.PurchasedQuantity)
	if err != nil {
		return err
	}
	coinDelta := targetCoins - previousCoins
	if coinDelta < 0 {
		return interfaces.ErrStoreReceiptInvalid
	}
	amountTarget, err := coinmodels.ProportionalCoinChargeback(refunded.CumulativeRefundedQuantity, purchase.AmountMinor, refunded.PurchasedQuantity)
	if err != nil {
		return err
	}
	amountPrevious, err := coinmodels.ProportionalCoinChargeback(refunded.PreviousRefundedQuantity, purchase.AmountMinor, refunded.PurchasedQuantity)
	if err != nil {
		return err
	}
	feeTarget, err := coinmodels.ProportionalStoreRefundFee(amountTarget, purchase.StoreFeeMinor, purchase.AmountMinor)
	if err != nil {
		return err
	}
	feePrevious, err := coinmodels.ProportionalStoreRefundFee(amountPrevious, purchase.StoreFeeMinor, purchase.AmountMinor)
	if err != nil {
		return err
	}
	refundAmount, refundFee := amountTarget-amountPrevious, feeTarget-feePrevious
	if refundAmount < 0 || refundFee < 0 || refundFee > refundAmount {
		return interfaces.ErrStoreReceiptInvalid
	}
	clawback, err := purchases.unspentCoinsFromLedgerCredit(ctx, transaction, purchase.UserID, purchase.ID.String(), "coin-purchase:"+purchase.ID.String(), purchase.Coins)
	if err != nil {
		return err
	}
	recovered := min(coinDelta, clawback.RecoveredCoins)
	shortfall := coinDelta - recovered
	if purchase.ClawbackShortfallCoins > math.MaxInt64-shortfall {
		return interfaces.ErrStoreReceiptInvalid
	}
	now := purchases.Container.Now().UTC()
	finalRefund := refunded.CumulativeRefundedQuantity == refunded.PurchasedQuantity
	update := purchase.Update().SetClawbackShortfallCoins(purchase.ClawbackShortfallCoins + shortfall)
	if finalRefund {
		update.SetStatus(coinpurchase.StatusRefunded).SetRefundedAt(now)
	} else {
		update.SetStatus(coinpurchase.StatusPartiallyRefunded)
	}
	if shortfall > 0 && (purchase.ReviewStatus == coinpurchase.ReviewStatusNotRequired || purchase.ReviewStatus == coinpurchase.ReviewStatusReviewed) {
		update.SetReviewStatus(coinpurchase.ReviewStatusPendingReview).SetReviewFlags(appendUniqueFlag(purchase.ReviewFlags, RuleStoreRefundAfterSpend))
	}
	if err := update.Exec(ctx); err != nil {
		return err
	}
	lines := []ledgermodels.JournalLineRequest{}
	if refundAmount > 0 {
		lines = append(lines, ledgermodels.JournalLineRequest{Account: ledgermodels.CoinSalesRevenueAccount(purchase.Currency), Direction: ledgermodels.Debit, AmountMinor: refundAmount})
		if net := refundAmount - refundFee; net > 0 {
			lines = append(lines, ledgermodels.JournalLineRequest{Account: ledgermodels.PlatformProviderBalanceAccount(purchase.Provider, purchase.Currency), Direction: ledgermodels.Credit, AmountMinor: net})
		}
		if refundFee > 0 {
			lines = append(lines, ledgermodels.JournalLineRequest{Account: ledgermodels.AppStoreFeeExpenseAccount(purchase.Provider, purchase.Currency), Direction: ledgermodels.Credit, AmountMinor: refundFee})
		}
	}
	if coinDelta > 0 {
		lines = append(lines, ledgermodels.JournalLineRequest{Account: ledgermodels.CoinsInCirculationAccount(), Direction: ledgermodels.Credit, AmountMinor: coinDelta})
	}
	if recovered > 0 {
		lines = append(lines, ledgermodels.JournalLineRequest{Account: ledgermodels.UserSpendableCoinsAccount(purchase.UserID), Direction: ledgermodels.Debit, AmountMinor: recovered})
	}
	if shortfall > 0 {
		lines = append(lines, ledgermodels.JournalLineRequest{Account: ledgermodels.PlatformUnrecoveredCoinClawbackAccount(), Direction: ledgermodels.Debit, AmountMinor: shortfall})
	}
	if len(lines) > 0 {
		reference := fmt.Sprintf("coin-purchase-refund:%s:%d", purchase.ID, refunded.CumulativeRefundedQuantity)
		if _, err := purchases.Container.Ledger.PostBalancedJournalEntry(ctx, transaction, ledgermodels.JournalEntryRequest{
			Reference: reference, Kind: "coins.refundClawedBack", ExternalReference: refunded.StoreTransactionId,
			Description: "Store quantity refund: coin clawback adjustment", Lines: lines,
			Metadata: map[string]any{"coinPurchaseId": purchase.ID.String(), "clawbackSourceReference": "coin-purchase:" + purchase.ID.String(), "refundAmountMinor": refundAmount, "refundedQuantity": refunded.CumulativeRefundedQuantity, "recoveredCoins": recovered, "shortfallCoins": shortfall},
		}); err != nil {
			return err
		}
	}

	if shortfall > 0 {
		if err := client.WalletRiskFlag.Create().SetUserID(purchase.UserID).SetReason("storeRefundAfterCoinsSpent").SetSubjectID(fmt.Sprintf("%s:%d", purchase.ID, refunded.CumulativeRefundedQuantity)).
			SetCoinsShortfall(shortfall).SetCreatedAt(now).Exec(ctx); err != nil {
			return err
		}
	}
	data := coinPurchaseEventData(purchase)
	data["refundedAmount"] = map[string]any{"amountMinor": refundAmount, "currency": purchase.Currency}
	data["refundedCoins"], data["cumulativeRefundedCoins"] = coinDelta, targetCoins
	data["refundedQuantity"], data["purchasedQuantity"] = refunded.CumulativeRefundedQuantity, refunded.PurchasedQuantity
	data["recoveredCoins"], data["shortfallCoins"] = recovered, shortfall
	if err := purchases.Container.Outbox.EnqueueInTransaction(ctx, transaction, "coinPurchase.partiallyRefunded", fmt.Sprintf("%s:%d", purchase.ID, refunded.CumulativeRefundedQuantity), now, data); err != nil {
		return err
	}
	if finalRefund {
		finalData := coinPurchaseEventData(purchase)
		finalData["recoveredCoins"] = targetCoins - purchase.ClawbackShortfallCoins - shortfall
		finalData["shortfallCoins"] = purchase.ClawbackShortfallCoins + shortfall
		return purchases.Container.Outbox.EnqueueInTransaction(ctx, transaction, "coinPurchase.refunded", purchase.ID.String(), now, finalData)
	}
	return nil
}

func appendUniqueFlag(flags []string, flag string) []string {
	for _, existing := range flags {
		if existing == flag {
			return flags
		}
	}
	return append(append([]string(nil), flags...), flag)
}

// MatchesStoreRefundPurchase checks the verified refund against its original purchase.
func MatchesStoreRefundPurchase(purchase *ent.CoinPurchase, refunded paymentmodels.RefundedStorePurchase) bool {
	return refunded.Purpose == paymentconstants.PurposeCoinPurchase &&
		refunded.StoreTransactionId != "" && refunded.UserId != "" &&
		purchase.UserID == refunded.UserId && purchase.Provider == refunded.Store &&
		purchase.Reference == refunded.Store+":"+refunded.StoreTransactionId &&
		purchase.AmountMinor == refunded.PriceMinor && purchase.Currency == refunded.Currency
}
