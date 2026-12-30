package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"nantty/modules/analytics/src/types"
)

// ReviewFollower serializes revision allocation with manifest and evidence writes.
func (s *PostgresStore) ReviewFollower(ctx context.Context, creator uuid.UUID, reviewer string, r types.CreatorFollowerReview, now time.Time) (types.CreatorFollowerFraudEvidence, error) {
	var result types.CreatorFollowerFraudEvidence
	tx, err := s.Database.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	// Existing fraud ingestion writes bindings before evidence. Use the same lock order.
	if _, err = tx.ExecContext(ctx, `LOCK TABLE creator_follower_manifests, creator_follower_bindings, creator_follower_fraud_evidence IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return result, err
	}
	var same bool
	err = tx.QueryRowContext(ctx, `SELECT creator_id=$2 AND relationship_id=$3 AND follower_id=$4 AND approved=$5
        AND reviewer_id=$6 AND review_reason=$7 AND reviewed_manifest_id=$8, revision
        FROM creator_follower_fraud_evidence WHERE evidence_id=$1`,
		r.EvidenceID, creator, r.RelationshipID, r.FollowerID, *r.Approved, reviewer, r.Reason, r.ManifestID).Scan(&same, &result.Revision)
	if err == nil {
		if !same {
			return result, ErrEvidenceConflict
		}
		result.EvidenceID, result.CreatorID, result.RelationshipID, result.FollowerID, result.Approved = r.EvidenceID, creator, r.RelationshipID, r.FollowerID, r.Approved
		return result, tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}
	var manifest uuid.UUID
	var active bool
	var observed time.Time
	var contains bool
	err = tx.QueryRowContext(ctx, `SELECT manifest_id, active, observed_at,
        EXISTS (SELECT 1 FROM jsonb_to_recordset(relationships) AS x("relationshipId" uuid, "followerId" uuid)
          WHERE x."relationshipId"=$2 AND x."followerId"=$3)
        FROM creator_follower_manifests WHERE creator_id=$1 ORDER BY revision DESC LIMIT 1`,
		creator, r.RelationshipID, r.FollowerID).Scan(&manifest, &active, &observed, &contains)
	if errors.Is(err, sql.ErrNoRows) {
		return result, ErrEvidenceConflict
	}
	if err != nil {
		return result, err
	}
	if manifest != r.ManifestID || !active || !contains || observed.After(now) || observed.Before(now.Add(-24*time.Hour)) {
		return result, ErrEvidenceConflict
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO creator_follower_bindings (relationship_id,creator_id,follower_id)
        VALUES ($1,$2,$3) ON CONFLICT (relationship_id) DO NOTHING`, r.RelationshipID, creator, r.FollowerID); err != nil {
		return result, err
	}
	var bound bool
	if err = tx.QueryRowContext(ctx, `SELECT creator_id=$2 AND follower_id=$3 FROM creator_follower_bindings WHERE relationship_id=$1`,
		r.RelationshipID, creator, r.FollowerID).Scan(&bound); err != nil {
		return result, err
	}
	if !bound {
		return result, ErrEvidenceConflict
	}
	var revision int64
	if err = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(revision),0) FROM creator_follower_fraud_evidence WHERE relationship_id=$1`, r.RelationshipID).Scan(&revision); err != nil {
		return result, err
	}
	if revision == 9223372036854775807 {
		return result, ErrEvidenceConflict
	}
	revision++
	_, err = tx.ExecContext(ctx, `INSERT INTO creator_follower_fraud_evidence
        (evidence_id,relationship_id,creator_id,follower_id,revision,approved,reviewer_id,review_reason,reviewed_manifest_id)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		r.EvidenceID, r.RelationshipID, creator, r.FollowerID, revision, *r.Approved, reviewer, r.Reason, r.ManifestID)
	if err != nil {
		return result, err
	}
	if err = tx.Commit(); err != nil {
		return result, err
	}
	return types.CreatorFollowerFraudEvidence{EvidenceID: r.EvidenceID, CreatorID: creator, RelationshipID: r.RelationshipID, FollowerID: r.FollowerID, Revision: revision, Approved: r.Approved}, nil
}
