package services

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/google/uuid"
	"nantty/modules/analytics/src/types"
	"nantty/platform/httpserver"
)

type followerEvidenceStore interface {
	InsertFollowerManifest(context.Context, types.CreatorFollowerManifest) (bool, error)
	InsertFollowerFraud(context.Context, types.CreatorFollowerFraudEvidence) (bool, error)
	AggregateFollowers(context.Context, uuid.UUID, time.Time) (types.CreatorFollowerAggregate, error)
}

func invalidFollowerEvidence() error {
	return httpserver.NewApiError(http.StatusBadRequest, "INVALID_FOLLOWER_EVIDENCE", "Invalid or incomplete follower evidence.")
}
func (s Service) RecordFollowerManifest(ctx context.Context, m types.CreatorFollowerManifest) (bool, error) {
	now := s.now()
	if m.ManifestID == uuid.Nil || m.CreatorID == uuid.Nil || m.Revision <= 0 || m.Active == nil ||
		m.ObservedAt.IsZero() || m.ObservedAt.After(now) || m.Relationships == nil || len(m.Relationships) > 100000 {
		return false, invalidFollowerEvidence()
	}
	seenIDs, seenFollowers := map[uuid.UUID]bool{}, map[uuid.UUID]bool{}
	for _, r := range m.Relationships {
		if r.RelationshipID == uuid.Nil || r.FollowerID == uuid.Nil || r.FollowerID == m.CreatorID ||
			seenIDs[r.RelationshipID] || seenFollowers[r.FollowerID] {
			return false, invalidFollowerEvidence()
		}
		seenIDs[r.RelationshipID], seenFollowers[r.FollowerID] = true, true
	}
	m.Relationships = append([]types.CreatorFollowerRelationship{}, m.Relationships...)
	sort.Slice(m.Relationships, func(i, j int) bool {
		return m.Relationships[i].RelationshipID.String() < m.Relationships[j].RelationshipID.String()
	})
	m.ObservedAt = m.ObservedAt.UTC().Truncate(time.Microsecond)
	db, ok := s.Store.(followerEvidenceStore)
	if !ok {
		return false, httpserver.NewApiError(http.StatusServiceUnavailable, "FOLLOWER_EVIDENCE_UNAVAILABLE", "Durable follower evidence unavailable.")
	}
	return db.InsertFollowerManifest(ctx, m)
}
func (s Service) RecordFollowerFraud(ctx context.Context, e types.CreatorFollowerFraudEvidence) (bool, error) {
	if e.EvidenceID == uuid.Nil || e.RelationshipID == uuid.Nil || e.CreatorID == uuid.Nil || e.FollowerID == uuid.Nil ||
		e.CreatorID == e.FollowerID || e.Revision <= 0 || e.Approved == nil {
		return false, invalidFollowerEvidence()
	}
	db, ok := s.Store.(followerEvidenceStore)
	if !ok {
		return false, httpserver.NewApiError(http.StatusServiceUnavailable, "FOLLOWER_EVIDENCE_UNAVAILABLE", "Durable follower evidence unavailable.")
	}
	return db.InsertFollowerFraud(ctx, e)
}
func (s Service) FollowerAggregate(ctx context.Context, creator uuid.UUID) (types.CreatorFollowerAggregate, error) {
	if creator == uuid.Nil {
		return types.CreatorFollowerAggregate{}, invalidFollowerEvidence()
	}
	db, ok := s.Store.(followerEvidenceStore)
	if !ok {
		return types.CreatorFollowerAggregate{}, httpserver.NewApiError(http.StatusServiceUnavailable, "FOLLOWER_EVIDENCE_UNAVAILABLE", "Durable follower evidence unavailable.")
	}
	return db.AggregateFollowers(ctx, creator, s.now().Truncate(time.Microsecond))
}
