package bachsflows

import (
	"context"
	"testing"
	"time"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/payments/src/interfaces"
)

func TestFailedBachsWalletPayoutKeepsHoldUntilCompensated(t *testing.T) {
	harness := startFlowHarness(t)
	user, account := harness.fundedSellerWithPayoutAccount(500_000)
	requested := harness.withdraw(user, account, 200_000, "failed-wd-001", true)
	if requested.Status >= 300 {
		t.Fatalf("withdraw: %d %s", requested.Status, requested.Raw)
	}
	harness.wallet.Payouts.Withdrawals.RunPayoutBatch(context.Background(), 5)
	reference := requested.Body["reference"].(string)
	if !harness.fake.SetPayoutOutcome(reference, interfaces.OutcomeFailed) {
		t.Fatal("no payout found")
	}
	before := harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN"))
	harness.advance(time.Hour)
	harness.wallet.Payouts.Withdrawals.FinalizeProcessingWithdrawalsOlderThan(context.Background(), time.Minute)
	if before <= 0 || harness.balance(ledgermodels.WalletReservedPayoutAccount(user, "NGN")) != before {
		t.Fatal("failed payout released the hold before wallet compensation")
	}
}
