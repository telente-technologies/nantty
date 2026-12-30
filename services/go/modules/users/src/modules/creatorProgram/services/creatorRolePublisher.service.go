package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"nantty/modules/users/src/container"
	"nantty/modules/users/src/generated/ent/profile"
	creatorevents "nantty/modules/users/src/modules/creatorProgram/events"
	platformevents "nantty/platform/events"
)

type CreatorRolePublisher struct {
	Next       platformevents.DomainEventPublisher
	IsApproved func(context.Context, uuid.UUID) (bool, error)
	Grant      func(context.Context, uuid.UUID) error
}

func NewCreatorRolePublisher(c *container.Container, next platformevents.DomainEventPublisher) CreatorRolePublisher {
	return CreatorRolePublisher{
		Next: next,
		IsApproved: func(ctx context.Context, accountID uuid.UUID) (bool, error) {
			return c.Client.Profile.Query().Where(profile.AccountID(accountID), profile.CreatorStatusEQ(profile.CreatorStatusApproved)).Exist(ctx)
		},
		Grant: GrantCreatorRoleToAccount,
	}
}

func (publisher CreatorRolePublisher) PublishDomainEvents(ctx context.Context, events []platformevents.OutboxEvent) error {
	for _, event := range events {
		if event.EventType != creatorevents.CreatorApplicationDecidedType {
			continue
		}
		var envelope platformevents.EventEnvelope
		var decision creatorevents.DecidedData
		if err := json.Unmarshal(event.Payload, &envelope); err != nil {
			return fmt.Errorf("decode creator decision envelope: %w", err)
		}
		if err := json.Unmarshal(envelope.Data, &decision); err != nil {
			return fmt.Errorf("decode creator decision: %w", err)
		}
		if decision.Status != "approved" {
			continue
		}
		accountID, err := uuid.Parse(decision.AccountId)
		if err != nil || envelope.Subject != decision.AccountId || event.Subject != decision.AccountId {
			return fmt.Errorf("invalid creator decision account")
		}
		approved, err := publisher.IsApproved(ctx, accountID)
		if err != nil {
			return fmt.Errorf("check current creator approval: %w", err)
		}
		if approved {
			if err := publisher.Grant(ctx, accountID); err != nil {
				return fmt.Errorf("grant committed creator role: %w", err)
			}
		}
	}
	return publisher.Next.PublishDomainEvents(ctx, events)
}
