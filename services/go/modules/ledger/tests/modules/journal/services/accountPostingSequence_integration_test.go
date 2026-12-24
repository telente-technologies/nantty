package services_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestAccountPostingSequenceSerializesConcurrentAndReplayedCredits(t *testing.T) {
	harness := startLedgerAgainstFreshSchema(t)
	const count = 12
	errors := make(chan error, count)
	var wait sync.WaitGroup
	for index := range count {
		wait.Add(1)
		go func(index int) {
			defer wait.Done()
			request := issueCoinsEntry(fmt.Sprintf("sequence-%d", index), "sequence-user", 5)
			if _, err := harness.post(request); err != nil {
				errors <- err
				return
			}
			_, err := harness.post(request)
			errors <- err
		}(index)
	}
	wait.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Fatal(err)
		}
	}
	schema := pgx.Identifier{harness.schema}.Sanitize()
	rows, err := harness.database.Query(`SELECT l.account_sequence, l.balance_after_minor FROM ` + schema + `.journal_lines l JOIN ` + schema + `.ledger_accounts a ON a.id = l.account_id WHERE a.code = 'user:sequence-user:coins' ORDER BY l.account_sequence`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var sequence, balance int64
		if err := rows.Scan(&sequence, &balance); err != nil {
			t.Fatal(err)
		}
		seen++
		if sequence != int64(seen) || balance != int64(seen*5) {
			t.Fatalf("posting %d: sequence=%d balance=%d", seen, sequence, balance)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if seen != count {
		t.Fatalf("postings = %d, want %d (idempotent replay must not append)", seen, count)
	}
	harness.assertLedgerHealthy()
}
