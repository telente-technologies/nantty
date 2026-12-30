package models_test

import (
	"reflect"
	"testing"

	"nantty/modules/payments/src/modules/gateway/models"
)

func TestPlatformCollectedCheckoutGroupsAllocateVerifiedFeesToEveryGroup(t *testing.T) {
	for _, test := range []struct {
		name    string
		amounts []int64
		modes   []string
		fee     int64
		want    []int64
	}{
		{name: "direct higher than estimate", amounts: []int64{100_000}, modes: []string{"direct"}, fee: 2_000, want: []int64{2_000}},
		{name: "direct lower than estimate", amounts: []int64{100_000}, modes: []string{"direct"}, fee: 500, want: []int64{500}},
		{name: "direct no fee", amounts: []int64{100_000}, modes: []string{"direct"}, want: []int64{0}},
		{name: "mixed higher fee", amounts: []int64{100_000, 300_000}, modes: []string{"direct", "escrow"}, fee: 8_000, want: []int64{2_000, 6_000}},
		{name: "mixed lower fee", amounts: []int64{100_000, 300_000}, modes: []string{"direct", "escrow"}, fee: 1_000, want: []int64{250, 750}},
		{name: "all direct rounding", amounts: []int64{1, 1, 1}, modes: []string{"direct", "direct", "direct"}, fee: 1, want: []int64{1, 0, 0}},
		{name: "mixed largest remainder", amounts: []int64{1, 1, 8}, modes: []string{"direct", "escrow", "direct"}, fee: 4, want: []int64{1, 0, 3}},
		{name: "large integer weights", amounts: []int64{1 << 61, 1 << 61}, modes: []string{"direct", "escrow"}, fee: 1_001, want: []int64{501, 500}},
	} {
		t.Run(test.name, func(t *testing.T) {
			groups := make([]models.CheckoutGroupAllocation, len(test.amounts))
			for index, amount := range test.amounts {
				estimate := min(amount, 1_400)
				groups[index] = models.CheckoutGroupAllocation{AmountMinor: amount, PaymentMode: test.modes[index], EstimatedFeeMinor: estimate, ShareMinor: amount - estimate}
			}
			original := append([]models.CheckoutGroupAllocation(nil), groups...)
			settled := models.SettleCheckoutGroups(groups, test.fee, true)
			var allocated, gross, applied int64
			for index, group := range settled {
				if group.ProviderFeeMinor != test.want[index] || group.AppliedAmountMinor != group.AmountMinor {
					t.Fatalf("group %d: fee=%d applied=%d, want fee=%d applied=%d", index, group.ProviderFeeMinor, group.AppliedAmountMinor, test.want[index], group.AmountMinor)
				}
				if group.IsDirect() && group.ShareMinor != group.AmountMinor-group.ProviderFeeMinor {
					t.Fatalf("direct group %d retained an estimated share: %+v", index, group)
				}
				allocated += group.ProviderFeeMinor
				gross += group.AmountMinor
				applied += group.AppliedAmountMinor
			}
			if allocated != test.fee || applied != gross || !reflect.DeepEqual(groups, original) {
				t.Fatalf("fee/gross conservation or immutable quote failed: allocated=%d fee=%d applied=%d gross=%d", allocated, test.fee, applied, gross)
			}
		})
	}
}

func TestEstimateLocalCheckoutFeeDoesNotOverflow(t *testing.T) {
	for _, amount := range []int64{14_285_715, 1 << 61, 1<<63 - 1} {
		if got := models.EstimateLocalCheckoutFee(amount); got != 200_000 {
			t.Fatalf("fee for %d = %d, want 200000", amount, got)
		}
	}
}
