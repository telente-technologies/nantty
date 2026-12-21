package bachsflows

import (
	"context"
	"testing"
	"time"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/payments/src/generated/ent/providermoneyleg"
)

func TestPayoutCollectionClaimCannotBeCancelledBeforeSubmission(t *testing.T) {
	harness, user, reference, _ := failedBachsWalletPayout(t)
	ctx := context.Background()
	legs := harness.paymentsClient().ProviderMoneyLeg
	collection, err := legs.Query().Where(providermoneyleg.OperationType("payout"),
		providermoneyleg.OperationReference(reference), providermoneyleg.Leg("collect")).Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate a worker that owns the collection claim and has not submitted yet.
	if err := collection.Update().SetStatus(providermoneyleg.StatusProcessing).ClearSubmittedAt().Exec(ctx); err != nil {
		t.Fatal(err)
	}
	payout, err := legs.Query().Where(providermoneyleg.OperationType("payout"),
		providermoneyleg.OperationReference(reference), providermoneyleg.Leg("payout")).Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := payout.Update().SetStatus(providermoneyleg.StatusFailed).Exec(ctx); err != nil {
		t.Fatal(err)
	}
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(ctx, time.Minute)
	if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held <= 0 {
		t.Fatal("an active collection claim must retain the hold")
	}
	if harness.fake.TransferLeg(reference, "compensate") != nil {
		t.Fatal("an unresolved collection claim must not initiate compensation")
	}
}


func TestUnsubmittedPayoutCollectionIntentIsCancelledBeforeHoldRelease(t *testing.T) {
	harness, user, reference, _ := failedBachsWalletPayout(t)
	ctx := context.Background()
	legs := harness.paymentsClient().ProviderMoneyLeg
	collection, err := legs.Query().Where(providermoneyleg.OperationType("payout"),
		providermoneyleg.OperationReference(reference), providermoneyleg.Leg("collect")).Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Model a collection which has not been claimed or submitted.
	if err := collection.Update().SetStatus(providermoneyleg.StatusIntent).ClearSubmittedAt().Exec(ctx); err != nil {
		t.Fatal(err)
	}
	payout, err := legs.Query().Where(providermoneyleg.OperationType("payout"),
		providermoneyleg.OperationReference(reference), providermoneyleg.Leg("payout")).Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := payout.Update().SetStatus(providermoneyleg.StatusFailed).Exec(ctx); err != nil {
		t.Fatal(err)
	}
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(ctx, time.Minute)
	collection, err = legs.Get(ctx, collection.ID)
	if err != nil {
		t.Fatal(err)
	}
	if collection.Status != providermoneyleg.StatusFailed || collection.Outcome != "cancelled_before_submission" {
		t.Fatalf("expected a cancelled collection, got %+v", collection)
	}
	if held := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")); held != 0 {
		t.Fatalf("cancelled collection must release the hold, reserved %d", held)
	}
	if harness.fake.TransferLeg(reference, "compensate") != nil {
		t.Fatal("an unsubmitted collection must not be compensated")
	}
}
