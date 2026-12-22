package services_test

import (
	"testing"

	"nantty/modules/ads/src/services"
)

func TestPausedCreatorsAreLeftOutOfThePremiumPool(t *testing.T) {
	weights := []services.ConsumptionWeight{{CreatorUserId: "a", WatchSeconds: 10}, {CreatorUserId: "b", WatchSeconds: 20}}
	kept := services.ExcludePausedCreatorsFromConsumption(weights, map[string]bool{"b": true})
	if len(kept) != 1 || kept[0].CreatorUserId != "a" {
		t.Fatalf("kept %v", kept)
	}
	allocations, err := services.AllocatePremiumPoolByConsumption(1_000, "NGN", kept)
	if err != nil || len(allocations) != 1 || allocations[0].AmountMinor != 1_000 {
		t.Fatalf("the whole pool goes to eligible creators: %v %v", allocations, err)
	}
}
