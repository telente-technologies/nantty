package store

import (
	"context"
	"errors"

	"nantty/modules/analytics/src/types"
)

var ErrImpressionConflict = errors.New("source event ID already has different data")

// InsertCreatorImpression returns false for an identical replay.
func (store *PostgresStore) InsertCreatorImpression(ctx context.Context, event types.CreatorImpressionObservation) (bool, error) {
	result, err := store.Database.ExecContext(ctx, `INSERT INTO creator_impression_observations
        (source_event_id, creator_account_id, viewer_account_id, post_id, occurred_at)
        VALUES ($1,$2,$3,$4,$5) ON CONFLICT (source_event_id) DO NOTHING`,
		event.SourceEventID, event.CreatorAccountID, event.ViewerAccountID, event.PostID, event.OccurredAt)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	if err != nil || count == 1 {
		return count == 1, err
	}
	var identical bool
	err = store.Database.QueryRowContext(ctx, `SELECT creator_account_id=$2 AND viewer_account_id=$3
        AND post_id=$4 AND occurred_at=$5 FROM creator_impression_observations WHERE source_event_id=$1`,
		event.SourceEventID, event.CreatorAccountID, event.ViewerAccountID, event.PostID, event.OccurredAt).Scan(&identical)
	if err != nil {
		return false, err
	}
	if !identical {
		return false, ErrImpressionConflict
	}
	return false, nil
}
