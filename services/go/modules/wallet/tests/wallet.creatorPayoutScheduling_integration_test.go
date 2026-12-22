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
