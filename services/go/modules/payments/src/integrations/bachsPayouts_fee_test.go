package integrations

import (
    "math"
    "testing"
)

func TestBachsPayoutFeeMinorBoundaries(t *testing.T) {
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
        if got := bachsPayoutFeeMinor(tc.currency, tc.amount); got != tc.want {
            t.Errorf("%s amount %d: got %d want %d", tc.currency, tc.amount, got, tc.want)
        }
    }
}
