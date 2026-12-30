package services

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/providerdispute"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/modules/gateway/models"
)

type disputeReader interface {
	ReadDispute(ctx context.Context, providerDisputeId string) (interfaces.ProviderDispute, error)
}

func (gateway *PaymentGateway) HandleProviderDisputeNotification(ctx context.Context, providerName string, notification interfaces.WebhookNotification) error {
	if notification.Dispute == nil || notification.Dispute.ProviderDisputeId == "" {
		return nil
	}
	dispute := *notification.Dispute
	if provider, found := gateway.Container.Providers[providerName]; found {
		if reader, readable := provider.(disputeReader); readable {
			confirmed, err := reader.ReadDispute(ctx, dispute.ProviderDisputeId)
			if err != nil {
				return convertProviderError(err)
			}
			if confirmed.ProviderDisputeId != dispute.ProviderDisputeId {
				return nil
			}
			dispute = confirmed
		}
	}
	return gateway.recordProviderDispute(ctx, providerName, dispute)
}

func (gateway *PaymentGateway) recordProviderDispute(ctx context.Context, provider string, dispute interfaces.ProviderDispute) error {
	return databases.RunInMoneyTransaction(ctx, gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		client := gateway.Container.Client(transaction)
		existing, err := client.ProviderDispute.Query().Where(providerdispute.Provider(provider), providerdispute.ProviderDisputeID(dispute.ProviderDisputeId)).ForUpdate().Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return err
		}
		opened := existing == nil
		if !opened && existing.Status == dispute.Status {
			return nil
		}
		intent, err := findDisputedIntent(ctx, client, provider, dispute)
		if err != nil {
			return err
		}
		if opened {
			create := client.ProviderDispute.Create().SetProvider(provider).SetProviderDisputeID(dispute.ProviderDisputeId).
				SetProviderChargeID(dispute.ProviderChargeId).SetAmountMinor(dispute.AmountMinor).
				SetCurrency(dispute.Currency).SetStatus(dispute.Status).SetReason(truncate(dispute.Reason, 120)).
				SetNillableResponseDeadlineAt(dispute.ResponseDeadlineAt).SetCreatedAt(gateway.Container.Now())
			if intent != nil {
				create.SetPaymentIntentID(intent.ID)
			}
			if err := create.Exec(ctx); err != nil {
				return err
			}
		} else if err := existing.Update().SetStatus(dispute.Status).SetNillableResponseDeadlineAt(dispute.ResponseDeadlineAt).Exec(ctx); err != nil {
			return err
		}
		if intent == nil {
			return nil
		}
		now := gateway.Container.Now().UTC()
		notice := models.ProviderDisputeNotice{
			PaymentIntentId: intent.ID, Purpose: string(intent.Purpose), SubjectId: intent.SubjectID, BeneficiaryUserId: intent.BeneficiaryUserID,
			ProviderDisputeId: dispute.ProviderDisputeId, Status: dispute.Status, Reason: dispute.Reason, AmountMinor: dispute.AmountMinor,
			Currency: dispute.Currency, Opened: opened, OccurredAt: now,
		}
		if err := gateway.postChargebackWithholdingInTransaction(ctx, transaction, intent, dispute, opened); err != nil {
			return err
		}
		handler, found := gateway.disputeHandler(string(intent.Purpose))
		if found {
			if err := handler.HandleProviderDispute(ctx, transaction, notice); err != nil {
				return err
			}
		} else if err := gateway.writeOffUnrecoverableChargebackInTransaction(ctx, transaction, intent, dispute); err != nil {
			return err
		}
		return gateway.Container.Outbox.EnqueueInTransaction(ctx, transaction, "providerDispute."+dispute.Status, dispute.ProviderDisputeId, now, map[string]any{
			"providerDisputeId": dispute.ProviderDisputeId, "paymentIntentId": intent.ID.String(), "subjectId": intent.SubjectID, "status": dispute.Status,
			"amount": map[string]any{"amountMinor": dispute.AmountMinor, "currency": dispute.Currency},
		})
	})
}

func (gateway *PaymentGateway) PollOpenProviderDisputes(ctx context.Context) (int, error) {
	seen := 0
	var failures []error
	for _, name := range gateway.Container.ProviderNames() {
		provider, err := gateway.Container.Disputes(name)
		if err != nil {
			continue
		}
		polled, err := gateway.pollProviderDisputes(ctx, name, provider)
		seen += polled
		if err != nil {
			failures = append(failures, err)
		}
	}
	return seen, errors.Join(failures...)
}

func (gateway *PaymentGateway) pollProviderDisputes(ctx context.Context, name string, provider interfaces.DisputeProvider) (int, error) {
	disputes, err := provider.ListOpenDisputes(ctx)
	if err != nil {
		return 0, convertProviderError(err)
	}
	if resolvedLister, lists := provider.(interface {
		ListResolvedDisputes(ctx context.Context, since time.Time) ([]interfaces.ProviderDispute, error)
	}); lists {
		resolved, err := resolvedLister.ListResolvedDisputes(ctx, gateway.Container.Now().AddDate(0, 0, -30))
		if err != nil {
			return 0, convertProviderError(err)
		}
		disputes = append(disputes, resolved...)
	}
	seen := 0
	var failures []error
	for _, dispute := range disputes {
		seen++
		if err := gateway.recordProviderDispute(ctx, name, dispute); err != nil {
			failures = append(failures, err)
		}
	}
	return seen, errors.Join(failures...)
}

func (gateway *PaymentGateway) SubmitProviderDisputeEvidence(ctx context.Context, providerDisputeId string, evidence interfaces.DisputeEvidence) error {
	dispute, err := gateway.Container.Client(gateway.Container.Resources.Database).ProviderDispute.Query().Where(providerdispute.ProviderDisputeID(providerDisputeId)).Only(ctx)
	if ent.IsNotFound(err) {
		return ErrPaymentNotFound
	}
	if err != nil {
		return err
	}
	provider, err := gateway.Container.Disputes(dispute.Provider)
	if err != nil {
		return err
	}
	evidence.ProviderDisputeId = dispute.ProviderDisputeID
	return convertProviderError(provider.SubmitDisputeEvidence(ctx, evidence))
}
