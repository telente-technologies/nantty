ALTER TABLE creator_policy_standing_snapshots
  ADD COLUMN fraud_score integer,
  ADD COLUMN risk_score integer,
  ADD COLUMN borderline_content boolean,
  ADD CONSTRAINT creator_standing_v2_risk_complete CHECK (
    source <> 'moderation_creator_standing_v2' OR
    (fraud_score IS NOT NULL AND fraud_score BETWEEN 0 AND 100 AND
     risk_score IS NOT NULL AND risk_score BETWEEN 0 AND 100 AND borderline_content IS NOT NULL)
  );
