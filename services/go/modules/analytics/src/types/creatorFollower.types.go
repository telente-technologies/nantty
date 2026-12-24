package types

import (
	"github.com/google/uuid"
	"time"
)

type CreatorFollowerRelationship struct {
	RelationshipID uuid.UUID `json:"relationshipId"`
	FollowerID     uuid.UUID `json:"followerId"`
}

// An active manifest asserts a complete current relationship inventory.
// An inactive revision withdraws that assertion.
type CreatorFollowerManifest struct {
	ManifestID    uuid.UUID                     `json:"manifestId"`
	CreatorID     uuid.UUID                     `json:"creatorId"`
	Revision      int64                         `json:"revision"`
	ObservedAt    time.Time                     `json:"observedAt"`
	Active        *bool                         `json:"active"`
	Relationships []CreatorFollowerRelationship `json:"relationships"`
}

type CreatorFollowerFraudEvidence struct {
	EvidenceID     uuid.UUID `json:"evidenceId"`
	RelationshipID uuid.UUID `json:"relationshipId"`
	CreatorID      uuid.UUID `json:"creatorId"`
	FollowerID     uuid.UUID `json:"followerId"`
	Revision       int64     `json:"revision"`
	Approved       *bool     `json:"approved"`
}

type CreatorFollowerAudit struct {
	CreatorFollowerRelationship
	FraudEvidenceID        *uuid.UUID `json:"fraudEvidenceId"`
	VerificationEvidenceID *uuid.UUID `json:"verificationEvidenceId"`
	FraudApproved          bool       `json:"fraudApproved"`
	Verified               bool       `json:"verified"`
}

type CreatorFollowerAggregate struct {
	CreatorID         uuid.UUID              `json:"creatorId"`
	AsOf              string                 `json:"asOf"`
	ManifestID        *uuid.UUID             `json:"manifestId"`
	RealFollowers     *int                   `json:"realFollowers"`
	VerifiedFollowers *int                   `json:"verifiedFollowers"`
	Evidence          []CreatorFollowerAudit `json:"evidence"`
}
