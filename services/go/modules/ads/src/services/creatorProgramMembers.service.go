package services

import (
	"context"
	"encoding/json"
    "database/sql"
    "errors"
	"fmt"
	"time"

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
	if userId == "" || occurredAt.IsZero() {
        return fmt.Errorf("creator standing requires an account and event timestamp")
    }
    // Insert without overwriting an existing row, then compare the timestamp in
    // the UPDATE itself so concurrent deliveries cannot restore stale approval.
    err := members.Client.AdCreatorProgramMember.Create().SetID(userId).SetApproved(approved).
        SetStatusChangedAt(occurredAt).SetUpdatedAt(members.Now().UTC()).
        OnConflictColumns(adcreatorprogrammember.FieldID).DoNothing().Exec(ctx)
    if err != nil && !errors.Is(err, sql.ErrNoRows) {
        return err
    }
    newer := adcreatorprogrammember.StatusChangedAtLT(occurredAt)
    if !approved {
        newer = adcreatorprogrammember.Or(newer, adcreatorprogrammember.And(
            adcreatorprogrammember.StatusChangedAtEQ(occurredAt), adcreatorprogrammember.Approved(true)))
    }
    return members.Client.AdCreatorProgramMember.Update().
        Where(adcreatorprogrammember.ID(userId), newer).
        SetApproved(approved).SetStatusChangedAt(occurredAt).SetUpdatedAt(members.Now().UTC()).Exec(ctx)
}

func (members CreatorProgramMembers) IsCreatorApproved(ctx context.Context, userId string) (bool, error) {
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

func (members CreatorProgramMembers) HandleCreatorProgramMessage(ctx context.Context, envelope platformevents.EventEnvelope) error {
	switch envelope.Type {
	case CreatorApplicationDecided:
		var data struct {
			AccountId string `json:"accountId"`
			Status    string `json:"status"`
		}
		if err := json.Unmarshal(envelope.Data, &data); err != nil || data.AccountId == "" {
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
		if err := json.Unmarshal(envelope.Data, &data); err != nil || data.UserId == "" || (data.Status != "approved" && data.Status != "suspended") {
			return fmt.Errorf("%w: %s data is malformed", platformevents.ErrPoisonMessage, envelope.Type)
		}
		return members.Apply(ctx, data.UserId, data.Status == "approved", envelope.OccurredAt)
	}
	return nil
}
