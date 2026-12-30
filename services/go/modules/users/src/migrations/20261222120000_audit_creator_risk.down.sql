ALTER TABLE creator_policy_standing_snapshots
  DROP CONSTRAINT creator_standing_v2_risk_complete,
  DROP COLUMN borderline_content,
  DROP COLUMN risk_score,
  DROP COLUMN fraud_score;
