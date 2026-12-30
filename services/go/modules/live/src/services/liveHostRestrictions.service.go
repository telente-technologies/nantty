package services

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"time"

	liveerrors "nantty/modules/live/src/errors"
	"nantty/modules/live/src/generated/ent"
	"nantty/modules/live/src/generated/ent/livehostrestriction"
	platformevents "nantty/platform/events"
)

func (service *LiveService) EnsureHostCanGoLive(ctx context.Context, hostId string) error {
	identifier, err := uuid.Parse(hostId)
	if err != nil {
		return liveerrors.CreatorEligibilityUnavailable
	}
	if err := service.EnsureCreatorProgramMember(ctx, identifier); err != nil {
		return err
	}
	restricted, err := service.Client.LiveHostRestriction.Query().Where(livehostrestriction.ID(identifier.String()), livehostrestriction.CanGoLive(false)).Exist(ctx)
	if err != nil {
		return err
	}
	if restricted {
		return liveerrors.LiveRestricted
	}
	return nil
}

func (service *LiveService) EnsureCreatorProgramMember(ctx context.Context, userId uuid.UUID) error {
	if service.Directory == nil {
		return liveerrors.CreatorEligibilityUnavailable
	}
	participants, err := service.Directory.LookupParticipants(ctx, []uuid.UUID{userId})
	if err != nil {
		return liveerrors.CreatorEligibilityUnavailable
	}
	participant, found := participants[userId]
	if !found || !participant.IsCreatorProgramMember {
		return liveerrors.CreatorProgramNeeded
	}
	return nil
}

func (service *LiveService) ApplyHostAccountHealth(ctx context.Context, hostId string, canGoLive bool, occurredAt time.Time) error {
	identifier, err := canonicalHostID(hostId)
	if err != nil {
		return err
	}
	hostId = identifier
	return service.RunInTransaction(ctx, func(tx *ent.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", "live-host-health:"+hostId); err != nil {
			return err
		}
		existing, err := tx.LiveHostRestriction.Get(ctx, hostId)
		if err != nil && !ent.IsNotFound(err) {
			return err
		}
		if existing != nil && (occurredAt.Before(existing.HealthChangedAt) || (occurredAt.Equal(existing.HealthChangedAt) && (!existing.CanGoLive || canGoLive))) {
			return nil
		}
		return tx.LiveHostRestriction.Create().SetID(hostId).SetCanGoLive(canGoLive).SetHealthChangedAt(occurredAt).SetUpdatedAt(service.Now().UTC()).
			OnConflictColumns(livehostrestriction.FieldID).UpdateNewValues().Exec(ctx)
	})
}

func (service *LiveService) HandleAccountHealthChangedMessage(ctx context.Context, body []byte) error {
	var envelope platformevents.EventEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("%w: live event is not an envelope", platformevents.ErrPoisonMessage)
	}
	var data struct {
		AccountId string `json:"accountId"`
		CanGoLive bool   `json:"canGoLive"`
	}
	if err := json.Unmarshal(envelope.Data, &data); err != nil || envelope.Type != "accountHealth.changed" || envelope.Subject != data.AccountId || data.AccountId == "" {
		return fmt.Errorf("%w: accountHealth.changed data is malformed", platformevents.ErrPoisonMessage)
	}
	if _, err := uuid.Parse(data.AccountId); err != nil {
		return fmt.Errorf("%w: accountHealth.changed account ID is invalid", platformevents.ErrPoisonMessage)
	}
	return service.ApplyHostAccountHealth(ctx, data.AccountId, data.CanGoLive, envelope.OccurredAt)
}

func canonicalHostID(raw string) (string, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return "", liveerrors.CreatorEligibilityUnavailable
	}
	return id.String(), nil
}
