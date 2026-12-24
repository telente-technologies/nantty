package users_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	creatorevents "nantty/modules/users/src/modules/creatorProgram/events"
	creatorservices "nantty/modules/users/src/modules/creatorProgram/services"
	platformevents "nantty/platform/events"
)

func TestCreatorRolePublisherRetriesBeforePublishing(t *testing.T) {
	account := uuid.New()
	event, err := platformevents.BuildOutboxEventWithEnvelope(creatorevents.CreatorApplicationDecidedType, "nantty.users", account.String(), 1, time.Now(), creatorevents.DecidedData{AccountId: account.String(), Status: "approved"})
	if err != nil {
		t.Fatal(err)
	}
	next := &platformevents.RecordingPublisher{}
	fail := true
	grants := 0
	publisher := creatorservices.CreatorRolePublisher{
		Next: next,
		IsApproved: func(_ context.Context, id uuid.UUID) (bool, error) {
			if id != account {
				t.Fatalf("unexpected account %s", id)
			}
			return true, nil
		},
		Grant: func(context.Context, uuid.UUID) error {
			grants++
			if fail {
				return errors.New("identity unavailable")
			}
			return nil
		},
	}
	if err := publisher.PublishDomainEvents(context.Background(), []platformevents.OutboxEvent{event}); err == nil {
		t.Fatal("expected grant failure")
	}
	if len(next.PublishedEvents()) != 0 {
		t.Fatal("published before role grant")
	}
	fail = false
	if err := publisher.PublishDomainEvents(context.Background(), []platformevents.OutboxEvent{event}); err != nil {
		t.Fatal(err)
	}
	if grants != 2 || len(next.PublishedEvents()) != 1 {
		t.Fatal("retry did not grant and publish")
	}
}

func TestCreatorRolePublisherSkipsSupersededApproval(t *testing.T) {
	account := uuid.New().String()
	event, err := platformevents.BuildOutboxEventWithEnvelope(creatorevents.CreatorApplicationDecidedType, "nantty.users", account, 1, time.Now(), creatorevents.DecidedData{AccountId: account, Status: "approved"})
	if err != nil {
		t.Fatal(err)
	}
	next := &platformevents.RecordingPublisher{}
	publisher := creatorservices.CreatorRolePublisher{
		Next:       next,
		IsApproved: func(context.Context, uuid.UUID) (bool, error) { return false, nil },
		Grant:      func(context.Context, uuid.UUID) error { t.Fatal("granted superseded approval"); return nil },
	}
	if err := publisher.PublishDomainEvents(context.Background(), []platformevents.OutboxEvent{event}); err != nil {
		t.Fatal(err)
	}
	if len(next.PublishedEvents()) != 1 {
		t.Fatal("expected decision event")
	}
}
