package services

import (
	"context"
	"time"

	liveerrors "nantty/modules/live/src/errors"
	"nantty/modules/live/src/generated/ent"
	"nantty/modules/live/src/generated/ent/livecomment"
	"nantty/modules/live/src/generated/ent/livesession"
	"nantty/modules/live/src/generated/ent/liveviewer"
	"nantty/modules/live/src/types"

	"github.com/google/uuid"
)

type liveFollowerAnalytics interface {
	CountNewFollowersBetween(context.Context, uuid.UUID, time.Time, time.Time) (int64, error)
}

func (service *LiveService) GetLiveAnalytics(ctx context.Context, actor types.Actor, liveId uuid.UUID) (types.LiveAnalyticsView, error) {
	session, err := service.Client.LiveSession.Get(ctx, liveId)
	if ent.IsNotFound(err) {
		return types.LiveAnalyticsView{}, liveerrors.LiveNotFound
	}
	if err != nil {
		return types.LiveAnalyticsView{}, err
	}
	if session.HostID != actor.UserId {
		return types.LiveAnalyticsView{}, liveerrors.NotLiveHost
	}
	if session.State != livesession.StateEnded || session.StartedAt == nil || session.EndedAt == nil {
		return types.LiveAnalyticsView{}, liveerrors.LiveAnalyticsNotAvailable
	}
	uniqueViewers, err := service.Client.LiveViewer.Query().Where(liveviewer.LiveID(liveId)).Count(ctx)
	if err != nil {
		return types.LiveAnalyticsView{}, err
	}
	comments, err := service.Client.LiveComment.Query().Where(livecomment.LiveID(liveId), livecomment.DeletedAtIsNil()).Count(ctx)
	if err != nil {
		return types.LiveAnalyticsView{}, err
	}
	start, end := *session.StartedAt, *session.EndedAt
	duration := end.Sub(start).Seconds()
	if duration < 0 {
		duration = 0
	}
	analytics := types.LiveAnalyticsView{
		LiveId: liveId.String(), UniqueViewers: int64(uniqueViewers), PeakViewers: session.PeakViewers,
		Comments: int64(comments), StartedAt: formatOptionalTime(&start), EndedAt: formatOptionalTime(&end), DurationSeconds: int64(duration),
	}
	if relations, ok := service.Relations.(liveFollowerAnalytics); ok {
		followers, countErr := relations.CountNewFollowersBetween(ctx, session.HostID, start, end)
		if countErr != nil {
			service.Logger.WarnContext(ctx, "live new-follower analytics unavailable", "liveId", liveId, "error", countErr)
		} else {
			analytics.NewFollowers = &followers
		}
	}
	return analytics, nil
}
