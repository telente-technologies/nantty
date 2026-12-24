package wallet_test

import (
	"context"
	"sync"
	"testing"
	"time"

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
	type transferReport struct{ transferred, skipped, failed int }
	reports := make(chan transferReport, 2)
	var group sync.WaitGroup
	for range 2 {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			report := harness.wallet.Payouts.Creators.TransferCreatorEarningsToConnectedAccounts(context.Background(), "concurrent")
			reports <- transferReport{report.Transferred, report.Skipped, report.Failed}
		}()
	}
	close(start)
	group.Wait()
	close(reports)
	var transferred, skipped, failed int
	for report := range reports {
		transferred += report.transferred
		skipped += report.skipped
		failed += report.failed
	}
	if transferred != 1 || skipped != 1 || failed != 0 {
		t.Fatalf("concurrent payout runs must enqueue exactly one payout and skip the other: transferred=%d skipped=%d failed=%d", transferred, skipped, failed)
	}
	payments := harness.wallet.Payouts.Creators.Container.Payments
	recent, err := payments.HasCreatorPayoutSince(context.Background(), harness.Database, creator, "NGN", time.Now().Add(-14*24*time.Hour))
	if err != nil || !recent {
		t.Fatalf("recent payout must remain claimed: recent=%v err=%v", recent, err)
	}
	otherCurrency, err := payments.HasCreatorPayoutSince(context.Background(), harness.Database, creator, "USD", time.Now().Add(-14*24*time.Hour))
	if err != nil || otherCurrency {
		t.Fatalf("payout claim must be currency scoped: recent=%v err=%v", otherCurrency, err)
	}
	if payable := harness.balance(ledgermodels.CreatorEarningsPayableAccount(creator, "NGN")); payable != 2_000_000 {
		t.Fatalf("queued earnings must remain payable until the movement succeeds: %d", payable)
	}
	if available := harness.balance(ledgermodels.WalletAvailableAccount(creator, "NGN")); available != 0 {
		t.Fatalf("queued earnings must not appear as completed wallet credit: %d", available)
	}
	harness.AssertLedgerHealthy()
}
