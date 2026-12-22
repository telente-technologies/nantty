package ads_test

import (
	"math"
	"testing"

	"nantty/modules/ads/src/services"
)

func TestRevenueSplitPreservesLargeCharge(t *testing.T) {
	for _, tc := range []struct {
		charge, share, creator int64
	}{
		{math.MaxInt64, 4000, 3689348814741910323},
		{math.MaxInt64, 10000, math.MaxInt64},
		{3, 5000, 2},
		{5, 5000, 2},
	} {
		split := services.SplitRevenueBetweenCreatorAndPlatform(tc.charge, tc.share, 10000, true)
		if split.CreatorMicros != tc.creator || split.PlatformMicros != tc.charge-tc.creator {
			t.Fatalf("charge %d share %d: %+v", tc.charge, tc.share, split)
		}
	}
}
