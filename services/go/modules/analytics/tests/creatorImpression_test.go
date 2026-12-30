package analytics_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"nantty/modules/analytics/src/services"
	"nantty/modules/analytics/src/store"
	"nantty/modules/analytics/src/types"
	"nantty/platform/httpserver"
)

type observationStore struct {
	*store.MemoryStore
	events map[uuid.UUID]types.CreatorImpressionObservation
}

func (s *observationStore) InsertCreatorImpression(_ context.Context, event types.CreatorImpressionObservation) (bool, error) {
	if previous, exists := s.events[event.SourceEventID]; exists {
		if previous != event {
			return false, store.ErrImpressionConflict
		}
		return false, nil
	}
	s.events[event.SourceEventID] = event
	return true, nil
}

func TestCreatorImpressionValidationAndReplay(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	storage := &observationStore{MemoryStore: store.NewMemoryStore(), events: make(map[uuid.UUID]types.CreatorImpressionObservation)}
	service := services.Service{Store: storage, Now: func() time.Time { return now }}
	valid := types.CreatorImpressionObservation{SourceEventID: uuid.New(), CreatorAccountID: uuid.New(), ViewerAccountID: uuid.New(), PostID: uuid.New(), OccurredAt: now}
	for _, mutate := range []func(*types.CreatorImpressionObservation){
		func(e *types.CreatorImpressionObservation) { e.SourceEventID = uuid.Nil },
		func(e *types.CreatorImpressionObservation) { e.CreatorAccountID = uuid.Nil },
		func(e *types.CreatorImpressionObservation) { e.ViewerAccountID = uuid.Nil },
		func(e *types.CreatorImpressionObservation) { e.PostID = uuid.Nil },
		func(e *types.CreatorImpressionObservation) { e.ViewerAccountID = e.CreatorAccountID },
		func(e *types.CreatorImpressionObservation) { e.OccurredAt = time.Time{} },
		func(e *types.CreatorImpressionObservation) { e.OccurredAt = now.Add(time.Second) },
	} {
		invalid := valid
		mutate(&invalid)
		inserted, err := service.RecordCreatorImpression(context.Background(), invalid)
		if err == nil || inserted {
			t.Fatalf("invalid observation accepted: %+v", invalid)
		}
	}
	if len(storage.events) != 0 {
		t.Fatal("invalid observations persisted")
	}
	inserted, err := service.RecordCreatorImpression(context.Background(), valid)
	if err != nil || !inserted {
		t.Fatalf("insert = %v, %v", inserted, err)
	}
	inserted, err = service.RecordCreatorImpression(context.Background(), valid)
	if err != nil || inserted {
		t.Fatalf("replay = %v, %v", inserted, err)
	}
	conflict := valid
	conflict.PostID = uuid.New()
	_, err = service.RecordCreatorImpression(context.Background(), conflict)
	if !errors.Is(err, store.ErrImpressionConflict) {
		t.Fatalf("conflict = %v", err)
	}
	service.Store = store.NewMemoryStore()
	if _, err := service.RecordCreatorImpression(context.Background(), valid); err == nil {
		t.Fatal("storage without durable writer must fail closed")
	}
}

func TestCreatorImpressionTokenFailsClosed(t *testing.T) {
	for _, token := range []string{"", "wrong"} {
		handler := httpserver.RequireInternalToken(token)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			t.Fatal("unauthorized request reached handler")
		}))
		request := httptest.NewRequest(http.MethodPost, "/", nil)
		request.Header.Set("X-Internal-Token", "presented")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", response.Code)
		}
	}
}
