package models_test

import (
	"testing"

	"nantty/modules/payments/src/modules/gateway/models"
)

func TestLocalFeeEstimate(t *testing.T) {
	cases := map[int64]int64{100_000: 1_400, 250_000: 3_500, 10_000_000: 140_000, 14_285_715: 200_000, 50_000_000: 200_000}
	for amount, want := range cases {
		if got := models.EstimateLocalCheckoutFee(amount); got != want {
			t.Fatalf("fee for %d: got %d want %d", amount, got, want)
		}
	}
}

func TestCheckoutAllocationKeepsEveryKoboAndSplitsOnlyDirectGroups(t *testing.T) {
	groups, err := models.AllocateCheckoutGroups([]models.CheckoutGroupAllocation{
		{OrderId: "o-escrow", PaymentMode: "escrow", SellerUserId: "s1", AmountMinor: 1_000_000, EscrowFeeMinor: 15_000},
		{OrderId: "o-direct", PaymentMode: "direct", SellerUserId: "s2", Subaccount: "ACCT_s2", AmountMinor: 2_000_000},
		{OrderId: "o-business", PaymentMode: "escrow", SellerUserId: "s3", AmountMinor: 333_333, EscrowFeeMinor: 3_333},
	})
	if err != nil {
		t.Fatal(err)
	}
	var feeTotal int64
	for _, group := range groups {
		feeTotal += group.EstimatedFeeMinor
	}
	if feeTotal != models.EstimateLocalCheckoutFee(3_333_333) {
		t.Fatalf("allocated fees %d", feeTotal)
	}
	direct := groups[1]
	if direct.ShareMinor != direct.AmountMinor-direct.EstimatedFeeMinor || direct.EscrowFeeMinor != 0 || groups[0].ShareMinor != 0 {
		t.Fatalf("groups %+v", groups)
	}
	settled := models.SettleCheckoutGroups(groups, 52_000)
	var applied, fees int64
	for _, group := range settled {
		applied += group.AppliedAmountMinor
		fees += group.ProviderFeeMinor
	}
	if settled[1].ProviderFeeMinor == direct.EstimatedFeeMinor || settled[1].AppliedAmountMinor != direct.AmountMinor-settled[1].ProviderFeeMinor {
		t.Fatalf("direct settlement %+v", settled[1])
	}
	if fees != 52_000 || applied+settled[1].ProviderFeeMinor != 3_333_333 {
		t.Fatalf("fees %d applied %d", fees, applied)
	}
	if _, err := models.AllocateCheckoutGroups([]models.CheckoutGroupAllocation{{OrderId: "x", PaymentMode: "direct", AmountMinor: 100}}); err == nil {
		t.Fatal("a direct group without a subaccount must be refused")
	}
}

func TestVerifiedProviderFeeReplacesEstimateForDirectSale(t *testing.T) {
	groups, err := models.AllocateCheckoutGroups([]models.CheckoutGroupAllocation{{
		OrderId: "direct-order", PaymentMode: "direct", SellerUserId: "seller", Subaccount: "sub_seller", AmountMinor: 100_000,
	}})
	if err != nil {
		t.Fatal(err)
	}
	settled := models.SettleCheckoutGroups(groups, 2_000)
	if len(settled) != 1 || settled[0].ProviderFeeMinor != 2_000 || settled[0].AppliedAmountMinor != 98_000 {
		t.Fatalf("verified fee must determine the direct seller net, got %+v", settled)
	}
}

func TestProRataAllocationGivesRemaindersToTheFirstGroups(t *testing.T) {
	parts := models.AllocateProRata(100, []int64{1, 1, 1})
	if parts[0]+parts[1]+parts[2] != 100 || parts[0] != 34 {
		t.Fatalf("parts %v", parts)
	}
	if parts := models.AllocateProRata(10, []int64{0, 5, 0}); parts[1] != 10 || parts[0] != 0 {
		t.Fatalf("parts %v", parts)
	}
}

func TestProRataAllocationGivesTheRemainderToTheLargestFractionsAndNeverOverflows(t *testing.T) {
	if parts := models.AllocateProRata(10, []int64{1, 1, 8}); parts[0] != 1 || parts[1] != 1 || parts[2] != 8 {
		t.Fatalf("exact split: %v", parts)
	}
	if parts := models.AllocateProRata(100, []int64{10, 10, 79}); parts[0]+parts[1]+parts[2] != 100 || parts[2] != 80 {
		t.Fatalf("the leftover unit goes to the largest fraction, not index 0: %v", parts)
	}
	huge := int64(1) << 62
	parts := models.AllocateProRata(huge, []int64{huge, huge, huge})
	if parts[0]+parts[1]+parts[2] != huge || parts[0] < 0 || parts[2] < 0 {
		t.Fatalf("large totals and weights must not overflow: %v", parts)
	}
}

func TestCheckoutGroupsWhoseTotalWouldOverflowAreRefused(t *testing.T) {
	huge := int64(1) << 62
	groups := []models.CheckoutGroupAllocation{{AmountMinor: huge, PaymentMode: "escrow"}, {AmountMinor: huge, PaymentMode: "escrow"}}
	if _, err := models.AllocateCheckoutGroups(groups); err == nil || err.Error() != "the checkout total is too large" {
		t.Fatalf("an overflowing checkout total must be refused, got %v", err)
	}
}
