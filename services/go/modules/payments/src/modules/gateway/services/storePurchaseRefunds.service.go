package services

import (
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/constants"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/storepurchase"
	"nantty/modules/payments/src/generated/ent/webhookevent"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/modules/gateway/models"
)

func (gateway *PaymentGateway) ApplyVerifiedStoreRefund(ctx context.Context, store string, notification interfaces.StoreRefundNotification) error {
	if store == "google_play" {
		if gateway.Container == nil {
			return ErrPartialStoreRefundNeedsReconciliation
		}
		if notification.RefundType != 1 && notification.RefundType != 2 {
			return interfaces.ErrStoreReceiptInvalid
		}
		verifier, err := gateway.Container.StoreVerifier(store)
		if err != nil {
			return err
		}
		client := gateway.Container.Client(gateway.Container.Resources.Database)
		purchase, err := client.StorePurchase.Query().Where(storepurchase.StoreEQ(storepurchase.Store(store)), storepurchase.StoreTransactionID(notification.StoreTransactionId)).Only(ctx)
		if err != nil {
			return err
		}
		if notification.OriginalTransactionId == "" || notification.OriginalTransactionId != purchase.OriginalTransactionID {
			return interfaces.ErrStoreReceiptInvalid
		}
		if purchase.Purpose == constants.PurposeCoinPurchase {
			reconciler, ok := verifier.(interfaces.StoreRefundReconciler)
			if !ok {
				return ErrPartialStoreRefundNeedsReconciliation
			}
			purchasedQuantity, refundedQuantity, err := reconciler.ReconcileRefundQuantity(ctx, purchase.ProductID, purchase.OriginalTransactionID, purchase.StoreTransactionID)
			if err != nil {
				return err
			}
			if purchasedQuantity < 1 || refundedQuantity < 0 || refundedQuantity > purchasedQuantity {
				return interfaces.ErrStoreReceiptInvalid
			}
			if refundedQuantity == 0 || (notification.RefundType == 1 && refundedQuantity != purchasedQuantity) {
				return ErrPartialStoreRefundNeedsReconciliation
			}
			notification.PurchasedQuantity = purchasedQuantity
			notification.RefundedQuantity = refundedQuantity
		} else {
			if notification.RefundType != 1 {
				return ErrPartialStoreRefundNeedsReconciliation
			}
			notification.PurchasedQuantity, notification.RefundedQuantity = 1, 1
		}
		notification.ProductId = purchase.ProductID
	}
	return databases.RunInMoneyTransaction(ctx, gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		client := gateway.Container.Client(transaction)
		claimed, err := gateway.claimWebhookEventInTransaction(ctx, client, store, "refund:"+notification.NotificationId, "refund", notification.StoreTransactionId, nil, nil)
		if err != nil || !claimed {
			return err
		}
		purchase, err := client.StorePurchase.Query().Where(storepurchase.StoreEQ(storepurchase.Store(store)), storepurchase.StoreTransactionID(notification.StoreTransactionId)).ForUpdate().Only(ctx)
		if ent.IsNotFound(err) && store == "apple_iap" && notification.OriginalTransactionId != "" && notification.ProductId != "" {
			// Resolve only an unambiguous purchase for the signed original ID and product.
			// Never select the latest renewal when several purchases share the original ID.
			purchase, err = client.StorePurchase.Query().Where(
				storepurchase.StoreEQ(storepurchase.Store(store)),
				storepurchase.OriginalTransactionID(notification.OriginalTransactionId),
				storepurchase.ProductID(notification.ProductId),
			).ForUpdate().Only(ctx)
		}
		if ent.IsNotFound(err) {
			return interfaces.ErrStoreReceiptInvalid
		}
		if err != nil {
			return err
		}
		if notification.ProductId != "" && notification.ProductId != purchase.ProductID {
			return interfaces.ErrStoreReceiptInvalid
		}
		if purchase.Status == storepurchase.StatusRefunded {
			return markStoreRefundWebhookProcessed(ctx, gateway, client, store, notification)
		}
		refundQuantity, previousRefundedQuantity := int64(1), int64(0)
		if store == "google_play" {
			if notification.ProductId != purchase.ProductID {
				return interfaces.ErrStoreReceiptInvalid
			}
			var stateQuantity, previousQuantity int64
			refundStates := pgx.Identifier{gateway.Container.Settings.Money.DatabaseSchema, "store_purchase_refund_states"}.Sanitize()
			if err := transaction.QueryRowContext(ctx, `SELECT purchase_quantity, refunded_quantity FROM `+refundStates+` WHERE store_purchase_id = $1 FOR UPDATE`, purchase.ID).Scan(&stateQuantity, &previousQuantity); err != nil {
				return err
			}
			if notification.PurchasedQuantity != 0 && stateQuantity != notification.PurchasedQuantity {
				// Purchases recorded before quantity support were credited and
				// backfilled as one unit. Reverse the recorded credit on a
				// verified full refund regardless of the store quantity.
				if stateQuantity == 1 && notification.RefundedQuantity == notification.PurchasedQuantity {
					notification.PurchasedQuantity = stateQuantity
					notification.RefundedQuantity = stateQuantity
				} else {
					return interfaces.ErrStoreReceiptInvalid
				}
			}
			refundQuantity, previousRefundedQuantity = notification.RefundedQuantity, previousQuantity
			if notification.RefundType == 1 {
				refundQuantity = stateQuantity
			} else if refundQuantity < 1 || refundQuantity > stateQuantity {
				return interfaces.ErrStoreReceiptInvalid
			}
			notification.PurchasedQuantity = stateQuantity
		}
		if err := markStoreRefundWebhookProcessed(ctx, gateway, client, store, notification); err != nil {
			return err
		}
		if store == "google_play" && refundQuantity < previousRefundedQuantity {
			return nil
		}
		if refundQuantity == previousRefundedQuantity {
			return nil
		}
		refundedAt := notification.RefundedAt
		if refundedAt.IsZero() {
			refundedAt = gateway.Container.Now().UTC()
		}
		handler, err := gateway.storeRefundHandler(purchase.Purpose)
		if err != nil {
			return err
		}
		refund := models.RefundedStorePurchase{
			Store: store, StoreTransactionId: purchase.StoreTransactionID, UserId: purchase.UserID, Purpose: purchase.Purpose,
			SubjectId: purchase.SubjectID, PriceMinor: purchase.PriceMinor, Currency: purchase.Currency, RefundedAt: refundedAt,
			PurchasedQuantity: notification.PurchasedQuantity, PreviousRefundedQuantity: previousRefundedQuantity, CumulativeRefundedQuantity: refundQuantity,
		}
		if store == "google_play" {
			quantityHandler, supportsQuantity := handler.(models.StoreQuantityRefundHandler)
			if supportsQuantity {
				if err := quantityHandler.HandleStorePurchaseQuantityRefunded(ctx, transaction, refund); err != nil {
					return err
				}
			} else if refundQuantity == notification.PurchasedQuantity {
				if err := handler.HandleStorePurchaseRefunded(ctx, transaction, refund); err != nil {
					return err
				}
			} else {
				return ErrPartialStoreRefundNeedsReconciliation
			}
			refundStates := pgx.Identifier{gateway.Container.Settings.Money.DatabaseSchema, "store_purchase_refund_states"}.Sanitize()
			if _, err := transaction.ExecContext(ctx, `UPDATE `+refundStates+` SET refunded_quantity = $2, updated_at = $3 WHERE store_purchase_id = $1`, purchase.ID, refundQuantity, refundedAt); err != nil {
				return err
			}
			if refundQuantity == notification.PurchasedQuantity {
				if err := purchase.Update().SetStatus(storepurchase.StatusRefunded).SetRefundedAt(refundedAt).Exec(ctx); err != nil {
					return err
				}
			}
		} else {
			if err := purchase.Update().SetStatus(storepurchase.StatusRefunded).SetRefundedAt(refundedAt).Exec(ctx); err != nil {
				return err
			}
			if err := handler.HandleStorePurchaseRefunded(ctx, transaction, refund); err != nil {
				return err
			}
		}
		if store == "google_play" && refundQuantity < notification.PurchasedQuantity {
			return nil
		}
		return gateway.Container.Outbox.EnqueueInTransaction(ctx, transaction, "storePurchase.refunded", purchase.ID.String(), refundedAt, map[string]any{
			"store": store, "storeTransactionId": purchase.StoreTransactionID, "userId": purchase.UserID, "purpose": purchase.Purpose, "subjectId": purchase.SubjectID,
		})
	})
}

func markStoreRefundWebhookProcessed(ctx context.Context, gateway *PaymentGateway, client *ent.Client, store string, notification interfaces.StoreRefundNotification) error {
	return client.WebhookEvent.Update().Where(webhookevent.Provider(store), webhookevent.EventKey(truncate("refund:"+notification.NotificationId, 255))).
		SetProcessedAt(gateway.Container.Now().UTC()).AddAttemptCount(1).Exec(ctx)
}
