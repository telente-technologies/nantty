package live_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"nantty/modules/live/src/jobs"
	"nantty/modules/live/src/services"
	platformevents "nantty/platform/events"
)

func accountHealthEnvelope(accountId string, canGoLive bool, occurredAt time.Time) []byte {
	data, _ := json.Marshal(map[string]any{"accountId": accountId, "status": "RESTRICTED", "restrictions": []string{"MONETISATION", "GOING_LIVE"}, "canMonetise": canGoLive, "canGoLive": canGoLive, "activeStrikeCount": 3, "copyrightStrikesInWindow": 3, "reason": "copyright_strike_issued"})
	envelope, _ := json.Marshal(map[string]any{"id": uuid.NewString(), "type": "accountHealth.changed", "source": "trust", "subject": accountId, "schemaVersion": 1, "occurredAt": occurredAt.UTC().Format(time.RFC3339), "data": json.RawMessage(data)})
	return envelope
}

func TestRestrictedHostsCannotGoLiveUntilTheirAccountRecovers(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "buyer", "creator")
	handle := jobs.HandleLiveDomainEvent(harness.module.Container)
	restrictedAt := time.Now()
	if err := handle(context.Background(), accountHealthEnvelope(host.id.String(), false, restrictedAt)); err != nil {
		t.Fatal(err)
	}
	blocked := harness.expect("POST", "/api/v1/lives", &host, "", map[string]any{"title": "Let's talk", "category": "justChatting"}, http.StatusForbidden)
	if blocked["code"] != "LIVE_RESTRICTED" {
		t.Fatalf("unexpected %v", blocked)
	}
	if err := handle(context.Background(), accountHealthEnvelope(host.id.String(), true, restrictedAt.Add(-time.Hour))); err != nil {
		t.Fatal(err)
	}
	harness.expect("POST", "/api/v1/lives", &host, "", map[string]any{"title": "Let's talk", "category": "justChatting"}, http.StatusForbidden)
	if err := handle(context.Background(), accountHealthEnvelope(host.id.String(), true, restrictedAt.Add(time.Hour))); err != nil {
		t.Fatal(err)
	}
	harness.expect("POST", "/api/v1/lives", &host, "", map[string]any{"title": "Let's talk", "category": "justChatting"}, http.StatusCreated)
}

func TestCreatorProgramRevocationBlocksScheduledLiveStart(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	created := harness.expect("POST", "/api/v1/lives", &host, "", map[string]any{"title": "Let's talk", "category": "justChatting", "startNow": false}, http.StatusCreated)
	liveId := created["id"].(string)
	harness.directory.Register(integrationsParticipant(host.id, "host", false))
	denied := harness.expect("POST", "/api/v1/lives/"+liveId+"/start", &host, "", nil, http.StatusForbidden)
	if denied["code"] != "CREATOR_PROGRAM_REQUIRED" {
		t.Fatalf("revoked creator must not start a scheduled live: %v", denied)
	}
	for _, target := range []struct{ method, path string }{
		{http.MethodPost, "/api/v1/lives/" + liveId + "/media-token"},
		{http.MethodPost, "/api/v1/lives/" + liveId + "/stream-key?protocol=rtmp"},
		{http.MethodGet, "/api/v1/lives/" + liveId + "/stream-key?protocol=rtmp"},
	} {
		response := harness.expect(target.method, target.path, &host, "", nil, http.StatusForbidden)
		if response["code"] != "CREATOR_PROGRAM_REQUIRED" {
			t.Fatalf("revoked creator credentials must be denied for %s %s: %v", target.method, target.path, response)
		}
	}
	harness.directory.Register(integrationsParticipant(host.id, "host", true))
	harness.expect("POST", "/api/v1/lives/"+liveId+"/start", &host, "", nil, http.StatusOK)
}

func TestAccountHealthRejectsMismatchedSubject(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	account := uuid.NewString()
	var envelope map[string]any
	if err := json.Unmarshal(accountHealthEnvelope(account, true, time.Now()), &envelope); err != nil {
		t.Fatal(err)
	}
	envelope["subject"] = uuid.NewString()
	raw, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	service := services.NewLiveService(harness.module.Container)
	if err := service.HandleAccountHealthChangedMessage(context.Background(), raw); !errors.Is(err, platformevents.ErrPoisonMessage) {
		t.Fatalf("mismatched account health event: %v", err)
	}
}
