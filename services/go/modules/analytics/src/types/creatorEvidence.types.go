package types

import "github.com/google/uuid"

// SubjectID is an account for viewer verification and a source event for fraud clearance.
// Revisions are monotonically assigned by the respective authoritative source.
type CreatorEvidence struct {
	EvidenceID uuid.UUID `json:"evidenceId"`
	SubjectID  uuid.UUID `json:"subjectId"`
	Revision   int64     `json:"revision"`
	Approved   *bool     `json:"approved"`
}

type QualifiedImpression struct {
	SourceEventID          uuid.UUID `json:"sourceEventId"`
	VerificationEvidenceID uuid.UUID `json:"verificationEvidenceId"`
	FraudEvidenceID        uuid.UUID `json:"fraudEvidenceId"`
}

type CreatorImpressionAggregate struct {
	CreatorAccountID uuid.UUID             `json:"creatorAccountId"`
	WindowStart      string                `json:"windowStart"`
	AsOf             string                `json:"asOf"`
	Count            int                   `json:"count"`
	Evidence         []QualifiedImpression `json:"evidence"`
}
