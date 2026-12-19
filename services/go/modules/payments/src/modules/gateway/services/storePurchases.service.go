package services

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/storepurchase"
	"nantty/modules/payments/src/generated/ent/webhookevent"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/modules/gateway/models"
	"nantty/platform/httpserver"
)

var ErrPartialStoreRefundNeedsReconciliation = httpserver.NewApiError(http.StatusServiceUnavailable, "PARTIAL_STORE_REFUND_REQUIRES_RECONCILIATION", "The store reported a partial refund. Coin balance changes are paused until the authoritative refunded quantity is reconciled.")

func (gateway *PaymentGateway) VerifyStoreReceipt(ctx context.Context, store string, receipt interfaces.StoreReceipt) (interfaces.VerifiedStorePurchase, error) {
	verifier, err := gateway.Container.StoreVerifier(store)
	if err != nil {
		return interfaces.VerifiedStorePurchase{}, err
	}
	verified, err := verifier.VerifyPurchaseReceipt(ctx, receipt)
	switch {
	case errors.Is(err, interfaces.ErrStoreVerificationNotConfigured):
		return verified, ErrStoreNotConfigured
	case errors.Is(err, interfaces.ErrStoreReceiptInvalid):
		return verified, ErrStoreReceiptInvalid
	case err != nil:
		return verified, convertProviderError(err)
	case verified.StoreTransactionId == "" || verified.ProductId != receipt.ProductId:
		return verified, ErrStoreReceiptInvalid
	}
	return verified, nil
}

func (gateway *PaymentGateway) StoreBillingConfigured(store string) bool {
	verifier, err := gateway.Container.StoreVerifier(store)
	if err != nil {
		return false
	}
	placeholder, isPlaceholder := verifier.(interface{ IsPlaceholder() bool })
	return !isPlaceholder || !placeholder.IsPlaceholder()
}

func (gateway *PaymentGateway) AcknowledgeStoreSubscription(ctx context.Context, store string, verified interfaces.VerifiedStorePurchase) error {
	if !verified.NeedsAcknowledgement {
		return nil
	}
	verifier, err := gateway.Container.StoreVerifier(store)
	if err != nil {
		return err
	}
	if acknowledger, canAcknowledge := verifier.(interfaces.StoreSubscriptionAcknowledger); canAcknowledge {
		return acknowledger.AcknowledgeSubscription(ctx, verified.ProductId, verified.OriginalTransactionId)
	}
	return nil
}

type RecordedStorePurchase struct {
	models.VerifiedStorePurchaseRecord
	SubjectId string
}

func (gateway *PaymentGateway) RecordVerifiedStorePurchaseInTransaction(ctx context.Context, transaction *sql.Tx, store, userId, purpose, subjectId string, verified interfaces.VerifiedStorePurchase) (RecordedStorePurchase, error) {
	verifier, err := gateway.Container.StoreVerifier(store)
	if err != nil {
		return RecordedStorePurchase{}, err
	}
	return gateway.RecordVerifiedStorePurchaseWithFeeInTransaction(ctx, transaction, store, userId, purpose, subjectId, verified, verifier.StoreFeeBasisPoints())
}

func (gateway *PaymentGateway) RecordVerifiedStorePurchaseWithFeeInTransaction(ctx context.Context, transaction *sql.Tx, store, userId, purpose, subjectId string, verified interfaces.VerifiedStorePurchase, feeBasisPoints int64) (RecordedStorePurchase, error) {
	if _, err := gateway.Container.StoreVerifier(store); err != nil {
		return RecordedStorePurchase{}, err
	}
	if verified.PriceMinor <= 0 || feeBasisPoints < 0 || feeBasisPoints >= 10_000 {
		return RecordedStorePurchase{}, interfaces.ErrStoreReceiptInvalid
	}
	quantity := verified.Quantity
	if quantity == 0 {
		quantity = 1
	}
	if quantity < 1 {
		return RecordedStorePurchase{}, interfaces.ErrStoreReceiptInvalid
	}
	client := gateway.Container.Client(transaction)
	existing, err := client.StorePurchase.Query().Where(storepurchase.StoreEQ(storepurchase.Store(store)), storepurchase.StoreTransactionID(verified.StoreTransactionId)).Only(ctx)
	if err == nil {
		if existing.UserID != userId {
			return RecordedStorePurchase{}, ErrStoreReceiptRedeemedByOther
		}
		record := convertStorePurchaseRecord(existing)
		record.Replayed = true
		return record, nil
	}
	if !ent.IsNotFound(err) {
		return RecordedStorePurchase{}, err
	}
	fee := StoreFeeRoundedUp(verified.PriceMinor, feeBasisPoints)
	created, err := client.StorePurchase.Create().
		SetStore(storepurchase.Store(store)).SetStoreTransactionID(verified.StoreTransactionId).SetOriginalTransactionID(verified.OriginalTransactionId).
		SetProductID(verified.ProductId).SetUserID(userId).SetPurpose(purpose).SetSubjectID(subjectId).
		SetPriceMinor(verified.PriceMinor).SetCurrency(verified.Currency).SetStoreFeeMinor(fee).SetEnvironment(verified.Environment).
		SetCreatedAt(gateway.Container.Now()).Save(ctx)
	if err != nil {
		return RecordedStorePurchase{}, err
	}
	refundStates := pgx.Identifier{gateway.Container.Settings.Money.DatabaseSchema, "store_purchase_refund_states"}.Sanitize()
	if _, err := transaction.ExecContext(ctx, `INSERT INTO `+refundStates+` (store_purchase_id, purchase_quantity, refunded_quantity, updated_at) VALUES ($1, $2, 0, $3)`, created.ID, quantity, gateway.Container.Now().UTC()); err != nil {
		return RecordedStorePurchase{}, err
	}
	return convertStorePurchaseRecord(created), nil
}

func StoreFeeRoundedUp(priceMinor, basisPoints int64) int64 {
	if priceMinor <= 0 || basisPoints <= 0 {
		return 0
	}
	if basisPoints >= 10_000 {
		return priceMinor
	}
	whole := (priceMinor / 10_000) * basisPoints
	partialProduct := (priceMinor % 10_000) * basisPoints
	partial := partialProduct / 10_000
	if partialProduct%10_000 != 0 {
		partial++
	}
	return whole + partial
}

func convertStorePurchaseRecord(purchase *ent.StorePurchase) RecordedStorePurchase {
	return RecordedStorePurchase{SubjectId: purchase.SubjectID, VerifiedStorePurchaseRecord: models.VerifiedStorePurchaseRecord{
		Store: string(purchase.Store), StoreTransactionId: purchase.StoreTransactionID, OriginalTransactionId: purchase.OriginalTransactionID,
		ProductId: purchase.ProductID, PriceMinor: purchase.PriceMinor, Currency: purchase.Currency, StoreFeeMinor: purchase.StoreFeeMinor, Environment: purchase.Environment,
	}}
}

func (gateway *PaymentGateway) HandleSignedStoreRefundNotification(ctx context.Context, store string, rawBody []byte, headers http.Header) error {
	verifier, err := gateway.Container.StoreVerifier(store)
	if err != nil {
		return err
	}
	notification, err := verifier.VerifySignedRefundNotification(ctx, rawBody, headers)
	if errors.Is(err, interfaces.ErrStoreVerificationNotConfigured) {
		return ErrStoreNotConfigured
	}
	if err != nil {
		return ErrInvalidWebhookSignature
	}
	if !notification.IsRefund() {
		return gateway.ApplyVerifiedStoreSubscriptionNotice(ctx, store, notification)
	}
	return gateway.ApplyVerifiedStoreRefund(ctx, store, notification)
}

func (gateway *PaymentGateway) ApplyVerifiedStoreSubscriptionNotice(ctx context.Context, store string, notification interfaces.StoreRefundNotification) error {
	return databases.RunInMoneyTransaction(ctx, gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		client := gateway.Container.Client(transaction)
		eventKey := string(notification.Kind) + ":" + notification.NotificationId
		claimed, err := gateway.claimWebhookEventInTransaction(ctx, client, store, eventKey, string(notification.Kind), notification.OriginalTransactionId, nil, nil)
		if err != nil || !claimed {
			return err
		}
		now := gateway.Container.Now().UTC()
		if err := client.WebhookEvent.Update().Where(webhookevent.Provider(store), webhookevent.EventKey(truncate(eventKey, 255))).SetProcessedAt(now).AddAttemptCount(1).Exec(ctx); err != nil {
			return err
		}
		return gateway.notifyStoreSubscriptionHandlers(ctx, transaction, models.StoreSubscriptionNotice{
			Store: store, Kind: string(notification.Kind), StoreTransactionId: notification.StoreTransactionId, OriginalTransactionId: notification.OriginalTransactionId,
			ProductId: notification.ProductId, ExpiresAt: notification.ExpiresAt, OccurredAt: now, AccountToken: notification.AccountToken, Transaction: notification.Transaction,
		})
	})
}
