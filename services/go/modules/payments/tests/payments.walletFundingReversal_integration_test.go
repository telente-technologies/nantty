package payments_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"nantty/modules/payments/src/generated/ent/walletfunding"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/modules/gateway/services"
)

func TestWalletFundingReversalIsRefusedExplicitlyAndKeepsTheDepositHeld(t *testing.T) {
	skipIntegrationWhenShort(t)
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	ctx := context.Background()
	userId := uuid.NewString()
	harness.OnboardConnectedAccount(userId, false)
	fundingReference := harness.DepositToWallet(userId, 50_000)
	gateway := harness.Payments.Application.Gateway
	if err := gateway.RejectWalletFunding(ctx, fundingReference, "provider reversal test"); !errors.Is(err, services.ErrFundingReversalNotSupported) {
		t.Fatalf("an unsupported reversal must be refused explicitly: %v", err)
	}
	client := harness.Payments.Application.Container.Client(harness.Database)
	funding := client.WalletFunding.Query().Where(walletfunding.ProviderReference(fundingReference)).OnlyX(ctx)
	if funding.Status != walletfunding.StatusHeld || funding.ReversedAt != nil {
		t.Fatalf("the deposit must stay held for review, never reversed without the provider: status=%s reversedAt=%v", funding.Status, funding.ReversedAt)
	}
	report, err := gateway.RunDailyWalletReconciliation(ctx)
	if err != nil || report.ReversalsApplied != 0 {
		t.Fatalf("reconciliation must not invent reversals: %+v %v", report, err)
	}
	harness.AssertLedgerHealthy()
}
