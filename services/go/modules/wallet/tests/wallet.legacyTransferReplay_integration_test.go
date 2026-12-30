package wallet_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	ledgerutils "nantty/modules/ledger/src/utils"
)

func TestLegacyCoinTransferCanReplayWithoutAQuote(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: needs Postgres")
	}
	harness := startWalletHarness(t, false)
	sender, recipient := uuid.NewString(), uuid.NewString()
	harness.buyCoinsOnTheWeb(sender, "web-coins-1")
	token := harness.Tokens.UserAccessToken(sender)
	initialBalance := harness.balance(ledgermodels.UserSpendableCoinsAccount(sender))
	body := map[string]any{"recipientUserId": recipient, "coins": 40, "expectedFeeBasisPoints": 200}
	first := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "legacy-transfer-key", body)
	if first.Status != http.StatusCreated {
		t.Fatalf("initial transfer: %d %s", first.Status, first.Raw)
	}
	table := pgx.Identifier{harness.walletSchema, "idempotent_requests"}.Sanitize()
	result, err := harness.Database.Exec("UPDATE "+table+" SET request_hash = $1 WHERE scope = $2 AND key = $3",
		ledgerutils.HashRequestFingerprint(recipient, int64(40), ""), sender+":coins.transfer", "legacy-transfer-key")
	if err != nil {
		t.Fatal(err)
	}
	if count, err := result.RowsAffected(); err != nil || count != 1 {
		t.Fatalf("legacy record update: %d %v", count, err)
	}
	replay := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "legacy-transfer-key", map[string]any{"recipientUserId": recipient, "coins": 40})
	if replay.Status != http.StatusCreated || replay.Body["transferId"] != first.Body["transferId"] {
		t.Fatalf("legacy replay: %d %s", replay.Status, replay.Raw)
	}
	missing := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "legacy-new-transfer", map[string]any{"recipientUserId": recipient, "coins": 40})
	if missing.Status != http.StatusConflict {
		t.Fatalf("new unquoted transfer: %d", missing.Status)
	}
	if harness.balance(ledgermodels.UserSpendableCoinsAccount(sender)) != initialBalance-40 {
		t.Fatal("replay changed balance")
	}
}
