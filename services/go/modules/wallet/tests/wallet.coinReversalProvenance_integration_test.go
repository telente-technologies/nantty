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

func TestReversedTransfersRestoreOriginalPurchasedLots(t *testing.T) {
	for _, test := range []struct {
		clock string
		coins int
	}{
		{clock: "equal", coins: 40},
		{clock: "backwards", coins: 140},
	} {
		t.Run(test.clock, func(t *testing.T) {
			harness := startWalletHarness(t, true)
			schema := pgx.Identifier{harness.LedgerSchema}.Sanitize()
			expression := "TIMESTAMPTZ '2000-01-01 00:00:00Z'"
			if test.clock == "backwards" {
				expression += " - (SELECT count(*) FROM " + schema + ".journal_entries) * INTERVAL '1 second'"
			}
			_, err := harness.Database.Exec("CREATE FUNCTION " + schema + `.skew_posting_clock() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN NEW.posted_at := ` + expression + `; RETURN NEW; END $$; CREATE TRIGGER skew_posting_clock BEFORE INSERT ON ` + schema + `.journal_entries FOR EACH ROW EXECUTE FUNCTION ` + schema + `.skew_posting_clock()`)
			if err != nil {
				t.Fatal(err)
			}
			sender, recipient := uuid.NewString(), uuid.NewString()
			a := startAndCompleteCoinPurchase(t, harness, sender, "restore-a")
			b := startAndCompleteCoinPurchase(t, harness, sender, "restore-b")
			token := harness.Tokens.UserAccessToken(sender)
			transfer := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "restore-transfer", map[string]any{"recipientUserId": recipient, "coins": test.coins})
			if transfer.Status != http.StatusCreated {
				t.Fatalf("transfer: %d %s", transfer.Status, transfer.Raw)
			}
			reviewer := harness.Tokens.StaffTokens(uuid.NewString(), "money.coins.review")
			transferId := transfer.Body["transferId"].(string)
			reversed := harness.Call(http.MethodPost, "/api/v1/admin/coins/transactions/"+transferId+"/reverse", reviewer.AccessToken, "restore-transfer-reversal", map[string]any{"reason": "Restore original lots"}, reviewer.StepUp())
			if reversed.Status != http.StatusOK {
				t.Fatalf("reverse transfer: %d %s", reversed.Status, reversed.Raw)
			}
			if balance := harness.balance(ledgermodels.UserSpendableCoinsAccount(sender)); balance != 200 {
				t.Fatalf("restored sender balance = %d, want 200", balance)
			}
			client := harness.wallet.Coins.Container.Client(harness.Database)
			for _, reference := range []string{b, a} {
				purchase, err := client.CoinPurchase.Query().Where(coinpurchase.Reference(reference)).Only(context.Background())
				if err != nil {
					t.Fatal(err)
				}
				result := harness.Call(http.MethodPost, "/api/v1/admin/coins/transactions/"+purchase.ID.String()+"/reverse", reviewer.AccessToken, "restore-purchase-"+purchase.ID.String(), map[string]any{"reason": "Refund restored purchase"}, reviewer.StepUp())
				if result.Status != http.StatusOK || result.Body["clawbackShortfallCoins"].(float64) != 0 {
					t.Fatalf("refund restored purchase: %d %s", result.Status, result.Raw)
				}
			}
			if balance := harness.balance(ledgermodels.UserSpendableCoinsAccount(sender)); balance != 0 {
				t.Fatalf("refunded sender balance = %d, want 0", balance)
			}
			if loss := harness.balance(ledgermodels.PlatformUnrecoveredCoinClawbackAccount()); loss != 0 {
				t.Fatalf("unexpected platform loss = %d", loss)
			}
			harness.AssertLedgerHealthy()
		})
	}
}
