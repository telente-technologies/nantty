package bachsflows

import (
	"context"
	"testing"
	"time"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/payments/src/generated/ent/payouttransfer"
	"nantty/modules/payments/src/generated/ent/providermoneyleg"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/interfaces"
)

func TestRejectedPayoutWithoutProviderIDResumesSavedCompensation(t *testing.T) {
	for _, mode := range []string{"pending", "lost-reply"} {
		t.Run(mode, func(t *testing.T) {
			harness, user, reference, gross := failedBachsWalletPayout(t)
			ctx := context.Background()
			if !harness.fake.RemoveFailedPayoutResource(reference) {
				t.Fatal("could not simulate a rejected POST with no provider payout resource")
			}
			payoutWrites := harness.fake.Calls("POST /payouts")
			payoutReads := harness.fake.Calls("GET /payouts")
			client := harness.paymentsClient()
			if err := client.PayoutTransfer.Update().Where(payouttransfer.Reference(reference)).SetProviderTransferCode("").Exec(ctx); err != nil {
				t.Fatal(err)
			}
			if err := client.ProviderMoneyLeg.Update().Where(providermoneyleg.OperationType("payout"), providermoneyleg.OperationReference(reference), providermoneyleg.Leg("payout")).
				SetStatus(providermoneyleg.StatusFailed).SetProviderID("").SetFailureReason("payout definitively rejected").Exec(ctx); err != nil {
				t.Fatal(err)
			}
			if mode == "pending" {
				harness.fake.SetNextTransferStatus("processing")
			} else {
				harness.fake.LoseNextWriteReply(paymentstesting.FakeWriteTransfer)
			}
			harness.advance(time.Hour)
			harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(ctx, time.Minute)
			if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held <= 0 {
				t.Fatal("unconfirmed compensation must retain the payout hold")
			}
			writes := harness.fake.Calls("POST /transfers")
			if mode == "pending" && !harness.fake.SetTransferOutcome(reference, "compensate", interfaces.OutcomeSucceeded) {
				t.Fatal("pending compensation was not created from the persisted payout failure")
			}
			for range 2 {
				harness.advance(time.Hour)
				harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(ctx, time.Minute)
			}
			compensation := harness.fake.TransferLeg(reference, "compensate")
			if compensation == nil || compensation.Status != "paid" || compensation.AmountMinor != gross {
				t.Fatalf("persisted failure must resume the original gross compensation: %+v", compensation)
			}
			if harness.fake.Calls("POST /transfers") != writes || harness.fake.Calls("POST /payouts") != payoutWrites {
				t.Fatal("recovery must neither duplicate compensation nor reissue the rejected payout")
			}
			if harness.fake.Calls("GET /payouts") != payoutReads {
				t.Fatal("a saved definitive payout failure must resume compensation before generic payout lookup")
			}
			if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held != 0 {
				t.Fatalf("verified compensation must release the hold exactly once: %d", held)
			}
			transfer, err := client.PayoutTransfer.Query().Where(payouttransfer.Reference(reference)).Only(ctx)
			if err != nil || transfer.Status != payouttransfer.StatusFailed {
				t.Fatalf("recovered rejected payout must be terminal: %+v %v", transfer, err)
			}
			harness.AssertLedgerHealthy()
		})
	}
}

func TestRejectedPayoutWithoutProviderIDRetainsHoldWhenCompensationFails(t *testing.T) {
	harness, user, reference, gross := failedBachsWalletPayout(t)
	ctx := context.Background()
	if !harness.fake.RemoveFailedPayoutResource(reference) {
		t.Fatal("could not remove the rejected provider payout")
	}
	client := harness.paymentsClient()
	if err := client.PayoutTransfer.Update().Where(payouttransfer.Reference(reference)).SetProviderTransferCode("").Exec(ctx); err != nil {
		t.Fatal(err)
	}
	if err := client.ProviderMoneyLeg.Update().Where(providermoneyleg.OperationType("payout"), providermoneyleg.OperationReference(reference), providermoneyleg.Leg("payout")).
		SetStatus(providermoneyleg.StatusFailed).SetProviderID("").SetFailureReason("payout definitively rejected").Exec(ctx); err != nil {
		t.Fatal(err)
	}
	payoutWrites := harness.fake.Calls("POST /payouts")
	harness.fake.SetNextTransferStatus("failed")
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(ctx, time.Minute)
	compensation := harness.fake.TransferLeg(reference, "compensate")
	if compensation == nil || compensation.AmountMinor != gross || compensation.Status != "failed" {
		t.Fatalf("expected the original gross compensation attempt to fail: %+v", compensation)
	}
	writes := harness.fake.Calls("POST /transfers")
	for range 2 {
		harness.advance(time.Hour)
		harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(ctx, time.Minute)
	}
	if harness.fake.Calls("POST /transfers") != writes || harness.fake.Calls("POST /payouts") != payoutWrites {
		t.Fatal("failed compensation must not create another transfer or payout")
	}
	if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held != gross {
		t.Fatalf("failed compensation must retain the original gross hold: %d, want %d", held, gross)
	}
	transfer, err := client.PayoutTransfer.Query().Where(payouttransfer.Reference(reference)).Only(ctx)
	if err != nil || transfer.Status != payouttransfer.StatusProcessing {
		t.Fatalf("unrecovered payout must remain processing for reconciliation: %+v %v", transfer, err)
	}
	harness.AssertLedgerHealthy()
}
