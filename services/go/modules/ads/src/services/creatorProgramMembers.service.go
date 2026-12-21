package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"nantty/modules/ads/src/generated/ent"
	"nantty/modules/ads/src/generated/ent/adcreatorprogrammember"
	platformevents "nantty/platform/events"
)

const (
	CreatorApplicationDecided = "creatorApplication.decided"
	CreatorStandingChanged    = "creator.standingChanged"
)

type CreatorProgramMembers struct {
	Client *ent.Client
	Now    func() time.Time
}

func (members CreatorProgramMembers) Apply(ctx context.Context, userId string, approved bool, occurredAt time.Time) error {
	newerOrRestrictive := entsql.ExprP(`"ad_creator_program_members"."status_changed_at" < EXCLUDED."status_changed_at" OR ("ad_creator_program_members"."status_changed_at" = EXCLUDED."status_changed_at" AND "ad_creator_program_members"."approved" AND NOT EXCLUDED."approved")`)
	err := members.Client.AdCreatorProgramMember.Create().SetID(userId).SetApproved(approved).SetStatusChangedAt(occurredAt).SetUpdatedAt(members.Now().UTC()).
		OnConflict(entsql.ConflictColumns(adcreatorprogrammember.FieldID), entsql.ResolveWithNewValues(), entsql.UpdateWhere(newerOrRestrictive)).Exec(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}

func (members CreatorProgramMembers) IsApprovedCreator(ctx context.Context, userId string) (bool, error) {
	if userId == "" {
		return false, nil
	}
	row, err := members.Client.AdCreatorProgramMember.Get(ctx, userId)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return row.Approved, nil
}

func (members CreatorProgramMembers) IsApprovedCreatorForUpdate(ctx context.Context, userId string) (bool, error) {
	row, err := members.Client.AdCreatorProgramMember.Query().Where(adcreatorprogrammember.ID(userId)).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return row.Approved, nil
}

func (members CreatorProgramMembers) HandleCreatorProgramMessage(ctx context.Context, envelope platformevents.EventEnvelope) error {
	switch envelope.Type {
	case CreatorApplicationDecided:
		var data struct {
			AccountId string `json:"accountId"`
			Status    string `json:"status"`
		}
		if err := json.Unmarshal(envelope.Data, &data); err != nil || !validCreatorEventSubject(envelope.Subject, data.AccountId) {
			return fmt.Errorf("%w: %s data is malformed", platformevents.ErrPoisonMessage, envelope.Type)
		}
		if data.Status != "approved" {
			return nil
		}
		return members.Apply(ctx, data.AccountId, true, envelope.OccurredAt)
	case CreatorStandingChanged:
		var data struct {
			UserId string `json:"userId"`
			Status string `json:"status"`
		}
		if err := json.Unmarshal(envelope.Data, &data); err != nil || !validCreatorEventSubject(envelope.Subject, data.UserId) || (data.Status != "approved" && data.Status != "suspended") {
			return fmt.Errorf("%w: %s data is malformed", platformevents.ErrPoisonMessage, envelope.Type)
		}
		return members.Apply(ctx, data.UserId, data.Status == "approved", envelope.OccurredAt)
	}
	return nil
}

func validCreatorEventSubject(subject, accountID string) bool {
	id, err := uuid.Parse(accountID)
	return err == nil && id.String() == accountID && subject == accountID
}
