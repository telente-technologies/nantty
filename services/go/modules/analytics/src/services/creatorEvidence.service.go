package services

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	"nantty/modules/analytics/src/types"
	"nantty/platform/httpserver"
)

type creatorEvidenceStore interface {
	InsertCreatorEvidence(context.Context, string, types.CreatorEvidence) (bool, error)
	QualifiedCreatorImpressions(context.Context, uuid.UUID, time.Time, time.Time) ([]types.QualifiedImpression, error)
}

func (s Service) RecordCreatorEvidence(ctx context.Context, kind string, e types.CreatorEvidence) (bool, error) {
	if (kind != "viewer_verification" && kind != "fraud_clearance") ||
		e.EvidenceID == uuid.Nil || e.SubjectID == uuid.Nil || e.Revision <= 0 || e.Approved == nil {
		return false, httpserver.NewApiError(http.StatusBadRequest, "INVALID_CREATOR_EVIDENCE", "Explicit evidence and a positive source revision are required.")
	}
	db, ok := s.Store.(creatorEvidenceStore)
	if !ok {
		return false, httpserver.NewApiError(http.StatusServiceUnavailable, "EVIDENCE_STORAGE_UNAVAILABLE", "Durable evidence storage is unavailable.")
	}
	return db.InsertCreatorEvidence(ctx, kind, e)
}

func (s Service) CreatorImpressionAggregate(ctx context.Context, creator uuid.UUID) (types.CreatorImpressionAggregate, error) {
	if creator == uuid.Nil {
		return types.CreatorImpressionAggregate{}, httpserver.NewApiError(http.StatusBadRequest, "INVALID_CREATOR", "A creator account ID is required.")
	}
	db, ok := s.Store.(creatorEvidenceStore)
	if !ok {
		return types.CreatorImpressionAggregate{}, httpserver.NewApiError(http.StatusServiceUnavailable, "EVIDENCE_STORAGE_UNAVAILABLE", "Durable evidence storage is unavailable.")
	}
	end := s.now().Truncate(time.Microsecond)
	start := end.Add(-30 * 24 * time.Hour)
	evidence, err := db.QualifiedCreatorImpressions(ctx, creator, start, end)
	if err != nil {
		return types.CreatorImpressionAggregate{}, err
	}
	return types.CreatorImpressionAggregate{CreatorAccountID: creator, WindowStart: start.Format(time.RFC3339Nano),
		AsOf: end.Format(time.RFC3339Nano), Count: len(evidence), Evidence: evidence}, nil
}
