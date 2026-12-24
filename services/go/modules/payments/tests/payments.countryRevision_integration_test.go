package payments_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	moneytesting "nantty/modules/ledger/src/databases/moneyTesting"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
)

func TestCountryRevisionMigrationAndTransaction(t *testing.T) {
	database := moneytesting.OpenTestDatabaseOrSkip(t)
	schema := moneytesting.CreateEmptySchema(t, database, "country_revision")
	table := pgx.Identifier{schema, "profiles"}.Sanitize()
	if _, err := database.Exec("CREATE TABLE " + table + " (id uuid PRIMARY KEY, country_code text, theme text)"); err != nil {
		t.Fatal(err)
	}
	id := uuid.New()
	if _, err := database.Exec("INSERT INTO "+table+" VALUES ($1, 'NG', 'light')", id); err != nil {
		t.Fatal(err)
	}
	paymentstesting.ApplyCountryRevisionMigration(t, database, schema)
	check := func(expected int64) {
		t.Helper()
		var revision int64
		if err := database.QueryRow("SELECT country_revision FROM "+table+" WHERE id = $1", id).Scan(&revision); err != nil || revision != expected {
			t.Fatalf("revision = %d, want %d: %v", revision, expected, err)
		}
	}
	check(1)
	if _, err := database.Exec("UPDATE "+table+" SET country_code = ' ng ', theme = 'dark', country_revision = 99 WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	check(1)
	tx, err := database.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec("UPDATE "+table+" SET country_code = 'GH' WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	check(1)
	for _, country := range []string{"GH", "NG"} {
		if _, err := database.Exec("UPDATE "+table+" SET country_code = $2 WHERE id = $1", id, country); err != nil {
			t.Fatal(err)
		}
	}
	check(3)
}
