package bachsflows

import (
	"context"
	"net/http"
	"testing"
	"time"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/payments/src/interfaces"
)

const verifiedCollectionFeeMinor = 143

func TestGhanaDirectPayoutBooksOneMinorRoundingExpense(t *testing.T) {
	harness := startFlowHarness(t)
	buyer, seller := harness.newUser("GH"), harness.newUser("GH")
	harness.markIdentityVerified(seller)
	harness.markSellerBusinessVerified(seller)
	harness.verifyToLevelOne(seller)
	account, destination := harness.enrollApprovedUSDPayoutDestination(buyer, seller)
	placed := harness.registerOrder(buyer, seller, 10_244, "USD", "escrow")
	harness.initialize(buyer, &placed)
	harness.payByCard(placed, verifiedCollectionFeeMinor)
	if payable := harness.escrowFor(placed).SellerAmountMinor; payable != 10_101 {
		t.Fatalf("seller payable is %d, want 10101", payable)
	}
	harness.fake.FundMainBalance("USD", 20_000)
	harness.advance(73 * time.Hour)
	harness.settleCard("USD")
	if sent := harness.escrow.Application.Escrows.PayDirectSellersAfterSettlement(context.Background(), 10); sent != 1 {
		t.Fatalf("expected one payout, got %d", sent)
	}
	reference := harness.escrowFor(placed).DirectPayoutReference
	fundings, payouts := 0, 0
	for _, transfer := range harness.fake.Transfers {
		if transfer.Kind == "transfer" && transfer.Destination == account {
			fundings++
			if transfer.AmountMinor != 10_102 {
				t.Fatalf("funded %d, want actual gross 10102", transfer.AmountMinor)
			}
		}
		if transfer.Kind == "payout" && transfer.Reference == reference {
			payouts++
			if transfer.Source != account || transfer.DestinationId != destination || transfer.AmountMinor != 10_001 || transfer.FeeMinor != 101 {
				t.Fatalf("incorrect payout: %+v", transfer)
			}
		}
	}
	if fundings != 1 || payouts != 1 {
		t.Fatalf("funding %d, payouts %d", fundings, payouts)
	}
	if sent := harness.escrow.Application.Escrows.PayDirectSellersAfterSettlement(context.Background(), 10); sent != 0 {
		t.Fatalf("retry issued %d payouts", sent)
	}
	expenseBefore := harness.balance(ledgermodels.PaymentProcessingFeeExpenseAccount("USD"))
	if !harness.fake.SetPayoutOutcome(reference, interfaces.OutcomeSucceeded) {
		t.Fatal("payout not found")
	}
	body, headers := harness.fake.TransferWebhook(reference)
	if response := harness.deliver(body, headers); response.Status != http.StatusOK {
		t.Fatalf("payout webhook: %d %s", response.Status, response.Raw)
	}
	if payable := harness.balance(ledgermodels.DirectSellerPayableAccount(seller, "USD")); payable != 0 {
		t.Fatalf("remaining seller liability %d", payable)
	}
	if expense := harness.balance(ledgermodels.PaymentProcessingFeeExpenseAccount("USD")) - expenseBefore; expense != 1 {
		t.Fatalf("rounding expense %d, want 1", expense)
	}
	if balance := harness.fake.Accounts[account].Balances["USD"]; balance != 0 {
		t.Fatalf("connected account balance %d, want 0", balance)
	}
	harness.AssertLedgerHealthy()
}

func TestFailedConnectedUSDPayoutReturnsGrossBeforeReleasingLiability(t *testing.T) {
	harness := startFlowHarness(t)
	buyer, seller := harness.newUser("GH"), harness.newUser("GH")
	harness.markIdentityVerified(seller)
	harness.markSellerBusinessVerified(seller)
	harness.verifyToLevelOne(seller)
	account, _ := harness.enrollApprovedUSDPayoutDestination(buyer, seller)
	placed := harness.registerOrder(buyer, seller, 10_244, "USD", "escrow")
	harness.initialize(buyer, &placed)
	harness.payByCard(placed, verifiedCollectionFeeMinor)
	harness.fake.FundMainBalance("USD", 20_000)
	harness.advance(73 * time.Hour)
	harness.settleCard("USD")
	if sent := harness.escrow.Application.Escrows.PayDirectSellersAfterSettlement(context.Background(), 10); sent != 1 {
		t.Fatalf("expected one payout, got %d", sent)
	}
	reference := harness.escrowFor(placed).DirectPayoutReference
	if !harness.fake.SetPayoutOutcome(reference, interfaces.OutcomeFailed) {
		t.Fatal("payout not found")
	}
	harness.fake.SetNextTransferStatus("processing")
	status, err := harness.gateway.FinalizeTransferByReferenceWithProvider(context.Background(), reference)
	if err != nil || status.Status != "processing" {
		t.Fatalf("pending return must hold payout: %+v %v", status, err)
	}
	var returnRef, returnLeg string
	for _, transfer := range harness.fake.Transfers {
		if transfer.Kind == "transfer" && transfer.Source == account {
			returnRef, returnLeg = transfer.Reference, transfer.Leg
			if transfer.AmountMinor != 10_102 || transfer.Status != "processing" {
				t.Fatalf("return must cover pending gross: %+v", transfer)
			}
		}
	}
	if returnRef == "" {
		t.Fatal("missing connected account gross return")
	}
	if payable := harness.balance(ledgermodels.DirectSellerPayableAccount(seller, "USD")); payable != 10_101 {
		t.Fatalf("pending return changed seller liability: %d", payable)
	}
	if status, err := harness.gateway.FinalizeTransferByReferenceWithProvider(context.Background(), reference); err != nil || status.Status != "processing" {
		t.Fatalf("unverified return must stay pending: %+v %v", status, err)
	}
	returns := 0
	for _, transfer := range harness.fake.Transfers {
		if transfer.Kind == "transfer" && transfer.Source == account {
			returns++
		}
	}
	if returns != 1 {
		t.Fatalf("pending recovery issued %d return transfers", returns)
	}
	if !harness.fake.SetTransferOutcome(returnRef, returnLeg, interfaces.OutcomeSucceeded) {
		t.Fatal("return transfer not found")
	}
	status, err = harness.gateway.FinalizeTransferByReferenceWithProvider(context.Background(), reference)
	if err != nil || status.Status != "failed" {
		t.Fatalf("verified return should release failure: %+v %v", status, err)
	}
	if balance := harness.fake.Accounts[account].Balances["USD"]; balance != 0 {
		t.Fatalf("connected account balance after gross return %d", balance)
	}
	if balance := harness.fake.MainBalanceOf("USD"); balance != 30_244 {
		t.Fatalf("platform balance after gross return %d", balance)
	}
	if payable := harness.balance(ledgermodels.DirectSellerPayableAccount(seller, "USD")); payable != 10_101 {
		t.Fatalf("failed payout must not clear seller liability: %d", payable)
	}
	harness.AssertLedgerHealthy()
}
