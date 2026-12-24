package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	ledgerutils "nantty/modules/ledger/src/utils"
)

type profileCountry struct {
	Country   string
	ProfileID string
	Revision  int64
}

func (gateway *PaymentGateway) readProfileCountry(ctx context.Context, executor verificationLevelExecutor, userID string, lock bool) (profileCountry, error) {
	var facts profileCountry
	schema := gateway.Container.Settings.UsersSchema
	if schema == "" || !ledgerutils.IsUuid(userID) {
		return facts, ErrVerificationRequired
	}
	query := "SELECT COALESCE(country_code, ''), id::text, country_revision FROM " + pgx.Identifier{schema, "profiles"}.Sanitize() + " WHERE account_id = $1::uuid AND kind = 'personal'"
	if lock {
		query += " FOR SHARE"
	}
	err := executor.QueryRowContext(ctx, query, userID).Scan(&facts.Country, &facts.ProfileID, &facts.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		return profileCountry{}, ErrVerificationRequired
	}
	if err != nil {
		return profileCountry{}, err
	}
	facts.Country = strings.ToUpper(strings.TrimSpace(facts.Country))
	if facts.ProfileID == "" || facts.Revision <= 0 {
		return profileCountry{}, ErrVerificationRequired
	}
	return facts, nil
}
