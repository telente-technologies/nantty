package wallet_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
)

func TestStoreRefundSerializesBeforeConcurrentTransfer(t *testing.T) {
	harness := startWalletHarness(t, true)
	buyer, recipient := "00000000-0000-7000-8000-000000000001", "ffffffff-ffff-7fff-8fff-ffffffffffff"
	token := harness.Tokens.UserAccessToken(buyer)
	account := harness.Call(http.MethodPost, "/api/v1/coins/iap/account-token", token, "", nil, http.Header{"X-Client-Platform": {"ios"}})
	if account.Status != http.StatusOK {
		t.Fatalf("store account: %d %s", account.Status, account.Raw)
	}
	harness.storeTokens.Store("valid-receipt", account.Body["appAccountToken"].(string))
	receipt := map[string]any{"platform": "ios", "productId": "com.nantty.app.coins.tier3", "receipt": "valid-receipt", "transactionId": "concurrent-store-refund"}
	if result := harness.Call(http.MethodPost, "/api/v1/coins/iap/receipts", token, "concurrent-store-purchase", receipt); result.Status != http.StatusCreated {
		t.Fatalf("store purchase: %d %s", result.Status, result.Raw)
	}
	if result := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "concurrent-store-spend", map[string]any{"recipientUserId": recipient, "coins": 1000}); result.Status != http.StatusCreated {
		t.Fatalf("initial spend: %d %s", result.Status, result.Raw)
	}
	startAndCompleteCoinPurchase(t, harness, buyer, "concurrent-store-unrelated")
	ctx := context.Background()
	tx, err := harness.Database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := harness.wallet.Coins.Container.Ledger.LockSpendableCoinAccounts(ctx, tx, []ledgermodels.JournalLineRequest{{Account: ledgermodels.UserSpendableCoinsAccount(buyer)}}); err != nil {
		t.Fatal(err)
	}
	refund := make(chan int, 1)
	go func() {
		refund <- harness.Call(http.MethodPost, "/webhooks/store-notifications/apple_iap", "", "", []byte("concurrent-store-refund")).Status
	}()
	waitForCoinLockWaiters(t, harness, 1)
	transfer := make(chan int, 1)
	go func() {
		transfer <- harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "concurrent-held-transfer", map[string]any{"recipientUserId": recipient, "coins": 10}).Status
	}()
	waitForCoinLockWaiters(t, harness, 2)
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	select {
	case status := <-refund:
		if status != http.StatusOK {
			t.Fatalf("refund status = %d", status)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("refund did not complete")
	}
	select {
	case status := <-transfer:
		if status != http.StatusForbidden {
			t.Fatalf("transfer after refund status = %d", status)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("transfer did not complete")
	}
	if got := harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)); got != 100 {
		t.Fatalf("unrelated coins = %d, want 100", got)
	}
	harness.AssertLedgerHealthy()
}

func waitForCoinLockWaiters(t *testing.T, harness *walletHarness, want int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var count int
		err := harness.Database.QueryRow(`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock' AND query LIKE '%pg_advisory_xact_lock%' AND pid <> pg_backend_pid()`).Scan(&count)
		if err != nil {
			t.Fatal(err)
		}
		if count >= want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("coin lock waiters = %d, want at least %d", count, want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
