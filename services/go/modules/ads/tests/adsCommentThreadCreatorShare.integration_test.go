package ads_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"nantty/modules/ads/src/generated/ent/adimpression"
	"nantty/modules/ads/src/jobs"
	"nantty/modules/ads/src/services"
	platformevents "nantty/platform/events"
)

func creatorProgramEvent(eventType, data string, occurredAt time.Time) []byte {
	var payload struct {
		UserID    string `json:"userId"`
		AccountID string `json:"accountId"`
	}
	_ = json.Unmarshal([]byte(data), &payload)
	subject := payload.UserID
	if subject == "" {
		subject = payload.AccountID
	}
	return []byte(`{"id":"` + uuid.NewString() + `","type":"` + eventType + `","subject":"` + subject + `","occurredAt":"` + occurredAt.UTC().Format(time.RFC3339) + `","data":` + data + `}`)
}

func TestConcurrentCreatorStandingEventsPreserveNewestRestriction(t *testing.T) {
	h := startAdsAgainstFreshSchema(t)
	ctx := context.Background()
	members := services.CreatorProgramMembers{Client: h.module.Container.Client, Now: h.clock.Now}
	now := h.clock.Now()
	results := make(chan error, 3)
	go func() { results <- members.Apply(ctx, "creator", true, now.Add(-time.Second)) }()
	go func() { results <- members.Apply(ctx, "creator", true, now) }()
	go func() { results <- members.Apply(ctx, "creator", false, now) }()
	for range 3 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	approved, err := members.IsApprovedCreator(ctx, "creator")
	if err != nil || approved {
		t.Fatalf("a concurrent or equally timed approval must not override suspension: approved=%v err=%v", approved, err)
	}
}

func TestCommentThreadAdsShareRevenueOnlyWithApprovedCreators(t *testing.T) {
	h := startAdsAgainstFreshSchema(t)
	ctx := context.Background()
	advertiser, viewer, staff := h.newUser("thread-advertiser"), h.newUser("thread-reader"), h.newUser("thread-reviewer", "perm:ads:review")
	account := h.expect("POST", "/api/v1/ads/accounts", &advertiser, "thread-account", map[string]any{"name": "Thread Shop", "kind": "personal", "storeId": nil, "countryCode": "NG", "timezone": "Africa/Lagos"}, http.StatusCreated)
	bundle := h.expect("POST", "/api/v1/ads/accounts/"+account["id"].(string)+"/campaigns", &advertiser, "thread-bundle", bundleFor(h.clock.Now().Add(-time.Hour).Format(time.RFC3339)), http.StatusCreated)
	adId := bundle["ads"].([]any)[0].(map[string]any)["id"].(string)
	h.expect("POST", "/api/v1/admin/ads/"+adId+"/approve", &staff, "", map[string]any{}, http.StatusOK)
	if err := h.module.Container.Client.AdAccount.UpdateOneID(mustParseUuid(t, account["id"].(string))).SetBalanceMinor(50_000_000).Exec(ctx); err != nil {
		t.Fatal(err)
	}
	if err := h.module.Container.Candidates.ReloadFromDatabase(ctx); err != nil {
		t.Fatal(err)
	}
	signal := func(postId, creatorId string, eligible bool) {
		if err := h.module.Container.Client.AdContentSignal.Create().SetContentID(postId).SetCreatorUserID(creatorId).SetContentKind("post").
			SetMonetizationEligible(eligible).SetOptedInPlacements([]string{}).SetTopics([]string{}).Exec(ctx); err != nil {
			t.Fatal(err)
		}
	}
	creatorOfServedImpression := func(postId string, slotIndex int, beforeRecord ...func()) (string, string) {
		decision := h.expect("POST", "/api/v1/ads/decide", &viewer, "", map[string]any{"slot": map[string]any{"kind": "feedCommentThread", "contentId": postId, "slotIndex": slotIndex}, "sessionId": "thread-" + postId}, http.StatusOK)
		served, _ := decision["ad"].(map[string]any)
		if served == nil {
			return "", decision["declinedReason"].(string)
		}
		if served["label"] != "Promoted" {
			t.Fatalf("comment ads are labelled Promoted: %v", served)
		}
		for _, change := range beforeRecord {
			change()
		}
		recorded := h.expect("POST", "/api/v1/ads/events", &viewer, "", map[string]any{"events": []any{map[string]any{"token": served["impressionToken"], "type": "impression"}}}, http.StatusOK)
		if rejected, ok := recorded["rejected"].([]any); ok && len(rejected) > 0 {
			return "", rejected[0].(map[string]any)["reason"].(string)
		}
		row, err := h.module.Container.Client.AdImpression.Query().Where(adimpression.ContentID(postId)).Only(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return row.CreatorUserID, ""
	}

	signal("post-free", "plain-user", false)
	if creator, declined := creatorOfServedImpression("post-free", 3); declined != "" || creator != "" {
		t.Fatalf("a non-creator's comment section still shows the ad but pays nobody: %q %q", creator, declined)
	}

	signal("post-approved", "11111111-1111-4111-8111-111111111111", true)
	h.deliver(creatorProgramEvent("creator.standingChanged", `{"userId":"11111111-1111-4111-8111-111111111111","status":"approved"}`, h.clock.Now()))
	if creator, declined := creatorOfServedImpression("post-approved", 3); declined != "" || creator != "11111111-1111-4111-8111-111111111111" {
		t.Fatalf("the approved creator earns from their comment section: %q %q", creator, declined)
	}

	signal("post-held", "held-creator", true)
	members := services.CreatorProgramMembers{Client: h.module.Container.Client, Now: h.clock.Now}
	if err := members.Apply(ctx, "held-creator", true, h.clock.Now()); err != nil {
		t.Fatal(err)
	}
	holds := services.CreatorMonetisationHolds{Client: h.module.Container.Client, Now: h.clock.Now}
	if err := holds.Apply(ctx, "held-creator", false, h.clock.Now()); err != nil {
		t.Fatal(err)
	}
	if creator, declined := creatorOfServedImpression("post-held", 3); creator != "" || declined != "creator_monetisation_paused" {
		t.Fatalf("a monetisation hold must prevent serving: %q %q", creator, declined)
	}

	signal("post-suspended", "22222222-2222-4222-8222-222222222222", true)
	h.deliver(creatorProgramEvent("creator.standingChanged", `{"userId":"22222222-2222-4222-8222-222222222222","status":"suspended"}`, h.clock.Now()))
	h.deliver(creatorProgramEvent("creator.standingChanged", `{"userId":"22222222-2222-4222-8222-222222222222","status":"approved"}`, h.clock.Now().Add(-time.Hour)))
	if creator, declined := creatorOfServedImpression("post-suspended", 3); declined != "creator_membership_unconfirmed" || creator != "" {
		t.Fatalf("a suspended creator earns nothing and a stale approval cannot undo it: %q %q", creator, declined)
	}

	signal("post-legacy", "legacy-creator", true)
	if creator, declined := creatorOfServedImpression("post-legacy", 3); creator != "" || declined != "creator_membership_unconfirmed" {
		t.Fatalf("a content signal cannot replace verified Creator Program membership: %q %q", creator, declined)
	}

	signal("post-ineligible", "11111111-1111-4111-8111-111111111111", false)
	if creator, _ := creatorOfServedImpression("post-ineligible", 3); creator != "" {
		t.Fatalf("an approved creator cannot earn from ineligible content: %q", creator)
	}

	signal("post-revoked", "11111111-1111-4111-8111-111111111111", true)
	creator, rejected := creatorOfServedImpression("post-revoked", 3, func() {
		h.deliver(creatorProgramEvent("creator.standingChanged", `{"userId":"11111111-1111-4111-8111-111111111111","status":"suspended"}`, h.clock.Now().Add(time.Second)))
	})
	if creator != "" || rejected != "creator_standing_changed" {
		t.Fatalf("a creator suspended after serving must not receive new ad revenue: %q %q", creator, rejected)
	}

	signal("post-gone", "11111111-1111-4111-8111-111111111111", true)
	h.deliver(postDeletedEvent("post-gone"))
	if _, declined := creatorOfServedImpression("post-gone", 3); declined != "content_removed" {
		t.Fatalf("a deleted post's comments show no ads: %q", declined)
	}

	malformed := creatorProgramEvent("creator.standingChanged", `{"userId":"x","status":"banana"}`, h.clock.Now())
	if err := jobs.HandleDomainEventMessage(h.module.Container)(ctx, malformed); !errors.Is(err, platformevents.ErrPoisonMessage) {
		t.Fatalf("an unknown standing is a poison message: %v", err)
	}
}
