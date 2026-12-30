package services

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	"nantty/modules/analytics/src/types"
	"nantty/platform/httpserver"
)

type creatorImpressionWriter interface {
	InsertCreatorImpression(context.Context, types.CreatorImpressionObservation) (bool, error)
}

func (service Service) RecordCreatorImpression(ctx context.Context, event types.CreatorImpressionObservation) (bool, error) {
	now := service.now()
	if event.SourceEventID == uuid.Nil || event.CreatorAccountID == uuid.Nil ||
		event.ViewerAccountID == uuid.Nil || event.PostID == uuid.Nil ||
		event.CreatorAccountID == event.ViewerAccountID || event.OccurredAt.IsZero() ||
		event.OccurredAt.After(now) {
		return false, httpserver.NewApiError(http.StatusBadRequest, "INVALID_CREATOR_IMPRESSION", "Invalid creator impression observation.")
	}
	// PostgreSQL timestamps have microsecond precision. Normalize before replay comparisons.
	event.OccurredAt = event.OccurredAt.UTC().Truncate(time.Microsecond)
	writer, ok := service.Store.(creatorImpressionWriter)
	if !ok {
		return false, httpserver.NewApiError(http.StatusServiceUnavailable, "IMPRESSION_STORAGE_UNAVAILABLE", "Durable impression storage is unavailable.")
	}
	return writer.InsertCreatorImpression(ctx, event)
}
