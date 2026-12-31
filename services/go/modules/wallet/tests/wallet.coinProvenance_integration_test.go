package wallet_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/wallet/src/generated/ent"
	"nantty/modules/wallet/src/generated/ent/coinpurchase"
)

func TestStoreRefundsTargetTheirOwnLotsAndOrdinarySpendingIsFIFO(t *testing.T) {
	for _, test := range []struct {
		name           string
		spend          int
		olderShortfall int64
	}{
		{name: "refund newer then older"},
		{name: "spending consumes older purchase first", spend: 40, olderShortfall: 40},
	} {
		t.Run(test.name, func(t *testing.T) {
			harness := startWalletHarness(t, true)
			buyer := uuid.NewString()
			token := harness.Tokens.UserAccessToken(buyer)
			accountToken := harness.Call(http.MethodPost, "/api/v1/coins/iap/account-token", token, "", nil, http.Header{"X-Client-Platform": {"ios"}})
			if accountToken.Status != http.StatusOK {
				t.Fatalf("store token: %d %s", accountToken.Status, accountToken.Raw)
			}
			harness.storeTokens.Store("valid-receipt", accountToken.Body["appAccountToken"].(string))
			client := harness.wallet.Coins.Container.Client(harness.Database)
			for _, id := range []string{"lot-a", "lot-b"} {
				receipt := map[string]any{"platform": "ios", "productId": "com.nantty.app.coins.tier1", "receipt": "valid-receipt", "transactionId": id}
				result := harness.Call(http.MethodPost, "/api/v1/coins/iap/receipts", token, "redeem-"+id, receipt)
				if result.Status != http.StatusCreated {
					t.Fatalf("redeem %s: %d %s", id, result.Status, result.Raw)
				}
			}
			if got := harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)); got != 200 {
				t.Fatalf("two purchased lots = %d, want 200", got)
			}
			if test.spend > 0 {
				spend := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "ordinary-spend", map[string]any{"recipientUserId": uuid.NewString(), "coins": test.spend})
				if spend.Status != http.StatusCreated {
					t.Fatalf("ordinary spend: %d %s", spend.Status, spend.Raw)
				}
			}
			for index, id := range []string{"lot-b", "lot-a"} {
				response := harness.Call(http.MethodPost, "/webhooks/store-notifications/apple_iap", "", "", []byte(id))
				if response.Status != http.StatusOK {
					t.Fatalf("refund %s: %d %s", id, response.Status, response.Raw)
				}
				purchase, err := client.CoinPurchase.Query().Where(coinpurchase.Reference("apple_iap:" + id)).Only(context.Background())
				if err != nil {
					t.Fatal(err)
				}
				wantShortfall, wantBalance := int64(0), int64(100-test.spend)
				if index == 1 {
					wantShortfall, wantBalance = test.olderShortfall, 0
				}
				if purchase.ClawbackShortfallCoins != wantShortfall || purchase.Status != coinpurchase.StatusRefunded {
					t.Fatalf("refund %s: status=%s shortfall=%d, want refunded and %d", id, purchase.Status, purchase.ClawbackShortfallCoins, wantShortfall)
				}
				if got := harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)); got != wantBalance {
					t.Fatalf("balance after refund %s = %d, want %d", id, got, wantBalance)
				}
				var source string
				if err := harness.Database.QueryRow(`SELECT metadata->>'clawbackSourceReference' FROM "`+harness.LedgerSchema+`".journal_entries WHERE reference = $1`, "coin-purchase-refund:"+purchase.ID.String()).Scan(&source); err != nil {
					t.Fatal(err)
				}
				if source != "coin-purchase:"+purchase.ID.String() {
					t.Fatalf("refund %s source = %q", id, source)
				}
			}
			if got := harness.balance(ledgermodels.PlatformUnrecoveredCoinClawbackAccount()); got != test.olderShortfall {
				t.Fatalf("platform shortfall = %d, want %d", got, test.olderShortfall)
			}
			harness.AssertLedgerHealthy()
		})
	}
}

func TestPurchaseReversalsAndChargebacksTargetNewerLots(t *testing.T) {
	for _, kind := range []string{"staff reversal", "chargeback"} {
		t.Run(kind, func(t *testing.T) {
			harness := startWalletHarness(t, true)
			buyer := uuid.NewString()
			a := startAndCompleteCoinPurchase(t, harness, buyer, "purchase-a")
			b := startAndCompleteCoinPurchase(t, harness, buyer, "purchase-b")
			client := harness.wallet.Coins.Container.Client(harness.Database)
			if kind == "staff reversal" {
				entries := pgx.Identifier{harness.LedgerSchema, "journal_entries"}.Sanitize()
				if _, err := harness.Database.Exec(`ALTER TABLE ` + entries + ` DISABLE TRIGGER journal_entries_append_only`); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					_, _ = harness.Database.Exec(`ALTER TABLE ` + entries + ` ENABLE TRIGGER journal_entries_append_only`)
				})
				if _, err := harness.Database.Exec(`UPDATE `+entries+` SET posted_at = CASE reference WHEN $1 THEN TIMESTAMPTZ '2000-01-02 00:00:00+00' WHEN $2 THEN TIMESTAMPTZ '2000-01-01 00:00:00+00' END WHERE reference IN ($1, $2)`, "coin-purchase:"+mustCoinPurchaseID(t, client, a), "coin-purchase:"+mustCoinPurchaseID(t, client, b)); err != nil {
					t.Fatal(err)
				}
				if _, err := harness.Database.Exec(`ALTER TABLE ` + entries + ` ENABLE TRIGGER journal_entries_append_only`); err != nil {
					t.Fatal(err)
				}
			}
			reviewer := harness.Tokens.StaffTokens(uuid.NewString(), "money.coins.review")
			for index, reference := range []string{b, a} {
				purchase, err := client.CoinPurchase.Query().Where(coinpurchase.Reference(reference)).Only(context.Background())
				if err != nil {
					t.Fatal(err)
				}
				if kind == "staff reversal" {
					result := harness.Call(http.MethodPost, "/api/v1/admin/coins/transactions/"+purchase.ID.String()+"/reverse", reviewer.AccessToken, "reverse-"+purchase.ID.String(), map[string]any{"reason": "Refund test"}, reviewer.StepUp())
					if result.Status != http.StatusOK || result.Body["clawbackShortfallCoins"].(float64) != 0 {
						t.Fatalf("reverse purchase: %d %s", result.Status, result.Raw)
					}
				} else {
					notifyCoinPurchaseDispute(t, harness, reference, "dispute-"+reference, "lost", purchase.AmountMinor)
				}
				if got, want := harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)), int64(100*(1-index)); got != want {
					t.Fatalf("balance after %s %d = %d, want %d", kind, index, got, want)
				}
				updated, err := client.CoinPurchase.Get(context.Background(), purchase.ID)
				if err != nil {
					t.Fatal(err)
				}
				if updated.ClawbackShortfallCoins != 0 {
					t.Fatalf("purchase shortfall = %d, want 0", updated.ClawbackShortfallCoins)
				}
			}
			if got := harness.balance(ledgermodels.PlatformUnrecoveredCoinClawbackAccount()); got != 0 {
				t.Fatalf("platform shortfall = %d, want 0", got)
			}
			harness.AssertLedgerHealthy()
		})
	}
}

func mustCoinPurchaseID(t *testing.T, client *ent.Client, reference string) string {
	t.Helper()
	purchase, err := client.CoinPurchase.Query().Where(coinpurchase.Reference(reference)).Only(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return purchase.ID.String()
}

func TestPartialChargebacksRemainAttributedToTheNewerPurchase(t *testing.T) {
	harness := startWalletHarness(t, true)
	buyer := uuid.NewString()
	a := startAndCompleteCoinPurchase(t, harness, buyer, "partial-purchase-a")
	b := startAndCompleteCoinPurchase(t, harness, buyer, "partial-purchase-b")
	client := harness.wallet.Coins.Container.Client(harness.Database)
	purchaseB, err := client.CoinPurchase.Query().Where(coinpurchase.Reference(b)).Only(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	notifyCoinPurchaseDispute(t, harness, b, "partial-b-1", "lost", purchaseB.AmountMinor/4)
	notifyCoinPurchaseDispute(t, harness, a, "full-a", "lost", purchaseB.AmountMinor)
	if got := harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)); got != 75 {
		t.Fatalf("balance after partial B and full A = %d, want 75", got)
	}
	notifyCoinPurchaseDispute(t, harness, b, "partial-b-2", "lost", purchaseB.AmountMinor*3/4)
	if got := harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)); got != 0 {
		t.Fatalf("balance after remaining B chargeback = %d, want 0", got)
	}
	if got := harness.balance(ledgermodels.PlatformUnrecoveredCoinClawbackAccount()); got != 0 {
		t.Fatalf("platform shortfall = %d, want 0", got)
	}
	harness.AssertLedgerHealthy()
}

func TestStaffReversalRejectsPurchaseWithPriorChargeback(t *testing.T) {
	harness := startWalletHarness(t, true)
	buyer := uuid.NewString()
	reference := startAndCompleteCoinPurchase(t, harness, buyer, "chargeback-before-reversal")
	client := harness.wallet.Coins.Container.Client(harness.Database)
	purchase, err := client.CoinPurchase.Query().Where(coinpurchase.Reference(reference)).Only(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	notifyCoinPurchaseDispute(t, harness, reference, "partial-before-reversal", "lost", purchase.AmountMinor/4)
	if got := harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)); got != 75 {
		t.Fatalf("balance after partial chargeback = %d, want 75", got)
	}
	circulationBefore := harness.balance(ledgermodels.CoinsInCirculationAccount())
	reviewer := harness.Tokens.StaffTokens(uuid.NewString(), "money.coins.review")
	result := harness.Call(http.MethodPost, "/api/v1/admin/coins/transactions/"+purchase.ID.String()+"/reverse", reviewer.AccessToken, "reverse-after-chargeback", map[string]any{"reason": "Overlapping reversal regression"}, reviewer.StepUp())
	if result.Status != http.StatusConflict || result.Body["code"] != "COIN_PURCHASE_CHARGEBACK_REQUIRES_RECONCILIATION" {
		t.Fatalf("staff reversal after provider chargeback: %d %s", result.Status, result.Raw)
	}
	if got := harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)); got != 75 {
		t.Fatalf("balance after rejected reversal = %d, want 75", got)
	}
	if got := harness.balance(ledgermodels.PlatformUnrecoveredCoinClawbackAccount()); got != 0 {
		t.Fatalf("platform shortfall after rejected reversal = %d, want 0", got)
	}
	if got := harness.balance(ledgermodels.CoinsInCirculationAccount()); got != circulationBefore {
		t.Fatalf("circulation after rejected reversal = %d, want unchanged %d", got, circulationBefore)
	}
	harness.AssertLedgerHealthy()
}

func TestTransferReversalsTargetNewerReceivedLots(t *testing.T) {
	harness := startWalletHarness(t, true)
	sender, recipient := uuid.NewString(), uuid.NewString()
	harness.buyCoinsOnTheWeb(sender, "web-coins-1")
	token := harness.Tokens.UserAccessToken(sender)
	var transfers []string
	for _, key := range []string{"transfer-a", "transfer-b"} {
		result := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, key, map[string]any{"recipientUserId": recipient, "coins": 40})
		if result.Status != http.StatusCreated {
			t.Fatalf("transfer: %d %s", result.Status, result.Raw)
		}
		transfers = append(transfers, result.Body["transferId"].(string))
	}
	reviewer := harness.Tokens.StaffTokens(uuid.NewString(), "money.coins.review")
	for index, id := range []string{transfers[1], transfers[0]} {
		result := harness.Call(http.MethodPost, "/api/v1/admin/coins/transactions/"+id+"/reverse", reviewer.AccessToken, "reverse-"+id, map[string]any{"reason": "Reversal test"}, reviewer.StepUp())
		if result.Status != http.StatusOK || result.Body["clawbackShortfallCoins"].(float64) != 0 {
			t.Fatalf("reverse transfer: %d %s", result.Status, result.Raw)
		}
		if got, want := harness.balance(ledgermodels.UserSpendableCoinsAccount(recipient)), int64(39*(1-index)); got != want {
			t.Fatalf("recipient balance = %d, want %d", got, want)
		}
	}
	if got := harness.balance(ledgermodels.UserSpendableCoinsAccount(sender)); got != 100 {
		t.Fatalf("sender balance = %d, want 100", got)
	}
	harness.AssertLedgerHealthy()
}

func TestPurchaseRefundAfterTransferReversalRestoresPurchasedProvenance(t *testing.T) {
	harness := startWalletHarness(t, true)
	sender, recipient := uuid.NewString(), uuid.NewString()
	reference := startAndCompleteCoinPurchase(t, harness, sender, "purchase-transfer-reversal")
	client := harness.wallet.Coins.Container.Client(harness.Database)
	purchase, err := client.CoinPurchase.Query().Where(coinpurchase.Reference(reference)).Only(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	senderToken := harness.Tokens.UserAccessToken(sender)
	transfer := harness.Call(http.MethodPost, "/api/v1/coins/transfers", senderToken, "transfer-before-reversal", map[string]any{"recipientUserId": recipient, "coins": 40})
	if transfer.Status != http.StatusCreated {
		t.Fatalf("transfer: %d %s", transfer.Status, transfer.Raw)
	}
	reviewer := harness.Tokens.StaffTokens(uuid.NewString(), "money.coins.review")
	reverseTransfer := harness.Call(http.MethodPost, "/api/v1/admin/coins/transactions/"+transfer.Body["transferId"].(string)+"/reverse", reviewer.AccessToken, "reverse-transfer-before-purchase", map[string]any{"reason": "Restore original coin provenance"}, reviewer.StepUp())
	if reverseTransfer.Status != http.StatusOK {
		t.Fatalf("reverse transfer: %d %s", reverseTransfer.Status, reverseTransfer.Raw)
	}
	reversePurchase := harness.Call(http.MethodPost, "/api/v1/admin/coins/transactions/"+purchase.ID.String()+"/reverse", reviewer.AccessToken, "reverse-purchase-after-transfer", map[string]any{"reason": "Refund restored purchase coins"}, reviewer.StepUp())
	if reversePurchase.Status != http.StatusOK {
		t.Fatalf("reverse purchase: %d %s", reversePurchase.Status, reversePurchase.Raw)
	}
	if got := harness.balance(ledgermodels.UserSpendableCoinsAccount(sender)); got != 0 {
		t.Fatalf("sender balance after purchase refund = %d, want 0", got)
	}
	if got := harness.balance(ledgermodels.PlatformUnrecoveredCoinClawbackAccount()); got != 0 {
		t.Fatalf("false platform shortfall after transfer reversal = %d, want 0", got)
	}
	harness.AssertLedgerHealthy()
}

func TestLegacyClawbackReferencesRemainTargeted(t *testing.T) {
	harness := startWalletHarness(t, true)
	buyer := uuid.NewString()
	a := startAndCompleteCoinPurchase(t, harness, buyer, "legacy-a")
	b := startAndCompleteCoinPurchase(t, harness, buyer, "legacy-b")
	client := harness.wallet.Coins.Container.Client(harness.Database)
	purchaseB, err := client.CoinPurchase.Query().Where(coinpurchase.Reference(b)).Only(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// This is the journal shape written before clawback source metadata existed.
	harness.post(ledgermodels.JournalEntryRequest{
		Reference: "coin-purchase-reversal:" + purchaseB.ID.String(), Kind: "coins.purchaseReversed",
		Lines: []ledgermodels.JournalLineRequest{
			{Account: ledgermodels.UserSpendableCoinsAccount(buyer), Direction: ledgermodels.Debit, AmountMinor: 100},
			{Account: ledgermodels.CoinsInCirculationAccount(), Direction: ledgermodels.Credit, AmountMinor: 100},
		},
	})
	purchaseA, err := client.CoinPurchase.Query().Where(coinpurchase.Reference(a)).Only(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	reviewer := harness.Tokens.StaffTokens(uuid.NewString(), "money.coins.review")
	result := harness.Call(http.MethodPost, "/api/v1/admin/coins/transactions/"+purchaseA.ID.String()+"/reverse", reviewer.AccessToken, "reverse-legacy-a", map[string]any{"reason": "Legacy replay test"}, reviewer.StepUp())
	if result.Status != http.StatusOK || result.Body["clawbackShortfallCoins"].(float64) != 0 {
		t.Fatalf("reverse older purchase after legacy clawback: %d %s", result.Status, result.Raw)
	}
	if got := harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)); got != 0 {
		t.Fatalf("balance = %d, want 0", got)
	}
	harness.AssertLedgerHealthy()
}
