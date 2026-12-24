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

func TestFollowerEvidenceRejectsIncompleteAndInvalidInputs(t *testing.T) {
	now := time.Now().UTC()
	service := services.Service{Store: store.NewMemoryStore(), Now: func() time.Time { return now }}
	active := true
	creator, follower, relationship := uuid.New(), uuid.New(), uuid.New()
	valid := types.CreatorFollowerManifest{ManifestID: uuid.New(), CreatorID: creator, Revision: 1, ObservedAt: now, Active: &active,
		Relationships: []types.CreatorFollowerRelationship{{RelationshipID: relationship, FollowerID: follower}}}
	for _, mutate := range []func(*types.CreatorFollowerManifest){
		func(m *types.CreatorFollowerManifest) { m.Active = nil },
		func(m *types.CreatorFollowerManifest) { m.Relationships = nil },
		func(m *types.CreatorFollowerManifest) { m.ObservedAt = now.Add(time.Second) },
		func(m *types.CreatorFollowerManifest) {
			m.Relationships = []types.CreatorFollowerRelationship{{RelationshipID: relationship, FollowerID: creator}}
		},
		func(m *types.CreatorFollowerManifest) { m.Relationships = append(m.Relationships, m.Relationships[0]) },
	} {
		m := valid
		mutate(&m)
		if _, err := service.RecordFollowerManifest(context.Background(), m); err == nil {
			t.Fatalf("accepted invalid manifest %+v", m)
		}
	}
	if _, err := service.RecordFollowerManifest(context.Background(), valid); err == nil {
		t.Fatal("non-durable source accepted")
	}
	if _, err := service.RecordFollowerFraud(context.Background(), types.CreatorFollowerFraudEvidence{
		EvidenceID: uuid.New(), RelationshipID: relationship, CreatorID: creator, FollowerID: follower, Revision: 1,
	}); err == nil {
		t.Fatal("missing fraud decision accepted")
	}
	if _, err := service.FollowerAggregate(context.Background(), creator); err == nil {
		t.Fatal("missing storage accepted")
	}
}

func checkCreatorFollowersPostgres(t *testing.T, ctx context.Context, db *store.PostgresStore) {
	t.Helper()
	now := time.Now().UTC()
	service := services.Service{Store: db, Now: func() time.Time { return now }}
	creator, follower, relationship := uuid.New(), uuid.New(), uuid.New()
	yes, no := true, false
	manifest := types.CreatorFollowerManifest{ManifestID: uuid.New(), CreatorID: creator, Revision: 1, ObservedAt: now,
		Active: &yes, Relationships: []types.CreatorFollowerRelationship{{RelationshipID: relationship, FollowerID: follower}}}
	recordManifest := func(m types.CreatorFollowerManifest) {
		t.Helper()
		if _, err := service.RecordFollowerManifest(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	fraud := types.CreatorFollowerFraudEvidence{EvidenceID: uuid.New(), RelationshipID: relationship, CreatorID: creator, FollowerID: follower, Revision: 2, Approved: &yes}
	recordFraud := func(e types.CreatorFollowerFraudEvidence) {
		t.Helper()
		if _, err := service.RecordFollowerFraud(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	// Use a cutoff after database receipt timestamps.
	aggregate := func() types.CreatorFollowerAggregate {
		t.Helper()
		a, err := db.AggregateFollowers(ctx, creator, time.Now().UTC().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	if aggregate().RealFollowers != nil {
		t.Fatal("missing manifest must be unknown")
	}
	recordManifest(manifest)
	if aggregate().RealFollowers != nil {
		t.Fatal("missing decisions must be unknown")
	}
	recordFraud(fraud)
	if aggregate().RealFollowers != nil {
		t.Fatal("missing verification must be unknown")
	}
	verification := types.CreatorEvidence{EvidenceID: uuid.New(), SubjectID: follower, Revision: 1, Approved: &yes}
	if _, err := service.RecordCreatorEvidence(ctx, "viewer_verification", verification); err != nil {
		t.Fatal(err)
	}
	a := aggregate()
	if a.RealFollowers == nil || *a.RealFollowers != 1 || a.VerifiedFollowers == nil || *a.VerifiedFollowers != 1 {
		t.Fatalf("aggregate %+v", a)
	}
	if len(a.Evidence) != 1 || *a.Evidence[0].FraudEvidenceID != fraud.EvidenceID {
		t.Fatalf("audit %+v", a)
	}
	inserted, err := service.RecordFollowerFraud(ctx, fraud)
	if err != nil || inserted {
		t.Fatalf("replay %v %v", inserted, err)
	}
	conflict := fraud
	conflict.FollowerID = uuid.New()
	if _, err := service.RecordFollowerFraud(ctx, conflict); !errors.Is(err, store.ErrEvidenceConflict) {
		t.Fatalf("binding conflict %v", err)
	}
	revoked := fraud
	revoked.EvidenceID, revoked.Revision, revoked.Approved = uuid.New(), 3, &no
	recordFraud(revoked)
	a = aggregate()
	if a.RealFollowers == nil || *a.RealFollowers != 0 {
		t.Fatalf("revocation %+v", a)
	}
	late := fraud
	late.EvidenceID, late.Revision = uuid.New(), 1
	recordFraud(late)
	if a = aggregate(); a.RealFollowers == nil || *a.RealFollowers != 0 {
		t.Fatalf("late replay %+v", a)
	}
	withdrawn := manifest
	withdrawn.ManifestID, withdrawn.Revision, withdrawn.Active = uuid.New(), 2, &no
	recordManifest(withdrawn)
	if aggregate().RealFollowers != nil {
		t.Fatal("withdrawn inventory must be unknown")
	}
}
