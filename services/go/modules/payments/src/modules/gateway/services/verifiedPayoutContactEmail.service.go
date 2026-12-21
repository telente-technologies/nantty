package services

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
	"strings"

	"github.com/jackc/pgx/v5"
	ledgerutils "nantty/modules/ledger/src/utils"
)

func (gateway *PaymentGateway) verifiedPayoutContactEmail(ctx context.Context, tx *sql.Tx, userID string) (string, error) {
	schema := gateway.Container.Settings.AccountDirectorySchema
	if schema == "" || !ledgerutils.IsUuid(userID) {
		return "", ErrVerifyEmailRequired
	}
	var email string
	err := tx.QueryRowContext(ctx, "SELECT COALESCE(email, '') FROM "+pgx.Identifier{schema, "accounts"}.Sanitize()+" WHERE id = $1::uuid AND email_verified_at IS NOT NULL AND status = 'active'", userID).Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrVerifyEmailRequired
	}
	if err != nil {
		return "", err
	}
	email = strings.TrimSpace(email)
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return "", ErrVerifyEmailRequired
	}
	return email, nil
}
