package wallet_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
)

func TestCreatorEarningsCarryForwardAfterPeriodTransfer(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: needs Postgres")
	}
	harness := startWalletHarness(t, true)
	creator := uuid.NewString()
	harness.approveCreator(creator)
	token := harness.Tokens.UserAccessToken(creator)
	harness.OnboardConnectedAccount(creator, false)
	harness.approveCreatorProgramMember(creator)
	convert := func(key string, coins int64) {
		harness.post(ledgermodels.JournalEntryRequest{Reference: "seed-earned-" + key, Kind: "test.giftEarnings", Lines: []ledgermodels.JournalLineRequest{
			{Account: ledgermodels.CoinsInCirculationAccount(), Direction: ledgermodels.Debit, AmountMinor: coins},
			{Account: ledgermodels.CreatorEarnedCoinsAccount(creator), Direction: ledgermodels.Credit, AmountMinor: coins},
		}})
		converted := harness.Call(http.MethodPost, "/api/v1/creators/earnings/convert", token, key, map[string]any{"coins": coins, "currency": "NGN", "expectedCashMinor": coins * 1_000}, http.Header{"CloudFront-Viewer-Country": {"NG"}})
		if converted.Status != http.StatusCreated {
			t.Fatalf("convert: %d %s", converted.Status, converted.Raw)
		}
	}
	ctx := context.Background()
	creators := harness.wallet.Payouts.Creators
	convert("same-day-1", 180)
	if report := creators.TransferCreatorEarningsToConnectedAccounts(ctx, "2026-10-11"); report.Transferred != 1 {
		t.Fatalf("first run: %+v", report)
	}
	creators.TransferCreatorEarningsToConnectedAccounts(ctx, "2026-10-11")
	harness.Flutterwave.FundMainBalance("NGN", 1_000_000)
	harness.RunMoneyWorkers()
	if moved := harness.Flutterwave.WalletBalance(harness.WalletRef(creator), "NGN"); moved != 180_000 {
		t.Fatalf("a repeated run must not move the same balance twice: wallet holds %d", moved)
	}
	convert("same-day-2", 120)
	if report := creators.TransferCreatorEarningsToConnectedAccounts(ctx, "same-day"); report.Transferred != 0 || report.Failed != 0 {
		t.Fatalf("new earnings must carry forward in the same period: %+v", report)
	}
	if payable := harness.balance(ledgermodels.CreatorEarningsPayableAccount(creator, "NGN")); payable != 120_000 {
		t.Fatalf("late earnings must remain payable: %d", payable)
	}
	configureCreatorPayoutTestScheduleAt(harness.wallet, "2020-01-02")
	if report := creators.TransferCreatorEarningsToConnectedAccounts(ctx, "changed-anchor"); report.Transferred != 0 || report.Failed != 0 {
		t.Fatalf("changing the anchor must not repeat a payout: %+v", report)
	}
	configureCreatorPayoutTestSchedule(harness.wallet)
	originalNow := creators.Container.Now
	creators.Container.Now = func() time.Time { return originalNow().AddDate(0, 0, 14) }
	defer func() { creators.Container.Now = originalNow }()
	if report := creators.TransferCreatorEarningsToConnectedAccounts(ctx, "next-period"); report.Transferred != 1 || report.Failed != 0 {
		t.Fatalf("next period must queue carried earnings: %+v", report)
	}
	harness.RunMoneyWorkers()
	if payable, available := harness.balance(ledgermodels.CreatorEarningsPayableAccount(creator, "NGN")), harness.balance(ledgermodels.WalletAvailableAccount(creator, "NGN")); payable != 0 || available != 300_000 {
		t.Fatalf("payable %d, available %d; want 0 and 300,000", payable, available)
	}
	harness.AssertLedgerHealthy()
}
