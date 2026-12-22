package ads_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"nantty/modules/ads/src/services"
)

func TestCreatorMonetisationHoldIgnoresStaleAndEqualPermissiveEvents(t *testing.T) {
	h := startAdsAgainstFreshSchema(t)
	ctx := context.Background()
	holds := services.CreatorMonetisationHolds{Client: h.module.Container.Client, Now: h.clock.Now}
	id := uuid.NewString()
	at := h.clock.Now()
	if err := holds.Apply(ctx, id, false, at); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, stamp := range []time.Time{at, at.Add(-time.Minute)} {
		wg.Add(1)
		go func(stamp time.Time) {
			defer wg.Done()
			errs <- holds.Apply(ctx, id, true, stamp)
		}(stamp)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	paused, err := holds.PausedCreators(ctx, []string{id})
	if err != nil || !paused[id] {
		t.Fatalf("restriction lost: %v %v", paused, err)
	}
	if err := holds.Apply(ctx, id, true, at.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	paused, err = holds.PausedCreators(ctx, []string{id})
	if err != nil || paused[id] {
		t.Fatalf("newer restoration ignored: %v %v", paused, err)
	}
}
