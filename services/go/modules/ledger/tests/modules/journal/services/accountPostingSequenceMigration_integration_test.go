package services_test

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"nantty/modules/ledger/src/migrations"
)

func TestPostingSequenceUpgradeReconstructsBalancesOrRejectsAmbiguity(t *testing.T) {
	for _, ambiguous := range []bool{false, true} {
		name := "unique chain"
		if ambiguous {
			name = "ambiguous chain"
		}
		t.Run(name, func(t *testing.T) {
			harness := startLedgerAgainstFreshSchema(t)
			harness.mustPost(issueCoinsEntry("legacy-credit-a", "legacy-user", 100))
			if ambiguous {
				harness.mustPost(spendCoinsEntry("legacy-spend", "legacy-user", 100))
				harness.mustPost(issueCoinsEntry("legacy-credit-b", "legacy-user", 100))
			} else {
				harness.mustPost(spendCoinsEntry("legacy-spend", "legacy-user", 40))
			}
			schema := pgx.Identifier{harness.schema}.Sanitize()
			_, err := harness.database.Exec(`DROP TRIGGER journal_lines_assign_account_sequence ON ` + schema + `.journal_lines; DROP FUNCTION ` + schema + `.assign_account_posting_sequence(); ALTER TABLE ` + schema + `.journal_lines DROP COLUMN account_sequence`)
			if err != nil {
				t.Fatal(err)
			}
			connection, err := harness.database.Conn(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer connection.Close()
			if _, err := connection.ExecContext(context.Background(), "SET search_path TO "+schema); err != nil {
				t.Fatal(err)
			}
			defer connection.ExecContext(context.Background(), "RESET search_path")
			migration, err := migrations.Files.ReadFile("20261218120000_account_posting_sequence.up.sql")
			if err != nil {
				t.Fatal(err)
			}
			transaction, err := connection.BeginTx(context.Background(), nil)
			if err != nil {
				t.Fatal(err)
			}
			_, err = transaction.ExecContext(context.Background(), string(migration))
			if ambiguous {
				_ = transaction.Rollback()
				if err == nil || !strings.Contains(err.Error(), "reviewed posting-order reconciliation") {
					t.Fatalf("ambiguous upgrade must fail closed, got %v", err)
				}
				var columnCount int
				if err := connection.QueryRowContext(context.Background(), `SELECT count(*) FROM information_schema.columns WHERE table_schema = $1 AND table_name = 'journal_lines' AND column_name = 'account_sequence'`, harness.schema).Scan(&columnCount); err != nil {
					t.Fatal(err)
				}
				if columnCount != 0 {
					t.Fatal("failed migration partially changed the schema")
				}
				return
			}
			if err != nil {
				_ = transaction.Rollback()
				t.Fatal(err)
			}
			if err := transaction.Commit(); err != nil {
				t.Fatal(err)
			}
			harness.mustPost(issueCoinsEntry("after-upgrade", "legacy-user", 10))
			var sequence, balance int64
			if err := connection.QueryRowContext(context.Background(), `SELECT l.account_sequence, l.balance_after_minor FROM journal_lines l JOIN journal_entries e ON e.id = l.entry_id JOIN ledger_accounts a ON a.id = l.account_id WHERE e.reference = 'after-upgrade' AND a.code = 'user:legacy-user:coins'`).Scan(&sequence, &balance); err != nil {
				t.Fatal(err)
			}
			if sequence != 3 || balance != 70 {
				t.Fatalf("upgraded posting sequence=%d balance=%d, want 3 and 70", sequence, balance)
			}
			harness.assertLedgerHealthy()
		})
	}
}
