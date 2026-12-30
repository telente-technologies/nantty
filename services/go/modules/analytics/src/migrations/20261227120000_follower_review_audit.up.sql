ALTER TABLE creator_follower_fraud_evidence
    ADD COLUMN reviewer_id text,
    ADD COLUMN review_reason text,
    ADD COLUMN reviewed_manifest_id uuid REFERENCES creator_follower_manifests(manifest_id),
    ADD CONSTRAINT follower_review_audit_complete CHECK (
        (reviewer_id IS NULL AND review_reason IS NULL AND reviewed_manifest_id IS NULL)
        OR (reviewer_id IS NOT NULL AND length(trim(reviewer_id)) > 0
            AND review_reason IS NOT NULL AND length(trim(review_reason)) > 0
            AND reviewed_manifest_id IS NOT NULL)
    );
