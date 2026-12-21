package creators_test

import (
	"database/sql"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"testing"
)

func configureCreatorApprovalFixture(t *testing.T, db *sql.DB, harness *creatorsHarness) {
	t.Helper()
	schema := "test_users_" + uuid.NewString()
	table := pgx.Identifier{schema, "profiles"}.Sanitize()
	if _, err := db.Exec("CREATE SCHEMA " + pgx.Identifier{schema}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec("DROP SCHEMA " + pgx.Identifier{schema}.Sanitize() + " CASCADE") })
	if _, err := db.Exec("CREATE TABLE " + table + " (account_id uuid PRIMARY KEY, kind text NOT NULL, creator_status text NOT NULL, status text NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	harness.module.Program.Container.Settings.UsersSchema = schema
}
func (h *creatorsHarness) approvePersonalProfile(userID string) {
	h.t.Helper()
	table := pgx.Identifier{h.module.Program.Container.Settings.UsersSchema, "profiles"}.Sanitize()
	if _, err := h.database.Exec("INSERT INTO "+table+" (account_id, kind, creator_status, status) VALUES ($1, 'personal', 'approved', 'active') ON CONFLICT (account_id) DO NOTHING", userID); err != nil {
		h.t.Fatal(err)
	}
}
