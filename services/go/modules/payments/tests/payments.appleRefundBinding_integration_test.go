package payments_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"

	"nantty/modules/payments/src/generated/ent/storepurchase"
	"nantty/modules/payments/src/generated/ent/webhookevent"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/modules/gateway/models"
	paymentservices "nantty/modules/payments/src/modules/gateway/services"
)

type appleRefundBindingHandler struct {
	calls []models.RefundedStorePurchase
}

func (handler *appleRefundBindingHandler) HandleStorePurchaseRefunded(_ context.Context, _ *sql.Tx, purchase models.RefundedStorePurchase) error {
	handler.calls = append(handler.calls, purchase)
	return nil
}

func TestAppleRefundRequiresExactPurchaseBinding(t *testing.T) {
	skipIntegrationWhenShort(t)
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	gateway := harness.Payments.Application.Gateway
	client := harness.Payments.Application.Container.Client(harness.Database)
	ctx := context.Background()
	handler := &appleRefundBindingHandler{}
	purpose := "test_apple_binding"
	gateway.RegisterStoreRefundHandler(purpose, handler)

	original := uuid.NewString()
	product := "com.nantty.app.coins.tier3"
	transaction := uuid.NewString()
	otherTransaction := uuid.NewString()
	create := func(transactionID string) {
		t.Helper()
		_, err := client.StorePurchase.Create().
			SetStore(storepurchase.StoreAppleIap).SetStoreTransactionID(transactionID).
			SetOriginalTransactionID(original).SetProductID(product).
			SetUserID(uuid.NewString()).SetPurpose(purpose).SetSubjectID(uuid.NewString()).
			SetPriceMinor(999).SetCurrency("USD").SetStoreFeeMinor(300).SetEnvironment("Sandbox").Save(ctx)
		if err != nil {
			t.Fatal(err)
		}
	}
	create(transaction)
	create(otherTransaction)

	cases := []struct {
		name, transaction, product, original string
	}{
		{"wrong product", transaction, "different-product", original},
		{"wrong environment", transaction, product, original},
		{"missing environment", transaction, product, original},
		{"missing product", transaction, "", original},
		{"wrong original", transaction, product, "different-original"},
		{"missing original", transaction, product, ""},
		{"unknown transaction with matching original", uuid.NewString(), product, original},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			notificationID := uuid.NewString()
			notice := interfaces.StoreRefundNotification{
				Environment: "Sandbox", NotificationId: notificationID, StoreTransactionId: test.transaction,
				ProductId: test.product, OriginalTransactionId: test.original,
			}
			if test.name == "wrong environment" {
				notice.Environment = "Production"
			}
			if test.name == "missing environment" {
				notice.Environment = ""
			}
			err := gateway.ApplyVerifiedStoreRefund(ctx, "apple_iap", notice)
			if !errors.Is(err, paymentservices.ErrStoreReceiptInvalid) {
				t.Fatalf("expected invalid receipt, got %v", err)
			}
			for _, id := range []string{transaction, otherTransaction} {
				purchase, err := client.StorePurchase.Query().Where(storepurchase.StoreTransactionID(id)).Only(ctx)
				if err != nil {
					t.Fatal(err)
				}
				if purchase.Status != storepurchase.StatusVerified || purchase.RefundedAt != nil {
					t.Fatalf("rejected refund changed purchase: %+v", purchase)
				}
			}
			count, err := client.WebhookEvent.Query().Where(webhookevent.Provider("apple_iap"), webhookevent.EventKey("refund:"+notificationID)).Count(ctx)
			if err != nil || count != 0 {
				t.Fatalf("rejected claim must roll back: count=%d err=%v", count, err)
			}
			if len(handler.calls) != 0 {
				t.Fatal("rejected refund invoked handler")
			}
		})
	}

	notification := interfaces.StoreRefundNotification{
		Environment: "Sandbox", NotificationId: uuid.NewString(), StoreTransactionId: transaction,
		ProductId: product, OriginalTransactionId: original,
	}
	for range 2 {
		if err := gateway.ApplyVerifiedStoreRefund(ctx, "apple_iap", notification); err != nil {
			t.Fatal(err)
		}
	}
	if len(handler.calls) != 1 || handler.calls[0].StoreTransactionId != transaction {
		t.Fatalf("expected one exact refund, got %+v", handler.calls)
	}
	for _, id := range []string{transaction, otherTransaction} {
		purchase, err := client.StorePurchase.Query().Where(storepurchase.StoreTransactionID(id)).Only(ctx)
		if err != nil {
			t.Fatal(err)
		}
		want := storepurchase.StatusVerified
		if id == transaction {
			want = storepurchase.StatusRefunded
		}
		if purchase.Status != want {
			t.Fatalf("transaction %s: got %s want %s", id, purchase.Status, want)
		}
	}
}
