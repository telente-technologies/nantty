package live_test

import (
	"net/http"
	"testing"

	"nantty/modules/live/src/configs"
)

func TestJoiningGuestCanConnectBeforeBecomingVisibleToViewers(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t, func(settings *configs.LiveSettings) {
		settings.GuestRequiresMediaConfirmation = true
	})
	host := harness.newUser("host", "creator")
	guest := harness.newUser("guest", "buyer")
	viewer := harness.newUser("viewer", "buyer")
	liveId := harness.goLive(host, nil)
	base := "/api/v1/lives/" + liveId
	harness.expect("POST", base+"/guests/invitations", &host, "", map[string]any{"userId": guest.id.String()}, http.StatusOK)
	invite := harness.stage(liveId, guest)["invitationForMe"].(map[string]any)
	accepted := harness.expect("POST", base+"/guests/invitations/"+invite["id"].(string)+"/accept", &guest, "", nil, http.StatusOK)
	streamer := findStreamer(accepted, guest.id.String())
	if accepted["myRole"] != "guest" || streamer == nil || streamer["state"] != "joining" || streamer["slotId"] != invite["id"] {
		t.Fatalf("accepted guest needs its own joining slot to connect: %v", accepted)
	}
	for _, audience := range []liveUser{host, viewer} {
		if findStreamer(harness.stage(liveId, audience), guest.id.String()) != nil {
			t.Fatal("unconfirmed joining guest must not be publicly visible")
		}
	}
	if !harness.mediaGrant(liveId, guest).Video.GetCanPublish() || harness.mediaGrant(liveId, viewer).Video.GetCanPublish() {
		t.Fatal("only the accepted guest may publish while joining")
	}
	harness.expect("POST", base+"/guests/me/mute", &guest, "", map[string]any{"audio": true, "video": true}, http.StatusOK)
	harness.expect("POST", base+"/guests/me/connection", &guest, "", map[string]any{"connected": true}, http.StatusOK)
	confirmed := findStreamer(harness.stage(liveId, viewer), guest.id.String())
	if confirmed == nil || confirmed["state"] != "onStage" {
		t.Fatalf("media confirmation should publish the guest seat: %v", confirmed)
	}
}
