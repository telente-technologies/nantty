package bachsflows

import (
	"context"
	"testing"
	"time"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/interfaces"
)

func TestAmbiguousBachsCompensationIsNotReissuedWhenHistoryIsAbsent(t *testing.T) {
	harness, user, reference, gross := failedBachsWalletPayout(t)
	harness.fake.LoseNextWriteReply(paymentstesting.FakeWriteTransfer)
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
	writes := harness.fake.Calls("POST /transfers")
	harness.fake.SetTransferHistoryHidden(true)
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
	if got := harness.fake.Calls("POST /transfers"); got != writes {
		t.Fatalf("an ambiguous 5xx must not be reissued when history is absent: got %d writes, want %d", got, writes)
	}
	if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held <= 0 {
		t.Fatal("an unproven compensation must retain the hold")
	}
	harness.fake.SetTransferHistoryHidden(false)
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
	compensation := harness.fake.TransferLeg(reference, "compensate")
	if compensation == nil || compensation.AmountMinor != gross || compensation.Status != "paid" {
		t.Fatalf("the original gross compensation must be recovered: %+v", compensation)
	}
	if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held != 0 {
		t.Fatalf("verified compensation must release the hold, reserved %d", held)
	}
}

func TestKnownBachsCompensationIDRecoversWithoutHistory(t *testing.T) {
	harness, user, reference, _ := failedBachsWalletPayout(t)
	harness.fake.SetNextTransferStatus("processing")
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
	if !harness.fake.SetTransferOutcome(reference, "compensate", interfaces.OutcomeSucceeded) {
		t.Fatal("could not settle compensation")
	}
	harness.fake.SetTransferHistoryHidden(true)
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
	if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held != 0 {
		t.Fatalf("the saved provider ID must allow authoritative recovery, reserved %d", held)
	}
}

func TestUnknownCollectionRecoversAndCompensatesFailedPayout(t *testing.T) {
	harness := startFlowHarness(t)
	user, account := harness.fundedSellerWithPayoutAccount(500_000)
	requested := harness.withdraw(user, account, 200_000, "unknown-collect-01", true)
	if requested.Status >= 300 {
		t.Fatalf("withdraw: %d %s", requested.Status, requested.Raw)
	}
	reference := requested.Body["reference"].(string)
	harness.fake.LoseNextWriteReply(paymentstesting.FakeWriteTransfer)
	harness.wallet.Payouts.Withdrawals.RunPayoutBatch(context.Background(), 5)
	harness.fake.SetTransferHistoryHidden(true)
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
	if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held <= 0 {
		t.Fatal("an unknown collection must not release the internal hold")
	}
	if payout := harness.fake.TransferByReference(reference); payout != nil {
		t.Fatal("an unproven collection must not initiate a payout")
	}
	harness.fake.SetTransferHistoryHidden(false)
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
	payout := harness.fake.TransferByReference(reference)
	if payout == nil {
		t.Fatal("an authoritatively paid collection must resume the payout")
	}
	gross := payout.AmountMinor + payout.FeeMinor
	if !harness.fake.SetPayoutOutcome(reference, interfaces.OutcomeFailed) {
		t.Fatal("could not fail the payout")
	}
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
	compensation := harness.fake.TransferLeg(reference, "compensate")
	if compensation == nil || compensation.Status != "paid" || compensation.AmountMinor != gross {
		t.Fatalf("failed payout requires verified gross compensation: %+v, want %d", compensation, gross)
	}
	if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held != 0 {
		t.Fatalf("verified compensation must release the hold, reserved %d", held)
	}
}
