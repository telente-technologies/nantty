package bachsflows

import (
	"context"
	"sync"
	"testing"
	"time"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/payments/src/generated/ent/reconciliationcase"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/interfaces"
)

func failedBachsWalletPayout(t *testing.T) (*flowHarness, string, string, int64) {
	t.Helper()
	harness := startFlowHarness(t)
	user, account := harness.fundedSellerWithPayoutAccount(500_000)
	requested := harness.withdraw(user, account, 200_000, "failed-wd-001", true)
	if requested.Status >= 300 {
		t.Fatalf("withdraw: %d %s", requested.Status, requested.Raw)
	}
	harness.wallet.Payouts.Withdrawals.RunPayoutBatch(context.Background(), 5)
	reference := requested.Body["reference"].(string)
	payout := harness.fake.TransferByReference(reference)
	if payout == nil || harness.fake.CollectionFor(reference) == nil {
		t.Fatal("the failed payout must have a collected wallet amount and a payout intent")
	}
	if !harness.fake.SetPayoutOutcome(reference, interfaces.OutcomeFailed) {
		t.Fatal("no payout found")
	}
	return harness, user, reference, payout.AmountMinor + payout.FeeMinor
}

func TestFailedBachsWalletPayoutReleasesHoldAfterVerifiedGrossCompensation(t *testing.T) {
	harness, user, reference, gross := failedBachsWalletPayout(t)
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
	compensation := harness.fake.TransferLeg(reference, "compensate")
	if compensation == nil || compensation.Status != "paid" || compensation.AmountMinor != gross {
		t.Fatalf("the provider must confirm gross compensation before releasing the hold: %+v, want %d", compensation, gross)
	}
	if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held != 0 {
		t.Fatalf("verified gross compensation must release the hold, reserved %d", held)
	}
}

func TestPendingBachsPayoutCompensationRetainsHoldAndResumesOnce(t *testing.T) {
	harness, user, reference, gross := failedBachsWalletPayout(t)
	harness.fake.SetNextTransferStatus("processing")
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
	compensation := harness.fake.TransferLeg(reference, "compensate")
	if compensation == nil || compensation.Status != "processing" || compensation.AmountMinor != gross {
		t.Fatalf("pending gross compensation must remain unresolved: %+v, want %d", compensation, gross)
	}
	before := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN"))
	if before <= 0 {
		t.Fatal("pending compensation must retain the withdrawal hold")
	}
	if !harness.fake.SetTransferOutcome(reference, "compensate", interfaces.OutcomeSucceeded) {
		t.Fatal("could not settle the pending compensation")
	}
	harness.advance(time.Hour)
	var group sync.WaitGroup
	for range 4 {
		group.Add(1)
		go func() {
			defer group.Done()
			harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
		}()
	}
	group.Wait()
	compensation = harness.fake.TransferLeg(reference, "compensate")
	if compensation == nil || compensation.Status != "paid" || compensation.AmountMinor != gross {
		t.Fatalf("competing resumptions must reconcile the same compensation leg: %+v", compensation)
	}
	if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held != 0 {
		t.Fatalf("verified compensation must release the hold once, reserved %d", held)
	}
}

func TestFailedBachsPayoutCompensationRetainsHold(t *testing.T) {
	harness, user, reference, gross := failedBachsWalletPayout(t)
	harness.fake.SetNextTransferStatus("failed")
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
	compensation := harness.fake.TransferLeg(reference, "compensate")
	if compensation == nil || compensation.Status != "failed" || compensation.AmountMinor != gross {
		t.Fatalf("failed gross compensation must be recorded: %+v, want %d", compensation, gross)
	}
	if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held <= 0 {
		t.Fatal("failed compensation must retain the withdrawal hold")
	}
	ctx := context.Background()
	cases := harness.paymentsClient().ReconciliationCase
	if _, err := cases.Delete().Where(reconciliationcase.Kind("bachsPayoutCompensationFailed")).Exec(ctx); err != nil {
		t.Fatal(err)
	}
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(ctx, time.Minute)
	count, err := cases.Query().Where(reconciliationcase.Kind("bachsPayoutCompensationFailed")).Count(ctx)
	if err != nil || count != 1 {
		t.Fatalf("recovered failed compensation must open a reconciliation case: count %d, error %v", count, err)
	}
	if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held <= 0 {
		t.Fatal("recovered failed compensation must retain the withdrawal hold")
	}
}

func TestLostBachsCompensationReplyReconcilesWithoutAnotherWrite(t *testing.T) {
	harness, user, reference, gross := failedBachsWalletPayout(t)
	harness.fake.LoseNextWriteReply(paymentstesting.FakeWriteTransfer)
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
	if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held <= 0 {
		t.Fatal("a lost compensation reply must retain the withdrawal hold")
	}
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
	compensation := harness.fake.TransferLeg(reference, "compensate")
	if compensation == nil || compensation.Status != "paid" || compensation.AmountMinor != gross {
		t.Fatalf("lost reply must reconcile the original gross compensation: %+v, want %d", compensation, gross)
	}
	count := 0
	for _, transfer := range harness.fake.Transfers {
		if transfer.Kind == "transfer" && transfer.Reference == reference && transfer.Leg == "compensate" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("lost compensation reply must not create another write, got %d", count)
	}
	if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held != 0 {
		t.Fatalf("verified compensation must release the hold, reserved %d", held)
	}
}
