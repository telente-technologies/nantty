package creators_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"nantty/modules/creators/src/generated/ent/creatorprogrammember"
	creatorsmigrations "nantty/modules/creators/src/migrations"
)

func TestCreatorStandingReplayUsesCanonicalStatusAndTimestamp(t *testing.T) {
	h := startCreatorsHarness(t)
	ctx := context.Background()
	container := h.module.Container
	client := container.Client(container.Resources.Database)
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for _, status := range []creatorprogrammember.Status{creatorprogrammember.StatusApproved, creatorprogrammember.StatusSuspended} {
		if err := client.CreatorProgramMember.Create().SetUserID(string(status)).SetTierID("starter").
			SetStatus(status).SetUpdatedAt(at).Exec(ctx); err != nil {
			t.Fatal(err)
		}
	}
	migration, err := creatorsmigrations.Files.ReadFile("20261221140000_replay_creator_standing.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := h.database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	schema := pgx.Identifier{container.Settings.Money.DatabaseSchema}.Sanitize()
	if _, err := tx.ExecContext(ctx, "SET LOCAL search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"approved", "suspended"} {
		var count int
		err := tx.QueryRowContext(ctx, `SELECT count(*) FROM outbox_events
			WHERE event_type = 'creator.standingChanged' AND subject = $1
			AND payload->>'id' = id::text AND payload->>'source' = 'nantty.creators'
			AND payload->'data'->>'status' = $1 AND (payload->>'occurredAt')::timestamptz = $2`, status, at).Scan(&count)
		if err != nil || count != 1 {
			t.Fatalf("replay %s: count=%d err=%v", status, count, err)
		}
	}
}
