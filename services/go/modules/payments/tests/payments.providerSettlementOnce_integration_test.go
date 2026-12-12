package payments_test

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/google/uuid"

	"nantty/modules/payments/src/generated/ent/paymentintent"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
)

func TestConcurrentSettlementRunsMarkABachsPaymentSettledWithoutASecondCredit(t *testing.T) {
	skipIntegrationWhenShort(t)
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	token := harness.Tokens.UserAccessToken(uuid.NewString())
	reference := harness.Call(http.MethodPost, "/api/v1/payments/saved-cards/setups", token, "", map[string]any{"returnTo": "https://nantty.test/pay/return"}).Body["reference"].(string)
	harness.Bachs.CompleteCheckout(reference, 0, 0, "card")
	if completed := harness.Call(http.MethodPost, "/api/v1/payments/saved-cards/setups/"+reference+"/complete", token, "", map[string]any{}); completed.Status != http.StatusOK {
		t.Fatalf("complete: %d %s", completed.Status, completed.Raw)
	}
	var group sync.WaitGroup
	for range 4 {
		group.Add(1)
		go func() {
			defer group.Done()
			harness.Payments.Application.Gateway.ProcessProviderSettlements(context.Background(), nil)
		}()
	}
	group.Wait()
	harness.Payments.Application.Gateway.ProcessProviderSettlements(context.Background(), nil)
	var entries int
	if err := harness.Database.QueryRow(`SELECT count(*) FROM "`+harness.LedgerSchema+`".journal_entries WHERE reference = $1`, "settled:"+reference).Scan(&entries); err != nil {
		t.Fatal(err)
	}
	if entries != 0 {
		t.Fatalf("a bachs payment is booked into the available balance when it is collected, never again at settlement: %d", entries)
	}
	intent, err := harness.Payments.Application.Container.Client(harness.Database).PaymentIntent.Query().Where(paymentintent.Reference(reference)).Only(context.Background())
	if err != nil || intent.ProviderSettledAt == nil {
		t.Fatalf("a naira payment is settled once it is collected: %+v %v", intent, err)
	}
	harness.AssertLedgerHealthy()
}
