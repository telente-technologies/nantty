package wallet_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/wallet/src/generated/ent/coinpurchase"
)

func TestStaffCoinReversalRejectsFinalizedChargebackWithoutFinancialChanges(t *testing.T) {
	for _, test := range []struct {
		name     string
		divisor  int64
		spend    int
		wantCoin int64
	}{
		{name: "unspent partial", divisor: 4, wantCoin: 75},
		{name: "unspent full", divisor: 1},
		{name: "spent partial", divisor: 4, spend: 80},
		{name: "zero coin rounding", divisor: 100_000, wantCoin: 100},
	} {
		t.Run(test.name, func(t *testing.T) {
			harness := startWalletHarness(t, true)
			buyer := uuid.NewString()
			reference := startAndCompleteCoinPurchase(t, harness, buyer, "overlap-purchase")
			if test.spend > 0 {
				result := harness.Call(http.MethodPost, "/api/v1/coins/transfers", harness.Tokens.UserAccessToken(buyer), "overlap-spend", map[string]any{"recipientUserId": uuid.NewString(), "coins": test.spend})
				if result.Status != http.StatusCreated {
					t.Fatalf("spend: %d %s", result.Status, result.Raw)
				}
			}
			ctx := context.Background()
			client := harness.wallet.Coins.Container.Client(harness.Database)
			purchase, err := client.CoinPurchase.Query().Where(coinpurchase.Reference(reference)).Only(ctx)
			if err != nil {
				t.Fatal(err)
			}
			amount := purchase.AmountMinor / test.divisor
			for range 2 {
				notifyCoinPurchaseDispute(t, harness, reference, "overlap-dispute", "lost", amount)
			}
			purchase, err = client.CoinPurchase.Get(ctx, purchase.ID)
			if err != nil {
				t.Fatal(err)
			}
			balance := harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer))
			if balance != test.wantCoin {
				t.Fatalf("balance after chargeback = %d, want %d", balance, test.wantCoin)
			}
			loss := harness.balance(ledgermodels.PlatformUnrecoveredCoinClawbackAccount())
			flags, err := client.WalletRiskFlag.Query().Count(ctx)
			if err != nil {
				t.Fatal(err)
			}
			ledger := pgx.Identifier{harness.LedgerSchema, "journal_entries"}.Sanitize()
			var postings int
			if err := harness.Database.QueryRow("SELECT count(*) FROM " + ledger).Scan(&postings); err != nil {
				t.Fatal(err)
			}
			reviewer := harness.Tokens.StaffTokens(uuid.NewString(), "money.coins.review")
			for _, key := range []string{"overlap-reverse-a", "overlap-reverse-b", "overlap-reverse-a"} {
				result := harness.Call(http.MethodPost, "/api/v1/admin/coins/transactions/"+purchase.ID.String()+"/reverse", reviewer.AccessToken, key, map[string]any{"reason": "Reconcile purchase"}, reviewer.StepUp())
				if result.Status != http.StatusConflict || result.Body["code"] != "COIN_PURCHASE_CHARGEBACK_REVIEW_REQUIRED" {
					t.Fatalf("overlapping reversal: %d %s", result.Status, result.Raw)
				}
			}
			var afterPostings int
			if err := harness.Database.QueryRow("SELECT count(*) FROM " + ledger).Scan(&afterPostings); err != nil {
				t.Fatal(err)
			}
			afterFlags, err := client.WalletRiskFlag.Query().Count(ctx)
			if err != nil {
				t.Fatal(err)
			}
			refunds, err := harness.Payments.Application.Container.Client(harness.Database).PaymentRefund.Query().Count(ctx)
			if err != nil {
				t.Fatal(err)
			}
			updated, err := client.CoinPurchase.Get(ctx, purchase.ID)
			if err != nil {
				t.Fatal(err)
			}
			if afterPostings != postings || afterFlags != flags || refunds != 0 || harness.Bachs.Calls("POST /refunds") != 0 {
				t.Fatalf("rejected reversal changed postings/flags or issued refund: %d/%d, %d/%d, refunds=%d", afterPostings, postings, afterFlags, flags, refunds)
			}
			if updated.Status != purchase.Status || updated.ReviewStatus != purchase.ReviewStatus || updated.ClawbackShortfallCoins != purchase.ClawbackShortfallCoins || updated.ReviewedByStaffID != purchase.ReviewedByStaffID || updated.ReviewNote != purchase.ReviewNote || updated.RefundedAt != nil {
				t.Fatalf("rejected reversal changed purchase: %+v", updated)
			}
			if harness.balance(ledgermodels.UserSpendableCoinsAccount(buyer)) != balance || harness.balance(ledgermodels.PlatformUnrecoveredCoinClawbackAccount()) != loss {
				t.Fatal("rejected reversal changed coins or recorded a false loss")
			}
			harness.AssertLedgerHealthy()
		})
	}
}
