package wallet_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
    ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/wallet/src/configs"
)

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
