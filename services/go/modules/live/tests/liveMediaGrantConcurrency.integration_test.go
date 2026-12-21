package live_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"nantty/modules/live/src/generated/ent/guestslot"
	"nantty/modules/live/src/generated/ent/livesession"
	"nantty/modules/live/src/services"
	"nantty/modules/live/src/types"
)

func TestMediaGrantWaitsForConcurrentStageRemoval(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	guest := harness.newUser("guest", "buyer")
	liveID := uuid.MustParse(harness.goLive(host, nil))
	harness.putOnStage(liveID.String(), host, guest)
	service := services.NewLiveService(harness.module.Container)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tx, err := service.Client.Tx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.LiveSession.Query().Where(livesession.ID(liveID)).ForUpdate().Only(ctx); err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	type outcome struct {
		grant types.MediaTokenView
		err   error
	}
	done := make(chan outcome, 1)
	go func() {
		close(started)
		grant, err := service.IssueMediaToken(ctx, types.Actor{UserId: guest.id}, liveID)
		done <- outcome{grant: grant, err: err}
	}()
	<-started
	select {
	case result := <-done:
		t.Fatalf("grant returned before the stage lock was released: %+v", result)
	case <-time.After(150 * time.Millisecond):
	}
	if err := tx.GuestSlot.Update().Where(guestslot.LiveID(liveID), guestslot.UserID(guest.id)).SetState(guestslot.StateRemoved).Exec(ctx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	select {
	case result := <-done:
		if result.err != nil || result.grant.CanPublish || result.grant.Role != "viewer" {
			t.Fatalf("removed guest must receive a viewer grant: %+v", result)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}
