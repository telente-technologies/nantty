package live_test

import (
	"context"
	"net/http"
	"testing"

	"nantty/modules/live/src/services"
	"nantty/modules/live/src/types"
)

func TestLiveMediaDataGrantsRespectViewerAndPublisherRoles(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	guest := harness.newUser("guest", "buyer")
	viewer := harness.newUser("viewer", "buyer")
	liveId := harness.goLive(host, nil)
	harness.putOnStage(liveId, host, guest)
	check := func(user liveUser, role string, publish, data bool) {
		t.Helper()
		claims := harness.mediaGrant(liveId, user)
		if claims.Metadata != `{"role":"`+role+`"}` || !claims.Video.GetCanSubscribe() || claims.Video.GetCanPublish() != publish || claims.Video.GetCanPublishData() != data {
			t.Fatalf("%s grant: metadata=%s video=%+v", role, claims.Metadata, claims.Video)
		}
	}
	check(host, "host", true, true)
	check(guest, "guest", true, true)
	check(viewer, "viewer", false, false)

	service := services.NewLiveService(harness.module.Container)
	incident := "test-incident"
	if err := service.ApplyLiveSafetyHold(context.Background(), types.LiveSafetyHoldCommand{LiveId: liveId, IncidentId: incident, Category: "violence", Reason: "unsafe", Source: "classifier"}); err != nil {
		t.Fatal(err)
	}
	check(host, "host", false, true)
	check(guest, "guest", false, true)
	check(viewer, "viewer", false, false)
	if err := service.ReleaseLiveSafetyHold(context.Background(), liveId, incident); err != nil {
		t.Fatal(err)
	}
	check(host, "host", true, true)
	check(guest, "guest", true, true)

	harness.expect(http.MethodPost, "/api/v1/lives/"+liveId+"/guests/"+guest.id.String()+"/remove", &host, "", map[string]any{"reason": "removed"}, http.StatusOK)
	check(guest, "viewer", false, false)
}
