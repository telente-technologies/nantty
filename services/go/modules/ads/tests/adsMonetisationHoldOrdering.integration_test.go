package ads_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"nantty/modules/ads/src/services"
)

func TestMonetisationHoldRejectsStaleAndConcurrentReleases(t *testing.T) {
	h := startAdsAgainstFreshSchema(t)
	ctx := context.Background()
	holds := services.CreatorMonetisationHolds{Client: h.module.Container.Client, Now: h.clock.Now}
	at := h.clock.Now()
	var group sync.WaitGroup
	errs := make(chan error, 20)
	for i := 0; i < 20; i++ {
		group.Add(1)
		go func(i int) {
			defer group.Done()
			canMonetise := i%2 == 0
			when := at
			if canMonetise {
				when = at.Add(-time.Hour)
			}
			errs <- holds.Apply(ctx, "creator", canMonetise, when)
		}(i)
	}
	group.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := holds.Apply(ctx, "creator", true, at); err != nil {
		t.Fatal(err)
	}
	paused, err := holds.PausedCreators(ctx, []string{"creator"})
	if err != nil || !paused["creator"] {
		t.Fatalf("stale or equal-time release removed hold: %v %v", paused, err)
	}
	if err := holds.Apply(ctx, "creator", true, at.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	paused, err = holds.PausedCreators(ctx, []string{"creator"})
	if err != nil || paused["creator"] {
		t.Fatalf("newer release did not remove hold: %v %v", paused, err)
	}
}
