ALTER TABLE creator_follower_fraud_evidence
    DROP CONSTRAINT follower_review_audit_complete,
    DROP COLUMN reviewed_manifest_id,
    DROP COLUMN review_reason,
    DROP COLUMN reviewer_id;
