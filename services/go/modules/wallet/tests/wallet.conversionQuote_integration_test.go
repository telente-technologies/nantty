package wallet_test

import (
	coinservices "nantty/modules/wallet/src/modules/coins/services"
	"testing"
)

func TestConversionServiceRequiresPositiveReviewedQuote(t *testing.T) {
	zero, negative := int64(0), int64(-1)
	for _, expected := range []*int64{nil, &zero, &negative} {
		_, err := (coinservices.CoinBalances{}).ConvertEarnedCoinsToCashInTransaction(t.Context(), nil, coinservices.EarnedCoinConversionInput{
			Coins: 180, Currency: "NGN", ExpectedCashMinor: expected,
		})
		if err == nil {
			t.Fatal("conversion must reject an absent or non-positive reviewed quote")
		}
	}
}
