package services

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"nantty/modules/ledger/src/modules/journal/models"
	"nantty/platform/httpserver"
)

var ErrCoinSpendingRestricted = httpserver.NewApiError(http.StatusForbidden, "COIN_SPENDING_RESTRICTED", "Coin spending is paused while an unresolved refund or chargeback shortfall is reviewed. Contact support.")

func (ledger *Ledger) RequireCoinSpendingAllowed(ctx context.Context, transaction *sql.Tx, walletSchema, userId string) error {
	if strings.TrimSpace(walletSchema) == "" || strings.TrimSpace(userId) == "" {
		return fmt.Errorf("coin spending policy requires a wallet schema and user ID")
	}
	if err := ledger.LockSpendableCoinAccounts(ctx, transaction, []models.JournalLineRequest{
		{Account: models.UserSpendableCoinsAccount(userId)},
	}); err != nil {
		return err
	}
	table := pgx.Identifier{walletSchema, "wallet_risk_flags"}.Sanitize()
	var restricted bool
	if err := transaction.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM "+table+" WHERE user_id = $1 AND resolved_at IS NULL AND coins_shortfall > 0)", userId).Scan(&restricted); err != nil {
		return fmt.Errorf("read coin spending restriction: %w", err)
	}
	if restricted {
		return ErrCoinSpendingRestricted
	}
	return nil
}
