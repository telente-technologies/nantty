package services

import (
	"context"
	"database/sql"

	"nantty/modules/ledger/src/databases"
	paymentmodels "nantty/modules/payments/src/modules/gateway/models"
	"nantty/modules/wallet/src/modules/coins/dtos"
)

func (balances CoinBalances) QuoteEligibleEarnedConversion(ctx context.Context, userId string, coins int64, currency string) (dtos.CoinConversionQuoteDto, error) {
	var quote dtos.CoinConversionQuoteDto
	if err := balances.Container.Payments.RequireVerificationLevel(ctx, userId, paymentmodels.VerificationLevelPayout); err != nil {
		return quote, err
	}
	if err := balances.Container.Payments.RequirePayoutAccountVerified(ctx, userId); err != nil {
		return quote, err
	}
	err := databases.RunInMoneyTransaction(ctx, balances.Container.Resources.Database, func(ctx context.Context, tx *sql.Tx) error {
		if err := balances.RequireCreatorCashoutEligibility(ctx, tx, userId); err != nil {
			return err
		}
		var err error
		quote, err = balances.QuoteEarnedConversion(ctx, coins, currency)
		return err
	})
	return quote, err
}
