CREATE TABLE creator_impression_evidence (
    evidence_id uuid PRIMARY KEY,
    evidence_kind text NOT NULL CHECK (evidence_kind IN ('viewer_verification', 'fraud_clearance')),
    subject_id uuid NOT NULL CHECK (subject_id <> '00000000-0000-0000-0000-000000000000'),
    revision bigint NOT NULL CHECK (revision > 0),
    approved boolean NOT NULL,
    received_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (evidence_kind, subject_id, revision)
);
CREATE INDEX creator_impression_evidence_lookup_idx
    ON creator_impression_evidence (evidence_kind, subject_id, revision DESC);
