package services

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"nantty/modules/analytics/src/types"
	"nantty/platform/httpserver"
)

type followerReviewer interface {
	ReviewFollower(context.Context, uuid.UUID, string, types.CreatorFollowerReview, time.Time) (types.CreatorFollowerFraudEvidence, error)
}

func (s Service) ReviewCreatorFollower(ctx context.Context, creator uuid.UUID, reviewer string, r types.CreatorFollowerReview) (types.CreatorFollowerFraudEvidence, error) {
	r.Reason = strings.TrimSpace(r.Reason)
	if creator == uuid.Nil || r.EvidenceID == uuid.Nil || r.ManifestID == uuid.Nil ||
		r.RelationshipID == uuid.Nil || r.FollowerID == uuid.Nil || creator == r.FollowerID ||
		strings.TrimSpace(reviewer) == "" || reviewer == creator.String() || reviewer == r.FollowerID.String() || r.Approved == nil || r.Reason == "" || utf8.RuneCountInString(r.Reason) > 2000 {
		return types.CreatorFollowerFraudEvidence{}, invalidFollowerEvidence()
	}
	db, ok := s.Store.(followerReviewer)
	if !ok {
		return types.CreatorFollowerFraudEvidence{}, httpserver.NewApiError(http.StatusServiceUnavailable, "FOLLOWER_REVIEW_UNAVAILABLE", "Durable review storage unavailable.")
	}
	return db.ReviewFollower(ctx, creator, reviewer, r, s.now())
}
