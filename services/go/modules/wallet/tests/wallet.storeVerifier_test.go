package wallet_test

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"nantty/modules/payments/src/interfaces"
)

type fakeStoreVerifier struct {
	store              string
	accountTokens      *sync.Map
	purchaseQuantities *sync.Map
	refundQuantities   *sync.Map
}

type fakeStoreRefundState struct {
	OrderID   string
	Purchased int64
	Refunded  int64
}

func (verifier fakeStoreVerifier) Store() string              { return verifier.store }
func (verifier fakeStoreVerifier) StoreFeeBasisPoints() int64 { return 3000 }

func (verifier fakeStoreVerifier) VerifyPurchaseReceipt(_ context.Context, receipt interfaces.StoreReceipt) (interfaces.VerifiedStorePurchase, error) {
	if receipt.ReceiptData == "" {
		return interfaces.VerifiedStorePurchase{}, interfaces.ErrStoreReceiptInvalid
	}
	accountToken, _ := verifier.accountTokens.Load(receipt.ReceiptData)
	token, _ := accountToken.(string)
	quantity := int64(0)
	if verifier.purchaseQuantities != nil {
		if value, ok := verifier.purchaseQuantities.Load(receipt.ReceiptData); ok {
			quantity, _ = value.(int64)
		}
	}
	price := int64(999)
	if quantity > 0 {
		price *= quantity
	}
	verifier.accountTokens.Store("verified-apple:"+receipt.TransactionId, receipt)
	return interfaces.VerifiedStorePurchase{StoreTransactionId: receipt.TransactionId, OriginalTransactionId: receipt.ReceiptData, ProductId: receipt.ProductId, Quantity: quantity, PriceMinor: price, Currency: "USD", Environment: "sandbox", AccountToken: token}, nil
}

func (verifier fakeStoreVerifier) VerifySignedRefundNotification(_ context.Context, rawBody []byte, _ http.Header) (interfaces.StoreRefundNotification, error) {
	if original, ok := strings.CutPrefix(string(rawBody), "original:"); ok {
		return interfaces.StoreRefundNotification{NotificationId: "notification-" + string(rawBody), StoreTransactionId: "unrecorded-transaction", OriginalTransactionId: original, ProductId: "com.nantty.app.coins.tier3"}, nil
	}
	if parts := strings.Split(string(rawBody), "|"); len(parts) == 3 && parts[0] == "apple" {
		return interfaces.StoreRefundNotification{NotificationId: "notification-" + string(rawBody), StoreTransactionId: parts[1], OriginalTransactionId: parts[2], ProductId: "com.nantty.app.coins.tier3", Environment: "sandbox"}, nil
	}
	if verifier.store == "apple_iap" {
		if value, ok := verifier.accountTokens.Load("verified-apple:" + string(rawBody)); ok {
			receipt := value.(interfaces.StoreReceipt)
			return interfaces.StoreRefundNotification{NotificationId: "notification-" + string(rawBody), StoreTransactionId: receipt.TransactionId, OriginalTransactionId: receipt.ReceiptData, ProductId: receipt.ProductId, Environment: "sandbox"}, nil
		}
	}
	parts := strings.SplitN(string(rawBody), "|", 3)
	notificationID := "notification-" + string(rawBody)
	if len(parts) == 3 {
		notificationID = "notification-" + parts[2]
	}
	notification := interfaces.StoreRefundNotification{NotificationId: notificationID, StoreTransactionId: parts[0], RefundType: 1}
	if len(parts) >= 2 {
		refundType, err := strconv.Atoi(parts[1])
		if err != nil {
			return interfaces.StoreRefundNotification{}, interfaces.ErrMalformedWebhookPayload
		}
		notification.RefundType = refundType
	}
	return notification, nil
}

func (verifier fakeStoreVerifier) ReconcileRefundQuantity(_ context.Context, _ string, purchaseToken, orderID string) (int64, int64, error) {
	if verifier.refundQuantities == nil {
		return 0, 0, interfaces.ErrStoreVerificationNotConfigured
	}
	value, ok := verifier.refundQuantities.Load(purchaseToken)
	if !ok {
		return 0, 0, interfaces.ErrStoreReceiptInvalid
	}
	state := value.(fakeStoreRefundState)
	if state.OrderID != orderID || state.Purchased < 1 || state.Refunded < 0 || state.Refunded > state.Purchased {
		return 0, 0, interfaces.ErrStoreReceiptInvalid
	}
	return state.Purchased, state.Refunded, nil
}
