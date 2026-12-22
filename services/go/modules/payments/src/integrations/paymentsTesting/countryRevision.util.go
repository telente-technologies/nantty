package paymentstesting

import (
	"context"
	"database/sql"
	"testing"

	"github.com/jackc/pgx/v5"

	usersmigrations "nantty/modules/users/src/migrations"
)

func ApplyCountryRevisionMigration(t *testing.T, database *sql.DB, schema string) {
	t.Helper()
	migration, err := usersmigrations.Files.ReadFile("20261215160000_profile_country_revision.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	transaction, err := database.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer transaction.Rollback()
	if _, err := transaction.Exec("SET LOCAL search_path TO " + pgx.Identifier{schema}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	if _, err := transaction.Exec(string(migration)); err != nil {
		t.Fatal(err)
	}
	if err := transaction.Commit(); err != nil {
		t.Fatal(err)
	}
}
