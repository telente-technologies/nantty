package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"nantty/modules/analytics/src/types"
)

func (s *PostgresStore) InsertFollowerManifest(ctx context.Context, m types.CreatorFollowerManifest) (bool, error) {
	relationships, err := json.Marshal(m.Relationships)
	if err != nil {
		return false, err
	}
	res, err := s.Database.ExecContext(ctx, `INSERT INTO creator_follower_manifests
      (manifest_id, creator_id, revision, active, observed_at, relationships) VALUES ($1,$2,$3,$4,$5,$6::jsonb)
      ON CONFLICT DO NOTHING`, m.ManifestID, m.CreatorID, m.Revision, *m.Active, m.ObservedAt, string(relationships))
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil || n == 1 {
		return n == 1, err
	}
	var same bool
	err = s.Database.QueryRowContext(ctx, `SELECT creator_id=$2 AND revision=$3 AND active=$4 AND observed_at=$5 AND relationships=$6::jsonb
      FROM creator_follower_manifests WHERE manifest_id=$1`, m.ManifestID, m.CreatorID, m.Revision, *m.Active, m.ObservedAt, string(relationships)).Scan(&same)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if err != nil || !same {
		return false, ErrEvidenceConflict
	}
	return false, nil
}

func (s *PostgresStore) InsertFollowerFraud(ctx context.Context, e types.CreatorFollowerFraudEvidence) (bool, error) {
	tx, err := s.Database.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO creator_follower_bindings (relationship_id,creator_id,follower_id)
      VALUES ($1,$2,$3) ON CONFLICT (relationship_id) DO NOTHING`, e.RelationshipID, e.CreatorID, e.FollowerID)
	if err != nil {
		return false, err
	}
	var bound bool
	err = tx.QueryRowContext(ctx, `SELECT creator_id=$2 AND follower_id=$3 FROM creator_follower_bindings WHERE relationship_id=$1`,
		e.RelationshipID, e.CreatorID, e.FollowerID).Scan(&bound)
	if err != nil {
		return false, err
	}
	if !bound {
		return false, ErrEvidenceConflict
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO creator_follower_fraud_evidence
      (evidence_id,relationship_id,creator_id,follower_id,revision,approved) VALUES ($1,$2,$3,$4,$5,$6)
      ON CONFLICT DO NOTHING`, e.EvidenceID, e.RelationshipID, e.CreatorID, e.FollowerID, e.Revision, *e.Approved)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n == 1 {
		return true, tx.Commit()
	}
	var same bool
	err = tx.QueryRowContext(ctx, `SELECT relationship_id=$2 AND creator_id=$3 AND follower_id=$4 AND revision=$5 AND approved=$6
      FROM creator_follower_fraud_evidence WHERE evidence_id=$1`, e.EvidenceID, e.RelationshipID, e.CreatorID, e.FollowerID, e.Revision, *e.Approved).Scan(&same)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if err != nil || !same {
		return false, ErrEvidenceConflict
	}
	return false, tx.Commit()
}

func (s *PostgresStore) AggregateFollowers(ctx context.Context, creator uuid.UUID, now time.Time) (types.CreatorFollowerAggregate, error) {
	result := types.CreatorFollowerAggregate{CreatorID: creator, AsOf: now.Format(time.RFC3339Nano), Evidence: []types.CreatorFollowerAudit{}}
	tx, err := s.Database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	var id uuid.UUID
	var active bool
	var observed time.Time
	var raw []byte
	err = tx.QueryRowContext(ctx, `SELECT manifest_id, active, observed_at, relationships FROM creator_follower_manifests
      WHERE creator_id=$1 AND received_at <= $2 ORDER BY revision DESC LIMIT 1`, creator, now).Scan(&id, &active, &observed, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	result.ManifestID = &id
	if !active || observed.After(now) || observed.Before(now.Add(-24*time.Hour)) {
		return result, nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT r."relationshipId", r."followerId", f.evidence_id, f.approved, v.evidence_id, v.approved
      FROM jsonb_to_recordset($2::jsonb) AS r("relationshipId" uuid, "followerId" uuid)
      LEFT JOIN LATERAL (SELECT evidence_id, approved, creator_id, follower_id FROM creator_follower_fraud_evidence
        WHERE relationship_id=r."relationshipId" AND received_at <= $3 ORDER BY revision DESC LIMIT 1) f
        ON f.creator_id=$1 AND f.follower_id=r."followerId"
      LEFT JOIN LATERAL (SELECT evidence_id, approved FROM creator_impression_evidence
        WHERE evidence_kind='viewer_verification' AND subject_id=r."followerId" AND received_at <= $3
        ORDER BY revision DESC LIMIT 1) v ON true
      ORDER BY r."relationshipId"`, creator, string(raw), now)
	if err != nil {
		return result, err
	}
	complete, real, verified := true, 0, 0
	for rows.Next() {
		var item types.CreatorFollowerAudit
		var fraud, verification sql.NullBool
		if err := rows.Scan(&item.RelationshipID, &item.FollowerID, &item.FraudEvidenceID, &fraud, &item.VerificationEvidenceID, &verification); err != nil {
			rows.Close()
			return result, err
		}
		if !fraud.Valid || !verification.Valid {
			complete = false
		}
		item.FraudApproved, item.Verified = fraud.Bool, verification.Bool
		if fraud.Bool {
			real++
			if verification.Bool {
				verified++
			}
		}
		result.Evidence = append(result.Evidence, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	if complete {
		result.RealFollowers = &real
		result.VerifiedFollowers = &verified
	}
	return result, nil
}
