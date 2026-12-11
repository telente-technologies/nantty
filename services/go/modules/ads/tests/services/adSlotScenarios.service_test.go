package services_test

import (
	"testing"

	"nantty/modules/ads/src/services"
	"nantty/modules/ads/src/types"
)

func TestSlotKindsServeOnlyTheirCreativeFormats(t *testing.T) {
	cases := []struct {
		slot    string
		allowed []string
		denied  []string
	}{
		{services.SlotClipBetween, []string{"clip", "live"}, []string{"feed_post", "product", "story", "store"}},
		{services.SlotStory, []string{"story", "clip"}, []string{"feed_post", "live", "product"}},
		{services.SlotLiveBreak, []string{"live"}, []string{"clip", "feed_post", "product"}},
		{services.SlotPreRoll, []string{"feed_post", "clip"}, []string{"live", "product", "store"}},
		{services.SlotFeedCommentThread, []string{"feed_post", "product", "store"}, []string{"clip", "live", "story"}},
	}
	for _, testCase := range cases {
		for _, format := range testCase.allowed {
			if !services.CreativeFitsSlotKind(format, testCase.slot) {
				t.Errorf("%s should accept %s", testCase.slot, format)
			}
		}
		for _, format := range testCase.denied {
			if services.CreativeFitsSlotKind(format, testCase.slot) {
				t.Errorf("%s should reject %s", testCase.slot, format)
			}
		}
	}
}

func TestStoreAndProfileAdsServeOnlyInFeedPostsAndCommentThreads(t *testing.T) {
	for _, sourceType := range []string{"store", "profile"} {
		creative := types.Creative{Format: "feed_post"}
		creative.Source.Type = sourceType
		if !services.CreativeFitsSlot(creative, services.SlotFeedPost) || !services.CreativeFitsSlot(creative, services.SlotFeedCommentThread) {
			t.Fatalf("%s ad should serve in feed posts and comment threads", sourceType)
		}
		if services.CreativeFitsSlot(creative, services.SlotPreRoll) {
			t.Fatalf("%s ad must not serve as a pre-roll", sourceType)
		}
	}
}

func TestSlotKindsMapToAdvertiserPlacements(t *testing.T) {
	expected := map[string]string{services.SlotClipBetween: "clips", services.SlotStory: "stories", services.SlotLiveBreak: "live", services.SlotFeedCommentThread: "feed", services.SlotPostRoll: "feed"}
	for slot, placement := range expected {
		if got, ok := services.PlacementForSlotKind(slot); !ok || got != placement {
			t.Errorf("%s maps to %q, want %q", slot, got, placement)
		}
	}
	if _, ok := services.PlacementForSlotKind("unknown"); ok {
		t.Fatal("unknown slot kinds must not map to a placement")
	}
	if services.NormalizePlacementAlias("live_discovery") != "live" {
		t.Fatal("live_discovery should normalise to live")
	}
}

func TestPlanAdLoadDeclinesAdsByPlan(t *testing.T) {
	cases := []struct {
		percent, roll int
		want          string
	}{
		{0, 0, "plan_ad_free"},
		{100, 99, ""},
		{50, 49, ""},
		{50, 50, "plan_ad_load"},
	}
	for _, testCase := range cases {
		if got := services.AdLoadDeclineReason(testCase.percent, testCase.roll); got != testCase.want {
			t.Errorf("percent %d roll %d: got %q want %q", testCase.percent, testCase.roll, got, testCase.want)
		}
	}
	index := 3
	key := services.AdLoadSlotKey{UserId: "u", SessionId: "s", SlotKind: services.SlotFeedPost, SlotIndex: &index}
	if services.AdLoadRoll(key) != services.AdLoadRoll(key) {
		t.Fatal("ad load roll must be stable for the same slot")
	}
}

func TestQualifiedViewRulesPerSlot(t *testing.T) {
	if rule := services.QualificationRuleForSlot(services.SlotPreRoll, 4); rule.WatchMs != 5_000 {
		t.Fatalf("short pre-roll needs at least 5s, got %d", rule.WatchMs)
	}
	if rule := services.QualificationRuleForSlot(services.SlotPreRoll, 600); rule.WatchMs != 30_000 {
		t.Fatalf("long pre-roll caps at 30s, got %d", rule.WatchMs)
	}
	if rule := services.QualificationRuleForSlot(services.SlotClipBetween, 0); rule.WatchMs != 2_000 || rule.VisiblePercent != 50 {
		t.Fatalf("reel ads need 2s at 50%% visible, got %+v", rule)
	}
	if rule := services.QualificationRuleForSlot(services.SlotFeedPost, 0); rule.WatchMs != 1_000 {
		t.Fatalf("feed ads need 1s, got %d", rule.WatchMs)
	}
}
