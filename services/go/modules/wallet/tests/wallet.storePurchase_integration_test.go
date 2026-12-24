package wallet_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
)

func TestInAppPurchaseBooksTheStoreFeeAndARefundClawsBackOrFlagsTheShortfall(t *testing.T) {
	harness := startWalletHarness(t, true)
	buyer := uuid.NewString()
	token := harness.Tokens.UserAccessToken(buyer)
	accountToken := harness.Call(http.MethodPost, "/api/v1/coins/iap/account-token", token, "", nil, http.Header{"X-Client-Platform": {"ios"}})
	if accountToken.Status != http.StatusOK || accountToken.Body["appAccountToken"] == "" {
		t.Fatalf("store token: %d %s", accountToken.Status, accountToken.Raw)
	}
	if repeated := harness.Call(http.MethodPost, "/api/v1/coins/iap/account-token", token, "", nil, http.Header{"X-Client-Platform": {"ios"}}); repeated.Body["appAccountToken"] != accountToken.Body["appAccountToken"] {
		t.Fatalf("store account token changed: %v != %v", repeated.Body, accountToken.Body)
	}
	googleAccountToken := harness.Call(http.MethodPost, "/api/v1/coins/iap/account-token", token, "", nil, http.Header{"X-Client-Platform": {"android"}})
	if googleAccountToken.Status != http.StatusOK || googleAccountToken.Body["obfuscatedAccountId"] == accountToken.Body["appAccountToken"] {
		t.Fatalf("store account tokens must be stable per store and distinct across stores: %d %s", googleAccountToken.Status, googleAccountToken.Raw)
	}
	receipt := map[string]any{"platform": "ios", "productId": "com.nantty.app.coins.tier3", "receipt": "valid-receipt", "transactionId": "apple-txn-1"}
	if missing := harness.Call(http.MethodPost, "/api/v1/coins/iap/receipts", token, "iap-key-missing-account-binding", receipt); missing.Status != http.StatusConflict {
		t.Fatalf("receipt without provider account binding must fail closed: %d %s", missing.Status, missing.Raw)
	}
	harness.storeTokens.Store("valid-receipt", accountToken.Body["appAccountToken"].(string))
	redeemed := harness.Call(http.MethodPost, "/api/v1/coins/iap/receipts", token, "iap-key-1", receipt)
	if redeemed.Status != http.StatusCreated || redeemed.Body["balance"].(float64) != 1000 {
		t.Fatalf("redeem: %d %s", redeemed.Status, redeemed.Raw)
	}
	if again := harness.Call(http.MethodPost, "/api/v1/coins/iap/receipts", token, "iap-key-2", receipt); again.Body["balance"].(float64) != 1000 {
		t.Fatalf("receipt redeemed twice: %v", again.Body)
	}
	if stolen := harness.Call(http.MethodPost, "/api/v1/coins/iap/receipts", harness.Tokens.UserAccessToken(uuid.NewString()), "iap-key-3", receipt); stolen.Status != http.StatusConflict {
		t.Fatalf("another account redeemed the receipt: %d", stolen.Status)
	}
	if harness.balance(ledgermodels.AppStoreFeeExpenseAccount("apple_iap", "USD")) != 300 || harness.balance(ledgermodels.PlatformProviderBalanceAccount("apple_iap", "USD")) != 699 {
		t.Fatal("store fee not booked as an expense")
	}
	if spend := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "spend-before-refund", map[string]any{"recipientUserId": uuid.NewString(), "coins": 500}); spend.Status != http.StatusCreated {
		t.Fatalf("spend: %d", spend.Status)
	}
	if response := harness.Call(http.MethodPost, "/webhooks/store-notifications/apple_iap", "", "", []byte("apple-txn-1")); response.Status != http.StatusOK {
		t.Fatalf("refund notification: %d %s", response.Status, response.Raw)
	}
	if harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)) != 0 || harness.balance(ledgermodels.UserCoinDebtAccount(buyer)) != 0 {
		t.Fatal("clawback did not recover the remaining purchased coins without creating user debt")
	}
	if harness.balance(ledgermodels.PlatformUnrecoveredCoinClawbackAccount()) != 500 {
		t.Fatal("spent store coins were not recorded as platform clawback loss")
	}
	var flags int
	schema := harness.wallet.Coins.Container.Settings.Money.DatabaseSchema
	_ = harness.Database.QueryRow(`SELECT count(*) FROM "`+schema+`".wallet_risk_flags WHERE user_id = $1`, buyer).Scan(&flags)
	if flags != 1 {
		t.Fatalf("risk flags = %d", flags)
	}
	harness.AssertLedgerHealthy()
}

func TestGooglePlayPartialRefundsClawBackOnlyTheVerifiedCumulativeQuantity(t *testing.T) {
	harness := startWalletHarness(t, true)
	buyer := uuid.NewString()
	token := harness.Tokens.UserAccessToken(buyer)
	accountToken := harness.Call(http.MethodPost, "/api/v1/coins/iap/account-token", token, "", nil, http.Header{"X-Client-Platform": {"android"}})
	if accountToken.Status != http.StatusOK {
		t.Fatalf("Google account token: %d %s", accountToken.Status, accountToken.Raw)
	}
	const receipt, orderID = "google-quantity-receipt", "google-quantity-order"
	harness.storeTokens.Store(receipt, accountToken.Body["obfuscatedAccountId"].(string))
	harness.purchaseQuantities.Store(receipt, int64(3))
	harness.refundQuantities.Store(receipt, fakeStoreRefundState{OrderID: orderID, Purchased: 3, Refunded: 1})
	request := map[string]any{"platform": "android", "productId": "com.nantty.app.coins.tier3", "receipt": receipt, "transactionId": orderID}
	purchase := harness.Call(http.MethodPost, "/api/v1/coins/iap/receipts", token, "google-quantity-purchase", request)
	if purchase.Status != http.StatusCreated || purchase.Body["balance"].(float64) != 3000 {
		t.Fatalf("quantity purchase should credit three packages once: %d %s", purchase.Status, purchase.Raw)
	}
	if spent := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "google-quantity-spend", map[string]any{"recipientUserId": uuid.NewString(), "coins": 500}); spent.Status != http.StatusCreated {
		t.Fatalf("spend before partial refund: %d %s", spent.Status, spent.Raw)
	}
	partial := harness.Call(http.MethodPost, "/webhooks/store-notifications/google_play", "", "", []byte(orderID+"|2|partial-1"))
	if partial.Status != http.StatusOK || harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)) != 1500 {
		t.Fatalf("first partial refund: %d %s balance=%d", partial.Status, partial.Raw, harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)))
	}
	walletSchema := harness.wallet.Coins.Container.Settings.Money.DatabaseSchema
	var partialStatus string
	if err := harness.Database.QueryRow(`SELECT status FROM "`+walletSchema+`".coin_purchases WHERE reference = $1`, "google_play:"+orderID).Scan(&partialStatus); err != nil || partialStatus != "partially_refunded" {
		t.Fatalf("partial purchase status = %q err=%v", partialStatus, err)
	}
	duplicate := harness.Call(http.MethodPost, "/webhooks/store-notifications/google_play", "", "", []byte(orderID+"|2|partial-1"))
	if duplicate.Status != http.StatusOK || harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)) != 1500 {
		t.Fatalf("duplicate provider event changed balance: %d %s", duplicate.Status, duplicate.Raw)
	}
	harness.refundQuantities.Store(receipt, fakeStoreRefundState{OrderID: orderID, Purchased: 3, Refunded: 2})
	second := harness.Call(http.MethodPost, "/webhooks/store-notifications/google_play", "", "", []byte(orderID+"|2|partial-2"))
	if second.Status != http.StatusOK || harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)) != 500 {
		t.Fatalf("second cumulative partial refund: %d %s", second.Status, second.Raw)
	}
	harness.refundQuantities.Store(receipt, fakeStoreRefundState{OrderID: orderID, Purchased: 3, Refunded: 1})
	stale := harness.Call(http.MethodPost, "/webhooks/store-notifications/google_play", "", "", []byte(orderID+"|2|partial-stale"))
	if stale.Status != http.StatusOK || harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)) != 500 {
		t.Fatalf("out-of-order stale refund should be acknowledged without altering balance: %d %s", stale.Status, stale.Raw)
	}
	harness.refundQuantities.Store(receipt, fakeStoreRefundState{OrderID: orderID, Purchased: 3, Refunded: 3})
	final := harness.Call(http.MethodPost, "/webhooks/store-notifications/google_play", "", "", []byte(orderID+"|2|partial-3"))
	if final.Status != http.StatusOK || harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)) != 0 {
		t.Fatalf("final cumulative refund: %d %s", final.Status, final.Raw)
	}
	var quantity, refunded int64
	paymentsSchema := harness.Payments.Application.Container.Settings.Money.DatabaseSchema
	if err := harness.Database.QueryRow(`SELECT s.purchase_quantity, s.refunded_quantity FROM "`+paymentsSchema+`".store_purchase_refund_states s JOIN "`+paymentsSchema+`".store_purchases p ON p.id = s.store_purchase_id WHERE p.store_transaction_id = $1`, orderID).Scan(&quantity, &refunded); err != nil {
		t.Fatal(err)
	}
	if quantity != 3 || refunded != 3 {
		t.Fatalf("persisted refund quantity = %d/%d, want 3/3", refunded, quantity)
	}
	if harness.balance(ledgermodels.UserCoinDebtAccount(buyer)) != 0 || harness.balance(ledgermodels.PlatformUnrecoveredCoinClawbackAccount()) != 500 {
		t.Fatal("spent refunded coins must remain a platform clawback shortfall, never user debt")
	}
	harness.AssertLedgerHealthy()

	fullBuyer := uuid.NewString()
	fullToken := harness.Tokens.UserAccessToken(fullBuyer)
	fullAccountToken := harness.Call(http.MethodPost, "/api/v1/coins/iap/account-token", fullToken, "", nil, http.Header{"X-Client-Platform": {"android"}})
	fullReceipt := "google-full-refund-receipt"
	harness.storeTokens.Store(fullReceipt, fullAccountToken.Body["obfuscatedAccountId"].(string))
	harness.purchaseQuantities.Store(fullReceipt, int64(3))
	fullOrderID := "google-full-refund-order"
	fullPurchase := harness.Call(http.MethodPost, "/api/v1/coins/iap/receipts", fullToken, "google-full-quantity-purchase", map[string]any{"platform": "android", "productId": "com.nantty.app.coins.tier3", "receipt": fullReceipt, "transactionId": fullOrderID})
	if fullPurchase.Status != http.StatusCreated || fullPurchase.Body["balance"].(float64) != 3000 {
		t.Fatalf("full-refund purchase: %d %s", fullPurchase.Status, fullPurchase.Raw)
	}
	missing := harness.Call(http.MethodPost, "/webhooks/store-notifications/google_play", "", "", []byte(fullOrderID+"|1|unverified-full-refund"))
	if missing.Status == http.StatusOK || harness.balance(ledgermodels.UserSpendableCoinsAccount(fullBuyer)) != 3000 {
		t.Fatal("unverified full refund must not debit coins")
	}
	harness.refundQuantities.Store(fullReceipt, fakeStoreRefundState{OrderID: fullOrderID, Purchased: 3, Refunded: 3})
	full := harness.Call(http.MethodPost, "/webhooks/store-notifications/google_play", "", "", []byte(fullOrderID+"|1|full-refund-1"))
	if full.Status != http.StatusOK || harness.balance(ledgermodels.UserSpendableCoinsAccount(fullBuyer)) != 0 {
		t.Fatalf("Google full refund notification: %d %s", full.Status, full.Raw)
	}
	var fullStatus string
	if err := harness.Database.QueryRow(`SELECT status FROM "`+walletSchema+`".coin_purchases WHERE reference = $1`, "google_play:"+fullOrderID).Scan(&fullStatus); err != nil || fullStatus != "refunded" {
		t.Fatalf("full purchase status = %q err=%v", fullStatus, err)
	}
	harness.AssertLedgerHealthy()
}

func TestAppleRefundRequiresExactTransactionAndOriginal(t *testing.T) {
	harness := startWalletHarness(t, true)
	buyer := uuid.NewString()
	token := harness.Tokens.UserAccessToken(buyer)
	account := harness.Call(http.MethodPost, "/api/v1/coins/iap/account-token", token, "", nil, http.Header{"X-Client-Platform": {"ios"}})
	if account.Status != http.StatusOK {
		t.Fatalf("account token: %d", account.Status)
	}
	harness.storeTokens.Store("original-receipt", account.Body["appAccountToken"].(string))
	purchase := harness.Call(http.MethodPost, "/api/v1/coins/iap/receipts", token, "original-purchase", map[string]any{
		"platform": "ios", "productId": "com.nantty.app.coins.tier3", "receipt": "original-receipt", "transactionId": "recorded-transaction",
	})
	if purchase.Status != http.StatusCreated {
		t.Fatalf("purchase: %d %s", purchase.Status, purchase.Raw)
	}
	unknown := harness.Call(http.MethodPost, "/webhooks/store-notifications/apple_iap", "", "", []byte("original:unknown"))
	if unknown.Status == http.StatusOK || harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)) != 1000 {
		t.Fatal("unknown original transaction must not refund")
	}
	ambiguous := harness.Call(http.MethodPost, "/webhooks/store-notifications/apple_iap", "", "", []byte("apple|unknown-transaction|original-receipt"))
	if ambiguous.Status == http.StatusOK || harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)) != 1000 {
		t.Fatal("unknown transaction must not refund a matching original")
	}
	refund := harness.Call(http.MethodPost, "/webhooks/store-notifications/apple_iap", "", "", []byte("apple|recorded-transaction|original-receipt"))
	if refund.Status != http.StatusOK || harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)) != 0 {
		t.Fatalf("original transaction refund: %d %s", refund.Status, refund.Raw)
	}
	harness.AssertLedgerHealthy()
}
