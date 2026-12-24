package services

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"nantty/platform/httpserver"
)

func (program CreatorProgram) approvedPersonalProfile(ctx context.Context, tx *sql.Tx, userID string) (bool, error) {
	schema := program.Container.Settings.UsersSchema
	if schema == "" {
		schema = "users"
	}
	table := pgx.Identifier{schema, "profiles"}.Sanitize()
	var approved bool
	err := tx.QueryRowContext(ctx, "SELECT creator_status = 'approved' AND status = 'active' FROM "+table+" WHERE account_id = $1 AND kind = 'personal' FOR SHARE", userID).Scan(&approved)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	return approved, nil
}
func (program CreatorProgram) requireApprovedPersonalProfile(ctx context.Context, tx *sql.Tx, userID string) error {
	approved, err := program.approvedPersonalProfile(ctx, tx, userID)
	if err != nil {
		return err
	}
	if !approved {
		return httpserver.NewApiError(http.StatusForbidden, "CREATOR_APPROVAL_REQUIRED", "An approved personal Creator Program application is required.")
	}
	return nil
}
