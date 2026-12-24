package live_test

import (
	"net/http"
	"testing"
)

func TestHostRestrictionsRemainIndependentOfGuestSelfMute(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	guest := harness.newUser("guest", "buyer")
	liveId := harness.goLive(host, nil)
	harness.putOnStage(liveId, host, guest)
	base := "/api/v1/lives/" + liveId + "/guests/"
	harness.expect("POST", base+"me/mute", &guest, "", map[string]any{"audio": true, "video": true}, http.StatusOK)
	assertFlags := func(hostMuted, selfMuted bool) {
		t.Helper()
		streamer := findStreamer(harness.stage(liveId, host), guest.id.String())
		for _, device := range []string{"audio", "video"} {
			if streamer[device+"MutedByHost"] != hostMuted || streamer[device+"MutedBySelf"] != selfMuted || streamer[device+"Muted"] != (hostMuted || selfMuted) {
				t.Fatalf("mute ownership lost for %s: %v", device, streamer)
			}
		}
	}
	assertFlags(false, true)
	harness.expect("POST", base+guest.id.String()+"/mute", &host, "", map[string]any{"audio": true, "video": true}, http.StatusOK)
	assertFlags(true, true)
	harness.expect("POST", base+"me/mute", &guest, "", map[string]any{"audio": false, "video": false}, http.StatusForbidden)
	assertFlags(true, true)
	harness.expect("POST", base+guest.id.String()+"/mute", &host, "", map[string]any{"audio": false, "video": false}, http.StatusOK)
	assertFlags(false, true)
	harness.expect("POST", base+"me/mute", &guest, "", map[string]any{"audio": false, "video": false}, http.StatusOK)
	assertFlags(false, false)
}
