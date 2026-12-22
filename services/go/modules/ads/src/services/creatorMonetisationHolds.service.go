package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	entsql "entgo.io/ent/dialect/sql"

	"nantty/modules/ads/src/generated/ent"
	"nantty/modules/ads/src/generated/ent/adcreatormonetisationhold"
	platformevents "nantty/platform/events"
)

type CreatorMonetisationHolds struct {
	Client *ent.Client
	Now    func() time.Time
}

func (holds CreatorMonetisationHolds) PausedCreators(ctx context.Context, creatorIds []string) (map[string]bool, error) {
	paused := map[string]bool{}
	if len(creatorIds) == 0 {
		return paused, nil
	}
	rows, err := holds.Client.AdCreatorMonetisationHold.Query().Where(adcreatormonetisationhold.IDIn(creatorIds...), adcreatormonetisationhold.IsPaused(true)).All(ctx)
	for _, row := range rows {
		paused[row.ID] = true
	}
	return paused, err
}

func (holds CreatorMonetisationHolds) Apply(ctx context.Context, accountId string, canMonetise bool, occurredAt time.Time) error {
	if accountId == "" || occurredAt.IsZero() {
		return fmt.Errorf("monetisation standing requires an account and event timestamp")
	}
	// Compare inside the upsert so concurrent deliveries cannot restore an
	// older approval. A pause wins when timestamps are identical.
	column := `"` + adcreatormonetisationhold.Table + `"."` + adcreatormonetisationhold.FieldHealthChangedAt + `"`
	newer := entsql.ExprP(column + ` < EXCLUDED."health_changed_at" OR (` + column +
		` = EXCLUDED."health_changed_at" AND EXCLUDED."is_paused")`)
	err := holds.Client.AdCreatorMonetisationHold.Create().SetID(accountId).SetIsPaused(!canMonetise).
		SetHealthChangedAt(occurredAt).SetUpdatedAt(holds.Now().UTC()).
		OnConflict(entsql.ConflictColumns(adcreatormonetisationhold.FieldID), entsql.ResolveWithNewValues(), entsql.UpdateWhere(newer)).Exec(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}

func (holds CreatorMonetisationHolds) HandleAccountHealthMessage(ctx context.Context, body []byte) error {
	var envelope platformevents.EventEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("%w: not an envelope", platformevents.ErrPoisonMessage)
	}
	if envelope.Type != "accountHealth.changed" {
		return nil
	}
	var data struct {
		AccountId   string `json:"accountId"`
		CanMonetise bool   `json:"canMonetise"`
	}
	if err := json.Unmarshal(envelope.Data, &data); err != nil || data.AccountId == "" {
		return fmt.Errorf("%w: accountHealth.changed data is malformed", platformevents.ErrPoisonMessage)
	}
	return holds.Apply(ctx, data.AccountId, data.CanMonetise, envelope.OccurredAt)
}

func ExcludePausedCreatorsFromConsumption(weights []ConsumptionWeight, paused map[string]bool) []ConsumptionWeight {
	kept := make([]ConsumptionWeight, 0, len(weights))
	for _, weight := range weights {
		if !paused[weight.CreatorUserId] {
			kept = append(kept, weight)
		}
	}
	return kept
}
