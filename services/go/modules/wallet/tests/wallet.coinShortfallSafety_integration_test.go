package wallet_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/wallet/src/generated/ent/coinpurchase"
	"nantty/modules/wallet/src/generated/ent/walletriskflag"
)

func TestCoinShortfallHoldsUnrelatedCoinsUntilFlagResolved(t *testing.T) {
	harness := startWalletHarness(t, true)
	buyer, recipient := uuid.NewString(), uuid.NewString()
	token := harness.Tokens.UserAccessToken(buyer)
	a := startAndCompleteCoinPurchase(t, harness, buyer, "shortfall-a")
	spend := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "spend-a-1", map[string]any{"recipientUserId": recipient, "coins": 100})
	if spend.Status != http.StatusCreated {
		t.Fatalf("spend A: %d %s", spend.Status, spend.Raw)
	}
	startAndCompleteCoinPurchase(t, harness, buyer, "shortfall-b")
	client := harness.wallet.Coins.Container.Client(harness.Database)
	purchase, err := client.CoinPurchase.Query().Where(coinpurchase.Reference(a)).Only(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		notifyCoinPurchaseDispute(t, harness, a, "spent-a-dispute", "lost", purchase.AmountMinor)
	}
	if got := harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)); got != 100 {
		t.Fatalf("unrelated purchase B balance = %d, want 100", got)
	}
	if got := harness.balance(ledgermodels.PlatformUnrecoveredCoinClawbackAccount()); got != 100 {
		t.Fatalf("shortfall = %d, want 100 without duplicate booking", got)
	}
	denied := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "held-b-1", map[string]any{"recipientUserId": recipient, "coins": 10})
	if denied.Status != http.StatusForbidden || denied.Body["code"] != "COIN_SPENDING_RESTRICTED" {
		t.Fatalf("spending while shortfall unresolved: %d %s", denied.Status, denied.Raw)
	}
	if _, err := client.WalletRiskFlag.Update().Where(walletriskflag.UserID(buyer), walletriskflag.ResolvedAtIsNil()).
		SetResolvedAt(time.Now().UTC()).Save(context.Background()); err != nil {
		t.Fatal(err)
	}
	allowed := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "released-b", map[string]any{"recipientUserId": recipient, "coins": 10})
	if allowed.Status != http.StatusCreated {
		t.Fatalf("spending after flag resolution: %d %s", allowed.Status, allowed.Raw)
	}
	harness.AssertLedgerHealthy()
}

func TestZeroShortfallReviewFlagDoesNotBlockCoinTransfer(t *testing.T) {
	harness := startWalletHarness(t, true)
	buyer := uuid.NewString()
	startAndCompleteCoinPurchase(t, harness, buyer, "zero-shortfall")
	client := harness.wallet.Coins.Container.Client(harness.Database)
	if err := client.WalletRiskFlag.Create().SetUserID(buyer).SetReason("review").SetSubjectID("review").SetCoinsShortfall(0).SetCreatedAt(time.Now().UTC()).Exec(context.Background()); err != nil {
		t.Fatal(err)
	}
	result := harness.Call(http.MethodPost, "/api/v1/coins/transfers", harness.Tokens.UserAccessToken(buyer), "zero-shortfall-transfer", map[string]any{"recipientUserId": uuid.NewString(), "coins": 10})
	if result.Status != http.StatusCreated {
		t.Fatalf("zero-shortfall review blocked spending: %d %s", result.Status, result.Raw)
	}
	harness.AssertLedgerHealthy()
}

func TestLegacyClawbackOfSpentPurchaseDoesNotPreventLaterRefund(t *testing.T) {
	for _, kind := range []string{"coins.refundClawedBack", "coins.purchaseReversed", "coins.purchaseChargebackLost", "coins.transferReversed"} {
		t.Run(kind, func(t *testing.T) {
			harness := startWalletHarness(t, true)
			buyer := uuid.NewString()
			a := startAndCompleteCoinPurchase(t, harness, buyer, "legacy-spent-a")
			spend := harness.Call(http.MethodPost, "/api/v1/coins/transfers", harness.Tokens.UserAccessToken(buyer), "spend-legacy-a", map[string]any{"recipientUserId": uuid.NewString(), "coins": 100})
			if spend.Status != http.StatusCreated {
				t.Fatalf("spend A: %d %s", spend.Status, spend.Raw)
			}
			startAndCompleteCoinPurchase(t, harness, buyer, "legacy-b")
			client := harness.wallet.Coins.Container.Client(harness.Database)
			purchaseA, err := client.CoinPurchase.Query().Where(coinpurchase.Reference(a)).Only(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			prefix := map[string]string{
				"coins.refundClawedBack":       "coin-purchase-refund:",
				"coins.purchaseReversed":       "coin-purchase-reversal:",
				"coins.purchaseChargebackLost": "coin-purchase-chargeback:",
				"coins.transferReversed":       "coin-transfer-reversal:",
			}[kind]
			harness.post(ledgermodels.JournalEntryRequest{
				Reference: prefix + purchaseA.ID.String(), Kind: kind,
				Metadata: map[string]any{"coinPurchaseId": purchaseA.ID.String()},
				Lines: []ledgermodels.JournalLineRequest{
					{Account: ledgermodels.UserSpendableCoinsAccount(buyer), Direction: ledgermodels.Debit, AmountMinor: 50},
					{Account: ledgermodels.CoinsInCirculationAccount(), Direction: ledgermodels.Credit, AmountMinor: 50},
				},
			})
			c := startAndCompleteCoinPurchase(t, harness, buyer, "modern-c")
			purchaseC, err := client.CoinPurchase.Query().Where(coinpurchase.Reference(c)).Only(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			notifyCoinPurchaseDispute(t, harness, c, "modern-c-dispute", "lost", purchaseC.AmountMinor)
			if got := harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)); got != 50 {
				t.Fatalf("balance after modern chargeback = %d, want 50 remaining B coins", got)
			}
			if got := harness.balance(ledgermodels.PlatformUnrecoveredCoinClawbackAccount()); got != 0 {
				t.Fatalf("shortfall after modern chargeback = %d, want 0", got)
			}
			harness.AssertLedgerHealthy()
		})
	}
}
