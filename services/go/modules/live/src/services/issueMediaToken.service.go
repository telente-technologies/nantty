package services

import (
	"context"
	liveerrors "nantty/modules/live/src/errors"
	"nantty/modules/live/src/integrations"
	"nantty/modules/live/src/types"

	"github.com/google/uuid"

	"nantty/modules/live/src/generated/ent"
	"nantty/modules/live/src/generated/ent/guestslot"
	"nantty/modules/live/src/generated/ent/livesession"
)

func (service *LiveService) IssueMediaToken(ctx context.Context, actor types.Actor, liveId uuid.UUID) (types.MediaTokenView, error) {
	participants, err := service.lookupParticipants(ctx, actor.UserId)
	if err != nil {
		return types.MediaTokenView{}, err
	}
	session, err := service.Client.LiveSession.Get(ctx, liveId)
	if ent.IsNotFound(err) {
		return types.MediaTokenView{}, liveerrors.LiveNotFound
	}
	if err != nil {
		return types.MediaTokenView{}, err
	}
	if session.State == livesession.StateEnded {
		return types.MediaTokenView{}, liveerrors.LiveNotActive
	}
	if session.HostID != actor.UserId {
		seated, err := service.Client.GuestSlot.Query().Where(
			guestslot.LiveID(liveId), guestslot.UserID(actor.UserId),
			guestslot.StateIn(guestslot.State(SlotJoining), guestslot.State(SlotOnStage), guestslot.State(SlotReconnecting)),
		).Exist(ctx)
		if err != nil {
			return types.MediaTokenView{}, err
		}
		if !seated {
			if err := service.requireLiveAccess(ctx, session, actor.UserId); err != nil {
				return types.MediaTokenView{}, err
			}
			token, err := service.Tokens.IssueParticipantToken(integrations.MediaGrant{
				Room: session.LivekitRoom, Identity: actor.UserId.String(), Name: participants[actor.UserId].Name,
				Role: "viewer", TimeToLive: service.Settings.MediaTokenTimeToLive,
			})
			if err != nil {
				return types.MediaTokenView{}, err
			}
			return types.MediaTokenView{Url: service.Settings.LiveKitPublicUrl, Token: token, Role: "viewer"}, nil
		}
	}
	var result types.MediaTokenView
	var room string
	err = service.RunInTransaction(ctx, func(tx *ent.Tx) error {
		session, err := service.lockLiveSession(ctx, tx, liveId)
		if ent.IsNotFound(err) {
			return liveerrors.LiveNotFound
		}
		if err != nil {
			return err
		}
		if session.State == livesession.StateEnded {
			return liveerrors.LiveNotActive
		}
		role, canPublish := "viewer", false
		if session.HostID == actor.UserId {
			if err := service.EnsureHostCanGoLive(ctx, actor.UserId.String()); err != nil {
				return err
			}
			role, canPublish = "host", true
		} else {
			seated, err := tx.GuestSlot.Query().Where(
				guestslot.LiveID(liveId), guestslot.UserID(actor.UserId),
				guestslot.StateIn(guestslot.State(SlotJoining), guestslot.State(SlotOnStage), guestslot.State(SlotReconnecting)),
			).Exist(ctx)
			if err != nil {
				return err
			}
			if seated {
				role, canPublish = "guest", true
			} else if err := service.requireLiveAccess(ctx, session, actor.UserId); err != nil {
				return err
			}
		}
		if canPublish {
			state, err := service.lockOrCreateSafetyState(ctx, tx, session, service.Now())
			if err != nil {
				return err
			}
			canPublish = !state.HoldActive
		}
		token, err := service.Tokens.IssueParticipantToken(integrations.MediaGrant{
			Room: session.LivekitRoom, Identity: actor.UserId.String(), Name: participants[actor.UserId].Name,
			CanPublish: canPublish, CanPublishData: role != "viewer", Role: role, TimeToLive: service.Settings.MediaTokenTimeToLive,
		})
		if err != nil {
			return err
		}
		room = session.LivekitRoom
		result = types.MediaTokenView{Url: service.Settings.LiveKitPublicUrl, Token: token, CanPublish: canPublish, Role: role}
		return nil
	})
	if err != nil {
		return types.MediaTokenView{}, err
	}
	if result.CanPublish {
		service.bestEffortMedia(ctx, "ensure room", service.Media.EnsureRoom(ctx, room))
	}
	return result, nil
}
