package live_test

import (
	"net/http"
	"testing"
	"time"
)

func TestLikePointsCapAtTenPerMinuteAndPointsAreNotMoney(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	fan := harness.newUser("fan", "buyer")
	liveId := harness.goLive(host, nil)
	awarded := 0.0
	for range 14 {
		award := harness.expect("POST", "/api/v1/lives/"+liveId+"/engagement", &fan, "", map[string]any{"action": "like"}, http.StatusOK)
		awarded += award["awarded"].(float64)
	}
	if awarded != 10 {
		t.Fatalf("like points cap at 10 per minute, awarded %v", awarded)
	}
	mine := harness.expect("GET", "/api/v1/lives/"+liveId+"/points/me", &fan, "", nil, http.StatusOK)
	if mine["totalPoints"] != float64(10) || mine["likePointsThisMinute"] != float64(10) {
		t.Fatalf("unexpected points %v", mine)
	}
	harness.clock.Advance(2 * time.Minute)
	if again := harness.expect("POST", "/api/v1/lives/"+liveId+"/engagement", &fan, "", map[string]any{"action": "like"}, http.StatusOK); again["awarded"] != float64(1) {
		t.Fatalf("the cap resets after a minute: %v", again)
	}
	first := harness.expect("POST", "/api/v1/lives/"+liveId+"/engagement", &fan, "", map[string]any{"action": "share"}, http.StatusOK)["awarded"]
	second := harness.expect("POST", "/api/v1/lives/"+liveId+"/engagement", &fan, "", map[string]any{"action": "share"}, http.StatusOK)["awarded"]
	if first != float64(5) || second != float64(0) {
		t.Fatalf("share earns once per live: %v then %v", first, second)
	}
	harness.expect("POST", "/api/v1/lives/"+liveId+"/engagement", &fan, "", map[string]any{"action": "tip"}, http.StatusBadRequest)
	if len(harness.money.Charges) != 0 || len(harness.money.Balances) != 0 {
		t.Fatal("points must never touch the money gateway")
	}
}

func TestGiftBasedLeaderboardsAreRetired(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	viewer := harness.newUser("viewer", "buyer")
	liveId := harness.goLive(host, nil)
	for _, path := range []string{
		"/api/v1/lives/" + liveId + "/leaderboard",
		"/api/v1/rankings?board=supporter&scope=global&period=all",
		"/api/v1/creators/me/analytics/gifts/streams/" + liveId,
	} {
		harness.expect(http.MethodGet, path, &viewer, "", nil, http.StatusNotFound)
	}
}
