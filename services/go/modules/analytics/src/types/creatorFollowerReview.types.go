package types

import "github.com/google/uuid"

// Approval is an explicit fraud decision. A nil value is never clearance.
type CreatorFollowerReview struct {
	EvidenceID     uuid.UUID `json:"evidenceId"`
	ManifestID     uuid.UUID `json:"manifestId"`
	RelationshipID uuid.UUID `json:"relationshipId"`
	FollowerID     uuid.UUID `json:"followerId"`
	Approved       *bool     `json:"approved"`
	Reason         string    `json:"reason"`
}
