package live_test

import (
	"net/http"
	"testing"
)

func TestLiveGiftExperienceIsRetired(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	viewer := harness.newUser("viewer", "buyer")
	liveId := harness.goLive(host, nil)

	for _, route := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/gifts"},
		{http.MethodPost, "/api/v1/live/gifts"},
		{http.MethodPost, "/api/v1/lives/" + liveId + "/gifts"},
		{http.MethodGet, "/api/v1/lives/" + liveId + "/gift-goals"},
		{http.MethodPost, "/api/v1/lives/" + liveId + "/gift-goals"},
		{http.MethodGet, "/api/v1/creators/me/analytics/gifts/streams/" + liveId},
		{http.MethodGet, "/api/v1/lives/" + liveId + "/leaderboard"},
		{http.MethodGet, "/api/v1/admin/gifts"},
	} {
		harness.expect(route.method, route.path, &viewer, "", nil, http.StatusNotFound)
	}
}
