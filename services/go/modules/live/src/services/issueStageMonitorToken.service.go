package services

import (
	"context"

	"github.com/google/uuid"

	liveerrors "nantty/modules/live/src/errors"
	"nantty/modules/live/src/generated/ent/livesession"
	"nantty/modules/live/src/integrations"
	"nantty/modules/live/src/types"
)

func (service *LiveService) IssueStageMonitorToken(ctx context.Context, actor types.Actor, liveId uuid.UUID) (types.MediaTokenView, error) {
	session, err := service.requireHost(ctx, actor, liveId)
	if err != nil {
		return types.MediaTokenView{}, err
	}
	if session.State != livesession.StateLive {
		return types.MediaTokenView{}, liveerrors.LiveNotActive
	}
	if err := service.EnsureHostCanGoLive(ctx, actor.UserId.String()); err != nil {
		return types.MediaTokenView{}, err
	}
	participants, err := service.lookupParticipants(ctx, actor.UserId)
	if err != nil {
		return types.MediaTokenView{}, err
	}
	token, err := service.Tokens.IssueParticipantToken(integrations.MediaGrant{
		Room: session.LivekitRoom, Identity: "host-monitor-" + uuid.NewString(), Name: participants[actor.UserId].Name,
		CanPublish: false, CanPublishData: false, Role: "viewer", TimeToLive: service.Settings.MediaTokenTimeToLive,
	})
	if err != nil {
		return types.MediaTokenView{}, err
	}
	return types.MediaTokenView{Url: service.Settings.LiveKitPublicUrl, Token: token, CanPublish: false, Role: "viewer"}, nil
}
