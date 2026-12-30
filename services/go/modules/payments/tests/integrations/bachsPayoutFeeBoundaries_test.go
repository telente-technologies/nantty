package integrations_test

import (
	"math"
	"testing"

	"nantty/modules/payments/src/integrations"
)

func TestBachsPayoutFeeMinorBoundaries(t *testing.T) {
	provider, err := integrations.NewBachsProvider(integrations.BachsSettings{
		Environment: integrations.BachsSandbox, SecretKey: "sk_sandbox_test",
		SupportedCurrencies: []string{"NGN", "USD", "EUR"},
	})
	if err != nil { t.Fatal(err) }
	for _, tc := range []struct {
		currency string
		amount, want int64
	}{
		{"NGN", math.MaxInt64, 5000},
		{"USD", 10001, 101},
		{"USD", math.MaxInt64, 1500},
		{"EUR", 1001, 4},
		{"EUR", math.MaxInt64, 27670116110564328},
	} {
		got, err := provider.QuotePayoutFee(tc.currency, tc.amount)
		if err != nil || got != tc.want {
			t.Errorf("%s amount %d: got %d, %v; want %d", tc.currency, tc.amount, got, err, tc.want)
		}
	}
}
