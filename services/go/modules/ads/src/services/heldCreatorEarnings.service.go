package services

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"nantty/modules/ads/src/events"
	"nantty/modules/ads/src/generated/ent"
	"nantty/modules/ads/src/generated/ent/adcreatorearning"
	"nantty/modules/ads/src/generated/ent/adcreatormonetisationhold"
	"nantty/modules/ads/src/types"
)

func creatorPausedInTransaction(ctx context.Context, tx *ent.Tx, creator string) (bool, error) {
	return tx.AdCreatorMonetisationHold.Query().Where(adcreatormonetisationhold.ID(creator), adcreatormonetisationhold.IsPaused(true)).Exist(ctx)
}

// AccruedMicros includes held liability. PostedMinor tracks only amounts
// already emitted to the wallet. Run even when there are no new impressions.
func (settlement AdSettlement) ReleaseHeldCreatorEarnings(ctx context.Context) error {
	rows, err := settlement.Client.AdCreatorEarning.Query().Where(func(selector *sql.Selector) {
        selector.Where(sql.ExprP(selector.C(adcreatorearning.FieldAccruedMicros) + " / ? > " + selector.C(adcreatorearning.FieldPostedMinor), types.MicrosPerMinorUnit))
    }).All(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if err := settlement.releaseCreatorEarning(ctx, row.CreatorUserID, row.Currency, row.ID); err != nil {
			return err
		}
	}
	return nil
}

func (settlement AdSettlement) releaseCreatorEarning(ctx context.Context, creator, currency string, id uuid.UUID) error {
	tx, err := settlement.Client.Tx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", "ad-creator-hold:"+creator); err != nil {
		return err
	}
	paused, err := creatorPausedInTransaction(ctx, tx, creator)
	if err != nil {
		return err
	}
	if paused {
		return nil
	}
	earning, err := tx.AdCreatorEarning.Query().Where(adcreatorearning.ID(id)).ForUpdate().Only(ctx)
	if err != nil {
		return err
	}
	delta := earning.AccruedMicros/types.MicrosPerMinorUnit - earning.PostedMinor
	if delta <= 0 {
		return nil
	}
	if err := tx.AdCreatorEarning.UpdateOneID(id).AddPostedMinor(delta).Exec(ctx); err != nil {
		return err
	}
	key := fmt.Sprintf("adHeld:%s:%d", id, earning.PostedMinor+delta)
	if err := events.EnqueueOutboxEventInTransaction(ctx, tx, events.AdCreatorEarningsPosted, creator, settlement.Now(), events.AdCreatorEarningsPostedEventData{
		CreatorUserId: creator, Currency: currency, AmountMinor: delta, BatchId: id.String(), IdempotencyKey: key,
	}); err != nil {
		return err
	}
	return tx.Commit()
}
