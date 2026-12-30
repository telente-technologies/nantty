package wallet_test

import (
	"nantty/modules/wallet/src/modules/payouts/services"
	"testing"
	"time"
)

func TestCreatorPayoutPeriod(t *testing.T) {
	for _, tc := range []struct {
		anchor, now, period string
		ok                  bool
	}{
		{"", "2026-12-01T00:00:00Z", "", false},
		{"0001-01-01", "2026-12-01T00:00:00Z", "2026-11-23", true},
		{"bad", "2026-12-01T00:00:00Z", "", false},
		{"2026-12-01", "2026-11-30T23:59:59Z", "", false},
		{"2026-12-01", "2026-12-14T23:59:59Z", "2026-12-01", true},
		{"2026-12-01", "2026-12-15T00:00:00Z", "2026-12-15", true},
		{"2026-12-01", "2026-12-14T19:00:00-05:00", "2026-12-15", true},
		{"2026-12-01", "2026-12-15T00:30:00+01:00", "2026-12-01", true},
		{"2026-12-01", "2026-11-30T19:00:00-05:00", "2026-12-01", true},
	} {
		now, err := time.Parse(time.RFC3339, tc.now)
		if err != nil {
			t.Fatal(err)
		}
		got, ok := services.CreatorPayoutPeriod(tc.anchor, now)
		if got != tc.period || ok != tc.ok {
			t.Errorf("%+v: got %q, %v", tc, got, ok)
		}
	}
}

func TestCreatorPayoutPeriodReference(t *testing.T) {
	reference := services.CreatorPayoutPeriodReference("creator", "NGN", "2026-12-01")
	if len(reference) > 60 || reference != services.CreatorPayoutPeriodReference("creator", "NGN", "2026-12-01") {
		t.Fatal("period references must fit the movement schema and remain stable")
	}
	for _, other := range []string{
		services.CreatorPayoutPeriodReference("other", "NGN", "2026-12-01"),
		services.CreatorPayoutPeriodReference("creator", "USD", "2026-12-01"),
		services.CreatorPayoutPeriodReference("creator", "NGN", "2026-12-15"),
	} {
		if reference == other {
			t.Fatal("distinct payout scopes must have distinct references")
		}
	}
}
