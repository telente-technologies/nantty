package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"nantty/modules/analytics/src/types"
)

var ErrEvidenceConflict = errors.New("evidence identifier or revision conflicts")

func (s *PostgresStore) InsertCreatorEvidence(ctx context.Context, kind string, e types.CreatorEvidence) (bool, error) {
	result, err := s.Database.ExecContext(ctx, `INSERT INTO creator_impression_evidence
        (evidence_id, evidence_kind, subject_id, revision, approved) VALUES ($1,$2,$3,$4,$5)
        ON CONFLICT DO NOTHING`, e.EvidenceID, kind, e.SubjectID, e.Revision, *e.Approved)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	if err != nil || n == 1 {
		return n == 1, err
	}
	var same bool
	err = s.Database.QueryRowContext(ctx, `SELECT evidence_kind=$2 AND subject_id=$3 AND revision=$4 AND approved=$5
        FROM creator_impression_evidence WHERE evidence_id=$1`,
		e.EvidenceID, kind, e.SubjectID, e.Revision, *e.Approved).Scan(&same)
	if err != nil || !same {
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		return false, ErrEvidenceConflict
	}
	return false, nil
}

// A single statement observes a consistent database snapshot. Latest revision wins,
// including revocations received after an approval. Evidence IDs make each row auditable.
func (s *PostgresStore) QualifiedCreatorImpressions(ctx context.Context, creator uuid.UUID, start, end time.Time) ([]types.QualifiedImpression, error) {
	rows, err := s.Database.QueryContext(ctx, `SELECT o.source_event_id, v.evidence_id, f.evidence_id
        FROM creator_impression_observations o
        JOIN LATERAL (SELECT evidence_id, approved FROM creator_impression_evidence
            WHERE evidence_kind='viewer_verification' AND subject_id=o.viewer_account_id AND received_at <= $3
            ORDER BY revision DESC LIMIT 1) v ON v.approved
        JOIN LATERAL (SELECT evidence_id, approved FROM creator_impression_evidence
            WHERE evidence_kind='fraud_clearance' AND subject_id=o.source_event_id AND received_at <= $3
            ORDER BY revision DESC LIMIT 1) f ON f.approved
        WHERE o.creator_account_id=$1 AND o.occurred_at >= $2 AND o.occurred_at < $3
          AND o.received_at <= $3 AND o.viewer_account_id <> o.creator_account_id
        ORDER BY o.source_event_id`, creator, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []types.QualifiedImpression{}
	for rows.Next() {
		var item types.QualifiedImpression
		if err := rows.Scan(&item.SourceEventID, &item.VerificationEvidenceID, &item.FraudEvidenceID); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
