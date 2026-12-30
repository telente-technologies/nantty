package live_test

import (
	"net/http"
	"testing"
)

func TestLiveGamificationRoutesAreRetired(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	viewer := harness.newUser("viewer", "buyer")
	liveID := harness.goLive(host, nil)
	for _, action := range []string{"like", "share", "follow", "watch"} {
		harness.expect(http.MethodPost, "/api/v1/lives/"+liveID+"/engagement", &viewer, "", map[string]any{"action": action}, http.StatusNotFound)
	}
	for _, path := range []string{
		"/api/v1/lives/" + liveID + "/points/me",
		"/api/v1/lives/" + liveID + "/leaderboard",
		"/api/v1/rankings?board=supporter&scope=global&period=all",
		"/api/v1/creators/me/analytics/gifts/streams/" + liveID,
	} {
		harness.expect(http.MethodGet, path, &viewer, "", nil, http.StatusNotFound)
	}
	if len(harness.money.Charges) != 0 || len(harness.money.Balances) != 0 {
		t.Fatal("retired actions must not move money")
	}
}
