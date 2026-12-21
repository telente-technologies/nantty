package live_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	liveerrors "nantty/modules/live/src/errors"
	"nantty/modules/live/src/services"
)

func TestConcurrentHostHealthEventsKeepLatestRestriction(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	service := services.NewLiveService(harness.module.Container)
	now := time.Now().UTC()
	var group sync.WaitGroup
	for i := 0; i < 20; i++ {
		group.Add(1)
		go func(i int) {
			defer group.Done()
			if err := service.ApplyHostAccountHealth(context.Background(), host.id.String(), i != 19, now.Add(time.Duration(i)*time.Second)); err != nil {
				t.Error(err)
			}
		}(i)
	}
	group.Wait()
	if err := service.EnsureHostCanGoLive(context.Background(), host.id.String()); !errors.Is(err, liveerrors.LiveRestricted) {
		t.Fatalf("latest restriction must win: %v", err)
	}
	if err := service.ApplyHostAccountHealth(context.Background(), host.id.String(), true, now.Add(19*time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := service.EnsureHostCanGoLive(context.Background(), host.id.String()); !errors.Is(err, liveerrors.LiveRestricted) {
		t.Fatalf("duplicate timestamp must not override restriction: %v", err)
	}

	other := harness.newUser("other", "creator")
	if err := service.ApplyHostAccountHealth(context.Background(), other.id.String(), true, now); err != nil {
		t.Fatal(err)
	}
	if err := service.ApplyHostAccountHealth(context.Background(), other.id.String(), false, now); err != nil {
		t.Fatal(err)
	}
	if err := service.EnsureHostCanGoLive(context.Background(), other.id.String()); !errors.Is(err, liveerrors.LiveRestricted) {
		t.Fatalf("restriction must win conflicting simultaneous events: %v", err)
	}
}
