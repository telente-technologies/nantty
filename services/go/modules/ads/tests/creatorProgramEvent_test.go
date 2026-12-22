package ads_test

import (
	"context"
	"encoding/json"
	"errors"
	"nantty/modules/ads/src/services"
	platformevents "nantty/platform/events"
	"testing"
)

func TestCreatorProgramEventsRejectMismatchedSubjects(t *testing.T) {
	members := services.CreatorProgramMembers{}
	account := "0e37a47d-ef8b-4c64-8dbe-3518757458a8"
	for _, tc := range []struct{ kind, body string }{
		{services.CreatorApplicationDecided, `{"accountId":"` + account + `","status":"approved"}`},
		{services.CreatorStandingChanged, `{"userId":"` + account + `","status":"approved"}`},
	} {
		err := members.HandleCreatorProgramMessage(context.Background(), platformevents.EventEnvelope{Type: tc.kind, Subject: "different", Data: json.RawMessage(tc.body)})
		if !errors.Is(err, platformevents.ErrPoisonMessage) {
			t.Errorf("%s: %v", tc.kind, err)
		}
	}
}
