package types

import (
	"time"

	"github.com/google/uuid"
)

// An authenticated source observation is not proof of viewer verification or fraud clearance.
type CreatorImpressionObservation struct {
	SourceEventID    uuid.UUID `json:"sourceEventId"`
	CreatorAccountID uuid.UUID `json:"creatorAccountId"`
	ViewerAccountID  uuid.UUID `json:"viewerAccountId"`
	PostID           uuid.UUID `json:"postId"`
	OccurredAt       time.Time `json:"occurredAt"`
}
