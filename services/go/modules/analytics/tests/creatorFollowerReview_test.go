package analytics_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"nantty/modules/analytics/src/services"
	"nantty/modules/analytics/src/store"
	"nantty/modules/analytics/src/types"
)

func TestFollowerReviewRequiresExplicitIndependentDecision(t *testing.T) {
	creator, follower := uuid.New(), uuid.New()
	yes := true
	valid := types.CreatorFollowerReview{EvidenceID: uuid.New(), ManifestID: uuid.New(), RelationshipID: uuid.New(), FollowerID: follower, Approved: &yes, Reason: "Reviewed relationship signals"}
	service := services.Service{Store: store.NewMemoryStore()}
	for _, change := range []func(*types.CreatorFollowerReview){
		func(r *types.CreatorFollowerReview) { r.Approved = nil },
		func(r *types.CreatorFollowerReview) { r.Reason = " " },
		func(r *types.CreatorFollowerReview) { r.ManifestID = uuid.Nil },
		func(r *types.CreatorFollowerReview) { r.FollowerID = creator },
	} {
		r := valid
		change(&r)
		if _, err := service.ReviewCreatorFollower(context.Background(), creator, uuid.NewString(), r); err == nil {
			t.Fatal("invalid review accepted")
		}
	}
	if _, err := service.ReviewCreatorFollower(context.Background(), creator, creator.String(), valid); err == nil {
		t.Fatal("self review accepted")
	}
	if _, err := service.ReviewCreatorFollower(context.Background(), creator, uuid.NewString(), valid); err == nil {
		t.Fatal("non-durable review accepted")
	}
}

// Called by the PostgreSQL integration suite.
func checkFollowerReviewProducer(t *testing.T, ctx context.Context, db *store.PostgresStore) {
	t.Helper()
	service := services.Service{Store: db}
	creator, follower, relationship := uuid.New(), uuid.New(), uuid.New()
	active, yes, no := true, true, false
	manifest := types.CreatorFollowerManifest{ManifestID: uuid.New(), CreatorID: creator, Revision: 1, ObservedAt: time.Now().UTC().Add(-time.Second), Active: &active, Relationships: []types.CreatorFollowerRelationship{{RelationshipID: relationship, FollowerID: follower}}}
	if _, err := service.RecordFollowerManifest(ctx, manifest); err != nil {
		t.Fatal(err)
	}
	reviewer := uuid.NewString()
	review := types.CreatorFollowerReview{EvidenceID: uuid.New(), ManifestID: manifest.ManifestID, RelationshipID: relationship, FollowerID: follower, Approved: &yes, Reason: "Independent review"}
	wrong := review
	wrong.FollowerID = uuid.New()
	if _, err := service.ReviewCreatorFollower(ctx, creator, reviewer, wrong); !errors.Is(err, store.ErrEvidenceConflict) {
		t.Fatalf("binding: %v", err)
	}
	first, err := service.ReviewCreatorFollower(ctx, creator, reviewer, review)
	if err != nil || first.Revision != 1 {
		t.Fatalf("first: %+v %v", first, err)
	}
	replay, err := service.ReviewCreatorFollower(ctx, creator, reviewer, review)
	if err != nil || replay.Revision != first.Revision {
		t.Fatalf("replay: %+v %v", replay, err)
	}
	conflict := review
	conflict.Approved = &no
	if _, err := service.ReviewCreatorFollower(ctx, creator, reviewer, conflict); !errors.Is(err, store.ErrEvidenceConflict) {
		t.Fatalf("conflicting replay: %v", err)
	}
	revoke := review
	revoke.EvidenceID, revoke.Approved = uuid.New(), &no
	decision, err := service.ReviewCreatorFollower(ctx, creator, reviewer, revoke)
	if err != nil || decision.Revision != 2 {
		t.Fatalf("revocation: %+v %v", decision, err)
	}
	manifest.ManifestID, manifest.Revision, manifest.Active = uuid.New(), 2, &no
	if _, err := service.RecordFollowerManifest(ctx, manifest); err != nil {
		t.Fatal(err)
	}
	revoke.EvidenceID = uuid.New()
	if _, err := service.ReviewCreatorFollower(ctx, creator, reviewer, revoke); !errors.Is(err, store.ErrEvidenceConflict) {
		t.Fatalf("withdrawal: %v", err)
	}
}
