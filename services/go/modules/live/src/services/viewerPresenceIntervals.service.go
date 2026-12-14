package services

import (
	"context"
	"database/sql"
	"sort"
	"time"

	"github.com/google/uuid"

	"nantty/modules/live/src/generated/ent"
)

type PresenceInterval struct {
	JoinedAt time.Time
	LeftAt   *time.Time
}

func openPresenceInterval(ctx context.Context, tx *ent.Tx, liveId, userId uuid.UUID, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO live_viewer_presence_intervals (id, live_id, user_id, joined_at) VALUES ($1, $2, $3, $4) ON CONFLICT (live_id, user_id) WHERE left_at IS NULL DO NOTHING`, uuid.New(), liveId, userId, now)
	return err
}

func closePresenceIntervals(ctx context.Context, tx *ent.Tx, liveId uuid.UUID, userIds []uuid.UUID, now time.Time) error {
	for _, userId := range userIds {
		if _, err := tx.ExecContext(ctx, `UPDATE live_viewer_presence_intervals SET left_at = $1 WHERE live_id = $2 AND user_id = $3 AND left_at IS NULL`, now, liveId, userId); err != nil {
			return err
		}
	}
	return nil
}

func closeAllPresenceIntervals(ctx context.Context, tx *ent.Tx, liveId uuid.UUID, now time.Time) error {
	_, err := tx.ExecContext(ctx, `UPDATE live_viewer_presence_intervals SET left_at = $1 WHERE live_id = $2 AND left_at IS NULL`, now, liveId)
	return err
}

func (service *LiveService) loadPresenceIntervals(ctx context.Context, liveId uuid.UUID) (map[uuid.UUID][]PresenceInterval, error) {
	rows, err := service.Client.QueryContext(ctx, `SELECT user_id, joined_at, left_at FROM live_viewer_presence_intervals WHERE live_id = $1`, liveId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	intervals := map[uuid.UUID][]PresenceInterval{}
	for rows.Next() {
		var userId uuid.UUID
		var joinedAt time.Time
		var leftAt sql.NullTime
		if err := rows.Scan(&userId, &joinedAt, &leftAt); err != nil {
			return nil, err
		}
		interval := PresenceInterval{JoinedAt: joinedAt}
		if leftAt.Valid {
			left := leftAt.Time
			interval.LeftAt = &left
		}
		intervals[userId] = append(intervals[userId], interval)
	}
	return intervals, rows.Err()
}

func LiveViewerPresenceSeconds(liveStartedAt, liveEndedAt time.Time, intervals []PresenceInterval) int64 {
	type span struct{ from, until time.Time }
	spans := make([]span, 0, len(intervals))
	for _, interval := range intervals {
		from, until := interval.JoinedAt, liveEndedAt
		if interval.LeftAt != nil {
			until = *interval.LeftAt
		}
		if from.Before(liveStartedAt) {
			from = liveStartedAt
		}
		if until.After(liveEndedAt) {
			until = liveEndedAt
		}
		if until.After(from) {
			spans = append(spans, span{from, until})
		}
	}
	sort.Slice(spans, func(left, right int) bool { return spans[left].from.Before(spans[right].from) })
	var total time.Duration
	var current *span
	for index := range spans {
		next := spans[index]
		if current != nil && !next.from.After(current.until) {
			if next.until.After(current.until) {
				current.until = next.until
			}
			continue
		}
		if current != nil {
			total += current.until.Sub(current.from)
		}
		current = &next
	}
	if current != nil {
		total += current.until.Sub(current.from)
	}
	return int64(total.Seconds())
}
