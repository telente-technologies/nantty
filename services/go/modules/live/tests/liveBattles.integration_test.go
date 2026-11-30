package live_test

import (
	"net/http"
	"testing"
)

func TestLiveBattleExperienceIsRetired(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	viewer := harness.newUser("viewer", "buyer")
	liveId := harness.goLive(host, nil)
	battleId := "11111111-1111-4111-8111-111111111111"

	for _, route := range []struct {
		method string
		path   string
		user   *liveUser
	}{
		{http.MethodPost, "/api/v1/lives/" + liveId + "/battles", &host},
		{http.MethodGet, "/api/v1/battles/" + battleId, &viewer},
		{http.MethodPost, "/api/v1/battles/" + battleId + "/accept", &viewer},
		{http.MethodPost, "/api/v1/battles/" + battleId + "/coins", &viewer},
	} {
		harness.expect(route.method, route.path, route.user, "", nil, http.StatusNotFound)
	}
}
