package services_test

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"nantty/modules/ledger/src/migrations"
)

func TestAccountOrderBackfillUsesBalanceChainAndRejectsAmbiguity(t *testing.T) {
	for _, ambiguous := range []bool{false, true} {
		name := "clock-skewed unique chain"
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
			if !ambiguous {
				_, err := harness.database.Exec("ALTER TABLE " + schema + ".journal_entries DISABLE TRIGGER USER; UPDATE " + schema + ".journal_entries SET posted_at = posted_at + interval '30 days' WHERE reference = 'legacy-credit-a'; UPDATE " + schema + ".journal_entries SET posted_at = posted_at - interval '30 days' WHERE reference = 'legacy-spend'; ALTER TABLE " + schema + ".journal_entries ENABLE TRIGGER USER")
				if err != nil {
					t.Fatal(err)
				}
			}
			_, err := harness.database.Exec("DROP TRIGGER journal_line_account_order_no_truncate ON " + schema + ".journal_line_account_order; DROP TRIGGER journal_line_account_order_append_only ON " + schema + ".journal_line_account_order; DROP TRIGGER journal_lines_capture_account_order ON " + schema + ".journal_lines; DROP FUNCTION " + schema + ".capture_journal_line_account_order(); DROP TABLE " + schema + ".journal_line_account_order")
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
			migration, err := migrations.Files.ReadFile("20261220140000_journal_line_account_order.up.sql")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := connection.ExecContext(context.Background(), "BEGIN"); err != nil {
				t.Fatal(err)
			}
			_, err = connection.ExecContext(context.Background(), string(migration))
			if ambiguous {
				_, _ = connection.ExecContext(context.Background(), "ROLLBACK")
				if err == nil || !strings.Contains(err.Error(), "reviewed posting-order reconciliation") {
					t.Fatalf("ambiguous upgrade must fail closed, got %v", err)
				}
				var tableCount int
				if err := connection.QueryRowContext(context.Background(), "SELECT count(*) FROM information_schema.tables WHERE table_schema = $1 AND table_name = 'journal_line_account_order'", harness.schema).Scan(&tableCount); err != nil {
					t.Fatal(err)
				}
				if tableCount != 0 {
					t.Fatal("failed migration partially changed the schema")
				}
				return
			}
			if err != nil {
				_, _ = connection.ExecContext(context.Background(), "ROLLBACK")
				t.Fatal(err)
			}
			if _, err := connection.ExecContext(context.Background(), "COMMIT"); err != nil {
				t.Fatal(err)
			}
			harness.mustPost(issueCoinsEntry("after-upgrade", "legacy-user", 10))
			var firstReference, secondReference string
			rows, err := harness.database.QueryContext(context.Background(), "SELECT entries.reference FROM "+schema+".journal_line_account_order AS ordering JOIN "+schema+".journal_lines AS lines ON lines.id = ordering.line_id JOIN "+schema+".journal_entries AS entries ON entries.id = lines.entry_id JOIN "+schema+".ledger_accounts AS accounts ON accounts.id = ordering.account_id WHERE accounts.code = 'user:legacy-user:coins' ORDER BY ordering.account_version, ordering.line_number")
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			if !rows.Next() || rows.Scan(&firstReference) != nil || !rows.Next() || rows.Scan(&secondReference) != nil {
				t.Fatal("backfilled account posting order is incomplete")
			}
			if firstReference != "legacy-credit-a" || secondReference != "legacy-spend" {
				t.Fatalf("backfilled order = %q, %q, want credit then spend despite clock skew", firstReference, secondReference)
			}
			harness.assertLedgerHealthy()
		})
	}
}
