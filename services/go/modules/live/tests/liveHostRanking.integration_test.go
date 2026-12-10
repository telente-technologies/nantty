package live_test

import (
	"net/http"
	"testing"
)

func TestGamingCategoryIsNoLongerAcceptedForLiveSessions(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	harness.expect("POST", "/api/v1/lives", &host, "", map[string]any{"title": "Test stream", "category": "gaming"}, http.StatusBadRequest)
	created := harness.goLive(host, map[string]any{"category": "justChatting"})
	live := harness.expect("GET", "/api/v1/lives/"+created, &host, "", nil, http.StatusOK)
	if live["category"] != "justChatting" {
		t.Fatalf("the live should use the conversation category, got %v", live["category"])
	}
}
