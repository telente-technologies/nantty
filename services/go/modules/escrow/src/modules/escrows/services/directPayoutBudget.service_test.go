package services

import (
	"math"
	"testing"
)

func TestDirectPayoutBudget(t *testing.T) {
	quote := func(amount int64) (int64, error) {
		fee := amount / 100
		if amount%100 != 0 {
			fee++
		}
		return min(max(fee, 100), 1500), nil
	}
	for _, test := range []struct {
		budget, amount, fee int64
		valid               bool
	}{
		{0, 0, 0, false},
		{100, 0, 0, false},
		{101, 1, 100, true},
		{10100, 10000, 100, true},
		{10101, 10001, 101, true},
		{10102, 10001, 101, true},
		{10103, 10002, 101, true},
		{math.MaxInt64, math.MaxInt64 - 1500, 1500, true},
	} {
		amount, fee, err := directPayoutBudget(test.budget, quote)
		if (err == nil) != test.valid || test.valid && (amount != test.amount || fee != test.fee) {
			t.Errorf("budget %d: got amount %d fee %d error %v", test.budget, amount, fee, err)
		}
	}
	if _, _, err := directPayoutBudget(math.MaxInt64, func(int64) (int64, error) { return math.MaxInt64, nil }); err == nil {
		t.Fatal("overflowing fee quote must be rejected")
	}
	if _, _, err := directPayoutBudget(101, func(int64) (int64, error) { return 200, nil }); err == nil {
		t.Fatal("an excessive subsidy must be rejected")
	}
}
