package wallet_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
)

func TestCreatorPayoutAlreadyInFlightIsReportedAsSkipped(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: needs Postgres")
	}
	harness := startWalletHarness(t, true)
	creator := uuid.NewString()
	harness.OnboardConnectedAccount(creator, false)
	harness.approveCreatorProgramMember(creator)
	harness.approveCreator(creator)
	harness.post(ledgermodels.JournalEntryRequest{Reference: "creator-inflight-" + creator, Kind: "test.creatorEarnings", Lines: []ledgermodels.JournalLineRequest{
		{Account: ledgermodels.CreatorCoinPayoutExpenseAccount("NGN"), Direction: ledgermodels.Debit, AmountMinor: 2_000_000},
		{Account: ledgermodels.CreatorEarningsPayableAccount(creator, "NGN"), Direction: ledgermodels.Credit, AmountMinor: 2_000_000},
	}})
	first := harness.wallet.Payouts.Creators.TransferCreatorEarningsToConnectedAccounts(context.Background(), "first")
	if first.Transferred != 1 || first.Failed != 0 {
		t.Fatalf("first payout should be queued: %+v", first)
	}
	retry := harness.wallet.Payouts.Creators.TransferCreatorEarningsToConnectedAccounts(context.Background(), "retry")
	if retry.Transferred != 0 || retry.Skipped != 1 || retry.Failed != 0 {
		t.Fatalf("in-flight payout must be skipped on retry: %+v", retry)
	}
	harness.AssertLedgerHealthy()
}
