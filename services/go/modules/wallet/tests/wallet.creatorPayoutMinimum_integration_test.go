package wallet_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/wallet/src/configs"
)

func TestScheduledCreatorPayoutRechecksCurrentCreatorProgramApproval(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: needs Postgres")
	}
	harness := startWalletHarness(t, true)
	creator := uuid.NewString()
	token := harness.Tokens.UserAccessToken(creator)
	harness.OnboardConnectedAccount(creator, false)
	harness.approveCreatorProgramMember(creator)
	harness.approveCreator(creator)
	harness.creditEarnedCoins(creator, 180)
	converted := harness.Call(http.MethodPost, "/api/v1/creators/earnings/convert", token, "convert-before-suspension", map[string]any{"coins": 180, "currency": "NGN", "expectedCashMinor": 180_000}, http.Header{"CloudFront-Viewer-Country": {"NG"}})
	if converted.Status != http.StatusCreated {
		t.Fatalf("approved member conversion: %d %s", converted.Status, converted.Raw)
	}
	harness.suspendCreator(creator)
	staff := harness.Tokens.StaffTokens(uuid.NewString(), "money.withdrawals.process")
	run := harness.Call(http.MethodPost, "/api/v1/admin/payouts/run", staff.AccessToken, "", nil, staff.StepUp())
	if run.Status != http.StatusOK || run.Body["creatorTransfers"].(float64) != 0 {
		t.Fatalf("suspended creator payout should not be queued: %d %s", run.Status, run.Raw)
	}
	if payable := harness.balance(ledgermodels.CreatorEarningsPayableAccount(creator, "NGN")); payable != 180_000 {
		t.Fatalf("suspended creator payable changed: %d", payable)
	}
	harness.approveCreator(creator)
	run = harness.Call(http.MethodPost, "/api/v1/admin/payouts/run", staff.AccessToken, "", nil, staff.StepUp())
	if run.Status != http.StatusOK || run.Body["creatorTransfers"].(float64) != 1 {
		t.Fatalf("reapproved creator payout should be queued: %d %s", run.Status, run.Raw)
	}
}

func TestCreatorPayoutCarriesBalanceUntilNairaMinimum(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: needs Postgres")
	}
	harness := startWalletHarness(t, true, func(settings *configs.WalletSettings) {
		settings.CreatorTransferMinimum = map[string]int64{"NGN": 2_000_000}
	})
	creator := uuid.NewString()
	harness.OnboardConnectedAccount(creator, false)
	harness.approveCreatorProgramMember(creator)
	harness.approveCreator(creator)
	credit := func(reference string, amount int64) {
		harness.post(ledgermodels.JournalEntryRequest{Reference: reference, Kind: "test.creatorEarnings", Lines: []ledgermodels.JournalLineRequest{
			{Account: ledgermodels.CreatorCoinPayoutExpenseAccount("NGN"), Direction: ledgermodels.Debit, AmountMinor: amount},
			{Account: ledgermodels.CreatorEarningsPayableAccount(creator, "NGN"), Direction: ledgermodels.Credit, AmountMinor: amount},
		}})
	}
	credit("creator-minimum-before-"+creator, 1_999_999)
	report := harness.wallet.Payouts.Creators.TransferCreatorEarningsToConnectedAccounts(context.Background(), "below-minimum")
	if report.Transferred != 0 || harness.balance(ledgermodels.CreatorEarningsPayableAccount(creator, "NGN")) != 1_999_999 {
		t.Fatalf("below-minimum earnings must remain payable: %+v", report)
	}
	credit("creator-minimum-remainder-"+creator, 1)
	report = harness.wallet.Payouts.Creators.TransferCreatorEarningsToConnectedAccounts(context.Background(), "at-minimum")
	if report.Transferred != 1 {
		t.Fatalf("earnings at the minimum should be queued: %+v", report)
	}
}
