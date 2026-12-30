package live_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/livekit/protocol/auth"

	"nantty/modules/live/src/generated/ent/livesession"
	"nantty/modules/live/src/services"
)

func TestStageMonitorTokenIsUniqueAndSubscribeOnly(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	liveId := harness.goLive(host, nil)
	path := "/api/v1/lives/" + liveId + "/stage/monitor-token"
	publishing := harness.mediaGrant(liveId, host)
	identities := map[string]bool{host.id.String(): true}
	for range 2 {
		issued := harness.expect(http.MethodPost, path, &host, "", nil, http.StatusOK)
		if issued["url"] != harness.module.Container.Settings.LiveKitPublicUrl || issued["canPublish"] != false || issued["role"] != "viewer" {
			t.Fatalf("unexpected monitor response: %v", issued)
		}
		verifier, err := auth.ParseAPIToken(issued["token"].(string))
		if err != nil {
			t.Fatal(err)
		}
		_, claims, err := verifier.Verify(testSecret)
		if err != nil || claims.Video == nil {
			t.Fatalf("invalid monitor token: %v", err)
		}
		identity := verifier.Identity()
		if !strings.HasPrefix(identity, "host-monitor-") || identities[identity] {
			t.Fatalf("monitor identity must be unique and separate from publishing: %q", identity)
		}
		if _, err := uuid.Parse(strings.TrimPrefix(identity, "host-monitor-")); err != nil {
			t.Fatalf("monitor identity must contain a random UUID: %v", err)
		}
		identities[identity] = true
		grant := claims.Video
		if !grant.RoomJoin || grant.Room != publishing.Video.Room || !grant.GetCanSubscribe() || grant.GetCanPublish() || grant.GetCanPublishData() || len(grant.CanPublishSources) != 0 {
			t.Fatalf("monitor must only subscribe in the host's room: %+v", grant)
		}
		if grant.GetCanUpdateOwnMetadata() || grant.RoomAdmin || grant.RoomCreate || grant.RoomList || grant.RoomRecord || claims.Metadata != `{"role":"viewer"}` {
			t.Fatalf("monitor must not gain elevated permissions: %+v", claims)
		}
	}
	if !harness.mediaGrant(liveId, host).Video.GetCanPublish() {
		t.Fatal("monitor issuance must not change the host's publishing token")
	}
}

func TestStageMonitorTokenRequiresEligibleActiveHost(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	viewer := harness.newUser("viewer", "buyer")
	guest := harness.newUser("guest", "creator")
	liveId := harness.goLive(host, nil)
	path := "/api/v1/lives/" + liveId + "/stage/monitor-token"
	harness.putOnStage(liveId, host, guest)
	harness.expect(http.MethodPost, path, nil, "", nil, http.StatusUnauthorized)
	for _, nonHost := range []liveUser{viewer, guest} {
		harness.expect(http.MethodPost, path, &nonHost, "", nil, http.StatusForbidden)
	}
	harness.expect(http.MethodPost, "/api/v1/lives/"+uuid.NewString()+"/stage/monitor-token", &host, "", nil, http.StatusNotFound)
	harness.directory.Register(integrationsParticipant(host.id, "host", false))
	denied := harness.expect(http.MethodPost, path, &host, "", nil, http.StatusForbidden)
	if denied["code"] != "CREATOR_PROGRAM_REQUIRED" {
		t.Fatalf("revoked creator must not get monitor credentials: %v", denied)
	}
	harness.directory.Register(integrationsParticipant(host.id, "host", true))
	service := services.NewLiveService(harness.module.Container)
	if err := service.ApplyHostAccountHealth(context.Background(), host.id.String(), false, time.Now()); err != nil {
		t.Fatal(err)
	}
	denied = harness.expect(http.MethodPost, path, &host, "", nil, http.StatusForbidden)
	if denied["code"] != "LIVE_RESTRICTED" {
		t.Fatalf("restricted host must not get monitor credentials: %v", denied)
	}
}

func TestStageMonitorTokenRejectsInactiveLives(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	created := harness.expect(http.MethodPost, "/api/v1/lives", &host, "", map[string]any{"title": "Scheduled", "category": "justChatting", "startNow": false}, http.StatusCreated)
	liveId := created["id"].(string)
	path := "/api/v1/lives/" + liveId + "/stage/monitor-token"
	harness.expect(http.MethodPost, path, &host, "", nil, http.StatusConflict)
	if err := harness.module.Container.Client.LiveSession.UpdateOneID(uuid.MustParse(liveId)).SetState(livesession.StateConnecting).Exec(context.Background()); err != nil {
		t.Fatal(err)
	}
	harness.expect(http.MethodPost, path, &host, "", nil, http.StatusConflict)
	harness.expect(http.MethodPost, "/api/v1/lives/"+liveId+"/start", &host, "", nil, http.StatusOK)
	harness.expect(http.MethodPost, path, &host, "", nil, http.StatusOK)
	harness.expect(http.MethodPost, "/api/v1/lives/"+liveId+"/end", &host, "", nil, http.StatusNoContent)
	harness.expect(http.MethodPost, path, &host, "", nil, http.StatusConflict)
}
