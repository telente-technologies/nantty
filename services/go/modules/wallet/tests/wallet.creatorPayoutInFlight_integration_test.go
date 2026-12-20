package wallet_test

import (
	"context"
	"sync"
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
	start := make(chan struct{})
	reports := make(chan CreatorEarningsTransferReport, 2)
	var group sync.WaitGroup
	for range 2 {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			reports <- harness.wallet.Payouts.Creators.TransferCreatorEarningsToConnectedAccounts(context.Background(), "concurrent")
		}()
	}
	close(start)
	group.Wait()
	close(reports)
	var combined CreatorEarningsTransferReport
	for report := range reports {
		combined.Transferred += report.Transferred
		combined.Skipped += report.Skipped
		combined.Failed += report.Failed
	}
	if combined.Transferred != 1 || combined.Skipped != 1 || combined.Failed != 0 {
		t.Fatalf("concurrent payout runs must enqueue exactly one payout and skip the other: %+v", combined)
	}
	harness.AssertLedgerHealthy()
}
