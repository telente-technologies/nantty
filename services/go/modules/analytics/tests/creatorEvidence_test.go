package analytics_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"nantty/modules/analytics/src/services"
	"nantty/modules/analytics/src/store"
	"nantty/modules/analytics/src/types"
)

func TestCreatorEvidenceRequiresExplicitDecision(t *testing.T) {
	service := services.Service{Store: store.NewMemoryStore()}
	approved := true
	valid := types.CreatorEvidence{EvidenceID: uuid.New(), SubjectID: uuid.New(), Revision: 1, Approved: &approved}
	for _, test := range []struct {
		kind     string
		evidence types.CreatorEvidence
	}{
		{"unknown", valid},
		{"viewer_verification", types.CreatorEvidence{EvidenceID: uuid.New(), SubjectID: uuid.New(), Revision: 1}},
		{"fraud_clearance", types.CreatorEvidence{EvidenceID: uuid.New(), SubjectID: uuid.New(), Revision: 0, Approved: &approved}},
		{"fraud_clearance", valid}, // no durable store
	} {
		if _, err := service.RecordCreatorEvidence(context.Background(), test.kind, test.evidence); err == nil {
			t.Fatalf("accepted invalid or unsupported evidence: %+v", test)
		}
	}
	if _, err := service.CreatorImpressionAggregate(context.Background(), uuid.New()); err == nil {
		t.Fatal("aggregate must fail closed without durable storage")
	}
}

func checkCreatorEvidencePostgres(t *testing.T, ctx context.Context, db *store.PostgresStore) {
	t.Helper()
	now := time.Now().UTC()
	creator, viewer, eventID := uuid.New(), uuid.New(), uuid.New()
	service := services.Service{Store: db, Now: func() time.Time { return now }}
	_, err := service.RecordCreatorImpression(ctx, types.CreatorImpressionObservation{
		SourceEventID: eventID, CreatorAccountID: creator, ViewerAccountID: viewer,
		PostID: uuid.New(), OccurredAt: now.Add(-time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	yes, no := true, false
	verify := types.CreatorEvidence{EvidenceID: uuid.New(), SubjectID: viewer, Revision: 1, Approved: &yes}
	clear := types.CreatorEvidence{EvidenceID: uuid.New(), SubjectID: eventID, Revision: 2, Approved: &yes}
	record := func(kind string, e types.CreatorEvidence) {
		t.Helper()
		if _, err := service.RecordCreatorEvidence(ctx, kind, e); err != nil {
			t.Fatal(err)
		}
	}
	count := func(want int) {
		t.Helper()
		// Include evidence committed after the fixed observation timestamp.
		rows, err := db.QualifiedCreatorImpressions(ctx, creator, now.Add(-30*24*time.Hour), time.Now().UTC().Add(time.Minute))
		if err != nil || len(rows) != want {
			t.Fatalf("qualified = %+v, %v; want %d", rows, err, want)
		}
		if want == 1 && (rows[0].VerificationEvidenceID != verify.EvidenceID || rows[0].FraudEvidenceID != clear.EvidenceID) {
			t.Fatalf("incorrect evidence provenance: %+v", rows)
		}
	}
	count(0)
	record("viewer_verification", verify)
	count(0)
	record("fraud_clearance", clear)
	count(1)
	inserted, err := service.RecordCreatorEvidence(ctx, "fraud_clearance", clear)
	if err != nil || inserted {
		t.Fatalf("replay = %v, %v", inserted, err)
	}
	conflicting := clear
	conflicting.Approved = &no
	if _, err := service.RecordCreatorEvidence(ctx, "fraud_clearance", conflicting); err == nil {
		t.Fatal("conflicting evidence replay accepted")
	}
	record("fraud_clearance", types.CreatorEvidence{EvidenceID: uuid.New(), SubjectID: eventID, Revision: 3, Approved: &no})
	count(0)
	record("fraud_clearance", types.CreatorEvidence{EvidenceID: uuid.New(), SubjectID: eventID, Revision: 1, Approved: &yes})
	count(0)
	record("fraud_clearance", types.CreatorEvidence{EvidenceID: uuid.New(), SubjectID: eventID, Revision: 4, Approved: &yes})
	// Revoking viewer verification also removes the impression.
	record("viewer_verification", types.CreatorEvidence{EvidenceID: uuid.New(), SubjectID: viewer, Revision: 2, Approved: &no})
	count(0)
}
