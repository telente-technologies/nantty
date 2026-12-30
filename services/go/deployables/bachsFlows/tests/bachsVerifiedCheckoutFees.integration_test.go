package bachsflows

import (
	"context"
	"testing"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/payments/src/generated/ent/paymentintent"
)

func TestBachsCheckoutVerifiedFeesAllocateAcrossDirectAndEscrowGroups(t *testing.T) {
	for _, mixed := range []bool{false, true} {
		name := "direct only"
		if mixed {
			name = "mixed direct and escrow"
		}
		t.Run(name, func(t *testing.T) {
			harness := startFlowHarness(t)
			buyer, directSeller := harness.newUser("NG"), harness.newUser("NG")
			harness.verifyToLevelOne(directSeller)
			harness.markSellerBusinessVerified(directSeller)
			payables := harness.payablesFor(buyer, directSeller, 100_000, "NGN")
			payables[0].PaymentMode, payables[0].StoreVerified = "direct", true
			fee := int64(2_000)
			if mixed {
				escrowSeller := harness.newUser("NG")
				harness.verifyToLevelOne(escrowSeller)
				escrowPayable := harness.payablesFor(buyer, escrowSeller, 300_000, "NGN")[0]
				escrowPayable.CheckoutId = payables[0].CheckoutId
				payables = append(payables, escrowPayable)
				fee = 8_000
			}
			if err := harness.gateway.RegisterCheckoutPayables(context.Background(), payables); err != nil {
				t.Fatal(err)
			}
			placed := order{checkoutId: payables[0].CheckoutId, orderId: payables[0].OrderId}
			harness.initialize(buyer, &placed)
			harness.payByCard(placed, fee)
			harness.payByCard(placed, fee)
			intent, err := harness.paymentsClient().PaymentIntent.Query().Where(paymentintent.Reference(placed.reference)).Only(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if intent.ProviderFeeMinor != fee {
				t.Fatalf("persisted verified fee = %d, want %d", intent.ProviderFeeMinor, fee)
			}
			direct := harness.escrowFor(placed)
			if direct.PaymentMode != "direct" || direct.ProcessingFeeMinor != 2_000 || direct.SellerAmountMinor != 98_000 {
				t.Fatalf("direct seller must receive gross less verified fee, not the estimate: %+v", direct)
			}
			if got := harness.balance(ledgermodels.DirectSellerPayableAccount(directSeller, "NGN")); got != 98_000 {
				t.Fatalf("exact-once direct payable = %d, want 98000", got)
			}
			allocated := direct.ProcessingFeeMinor
			escrowFee := int64(0)
			if mixed {
				held := harness.escrowFor(order{orderId: payables[1].OrderId})
				escrowFee = held.ProcessingFeeMinor
				if escrowFee != 6_000 || held.SellerAmountMinor != held.AmountMinor-held.CommissionMinor-6_000 {
					t.Fatalf("escrow must bear its proportional fee, not a direct-group residual: %+v", held)
				}
				allocated += escrowFee
			}
			if allocated != fee {
				t.Fatalf("allocated verified fees = %d, want %d", allocated, fee)
			}
			if expense := harness.balance(ledgermodels.PaymentProcessingFeeExpenseAccount("NGN")); expense != escrowFee {
				t.Fatalf("processing expense after direct allocation = %d, want %d", expense, escrowFee)
			}
			if unapplied := harness.balance(ledgermodels.PaymentsAwaitingApplicationAccount("NGN")); unapplied != 0 {
				t.Fatalf("payment application must clear exactly once, remaining=%d", unapplied)
			}
			harness.AssertLedgerHealthy()
		})
	}
}
