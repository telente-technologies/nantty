package payments_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	moneytesting "nantty/modules/ledger/src/databases/moneyTesting"
	usersmigrations "nantty/modules/users/src/migrations"
)

func TestCountryRevisionReaderPrivileges(t *testing.T) {
	database := moneytesting.OpenTestDatabaseOrSkip(t)
	schema := moneytesting.CreateFreshSchemaWithMigrations(t, database, "country_reader", usersmigrations.Files)
	table := pgx.Identifier{schema, "profiles"}.Sanitize()
	id, account := uuid.NewString(), uuid.NewString()
	if _, err := database.Exec("INSERT INTO "+table+" (id, account_id, kind, handle, country_code, created_at, updated_at) VALUES ($1, $2, 'personal', $3, 'NG', now(), now())", id, account, uuid.NewString()); err != nil {
		t.Fatal(err)
	}
	query := "SELECT COALESCE(country_code, ''), id::text, country_revision FROM " + table + " WHERE account_id = $1::uuid AND kind = 'personal'"
	tx, err := database.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("SET LOCAL ROLE nantty_readers"); err != nil {
		t.Fatal(err)
	}
	checkRead := func(statement string) {
		t.Helper()
		var country, profile string
		var revision int64
		if err := tx.QueryRow(statement, account).Scan(&country, &profile, &revision); err != nil || country != "NG" || profile != id || revision != 1 {
			t.Fatalf("country=%q profile=%q revision=%d: %v", country, profile, revision, err)
		}
	}
	checkRead(query)
	checkRead(query + " FOR SHARE")
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	if _, err := database.ExecContext(ctx, "UPDATE "+table+" SET country_code = 'GH' WHERE id = $1", id); err == nil {
		t.Fatal("reader's FOR SHARE did not block a country update")
	}
	if _, err := tx.Exec("UPDATE "+table+" SET country_revision = 999 WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	checkRead(query)
	for _, column := range []string{"country_code", "account_id", "bio"} {
		if _, err := tx.Exec("SAVEPOINT denied_write"); err != nil {
			t.Fatal(err)
		}
		_, err := tx.Exec("UPDATE "+table+" SET "+pgx.Identifier{column}.Sanitize()+" = "+pgx.Identifier{column}.Sanitize()+" WHERE id = $1", id)
		var state interface{ SQLState() string }
		if err == nil || !errors.As(err, &state) || state.SQLState() != "42501" {
			t.Fatalf("update %s: expected insufficient privilege, got %v", column, err)
		}
		if _, err := tx.Exec("ROLLBACK TO SAVEPOINT denied_write"); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	var revision int64
	if err := database.QueryRow("SELECT country_revision FROM "+table+" WHERE id = $1", id).Scan(&revision); err != nil || revision != 1 {
		t.Fatalf("revision after rollback = %d: %v", revision, err)
	}
	for _, country := range []string{"GH", "NG"} {
		if _, err := database.Exec("UPDATE "+table+" SET country_code = $2 WHERE id = $1", id, country); err != nil {
			t.Fatal(err)
		}
	}
	tx, err = database.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("SET LOCAL ROLE nantty_readers"); err != nil {
		t.Fatal(err)
	}
	for _, attempted := range []int{0, 1, 999} {
		if err := tx.QueryRow("UPDATE "+table+" SET country_revision = $2 WHERE id = $1 RETURNING country_revision", id, attempted).Scan(&revision); err != nil || revision != 3 {
			t.Fatalf("revision after attempted reset to %d = %d: %v", attempted, revision, err)
		}
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	testCountryReaderGrantRollback(t, database, schema, query, account)
}

func testCountryReaderGrantRollback(t *testing.T, database *sql.DB, schema, query, account string) {
	t.Helper()
	tx, err := database.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("SET LOCAL search_path TO " + pgx.Identifier{schema}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	down, err := usersmigrations.Files.ReadFile("20261215170000_grant_country_revision_reader_lock.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(string(down)); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec("SET LOCAL ROLE nantty_readers"); err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(query, account)
	var state interface{ SQLState() string }
	if err == nil || !errors.As(err, &state) || state.SQLState() != "42501" {
		t.Fatal(fmt.Errorf("expected permission denial after down migration: %v", err))
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	tx, err = database.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("SET LOCAL ROLE nantty_readers"); err != nil {
		t.Fatal(err)
	}
	var country, profile string
	var revision int64
	if err := tx.QueryRow(query+" FOR SHARE", account).Scan(&country, &profile, &revision); err != nil || revision != 3 {
		t.Fatalf("read after migration rollback: revision=%d: %v", revision, err)
	}
}
