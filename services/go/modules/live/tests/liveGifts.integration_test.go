package live_test

import (
	"context"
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

	gift, err := harness.module.Container.Client.Gift.Get(context.Background(), "gift_rose")
	if err != nil || !gift.IsActive {
		t.Fatalf("expected an active seeded gift: %v", err)
	}
	body := map[string]any{"liveId": liveId, "giftId": gift.ID, "quantity": 1}
	harness.expect(http.MethodPost, "/api/v1/live/gifts", &viewer, "", body, http.StatusNotFound)
	harness.expect(http.MethodPost, "/api/v1/lives/"+liveId+"/gifts", &viewer, "", body, http.StatusNotFound)
}
