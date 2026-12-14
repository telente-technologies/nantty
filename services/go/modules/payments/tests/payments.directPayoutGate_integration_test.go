package payments_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"nantty/modules/ledger/src/databases"
	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/modules/gateway/models"
	"nantty/modules/payments/src/modules/gateway/services"
)

func prepareDirectPayout(harness *paymentstesting.MoneyHarness, sellerId string) error {
	return databases.RunInMoneyTransaction(context.Background(), harness.Database, func(ctx context.Context, transaction *sql.Tx) error {
		_, err := harness.Payments.Application.Gateway.PrepareDirectSellerPayoutInTransaction(ctx, transaction, models.SellerPayoutInstruction{
			Purpose: "direct_sale", SubjectId: uuid.NewString(), BeneficiaryUserId: sellerId, Reference: "dsp_" + strings.ReplaceAll(uuid.NewString(), "-", ""),
			AmountMinor: 9_000, FeeMinor: 100, Currency: "USD",
		})
		return err
	})
}

func TestADirectSalePayoutNeedsPayoutVerificationAConfirmedRecipientAndNoDebt(t *testing.T) {
	skipIntegrationWhenShort(t)
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	unverified := uuid.NewString()
	harness.SetCountry(unverified, "NG")
	gateway := harness.Payments.Application.Gateway
	if err := gateway.SavePayoutOnboardingIdentity(context.Background(), unverified, services.OnboardingIdentityInput{
		Role: "seller", LegalName: "Temitope Adeyemi", DateOfBirth: "1994-02-03", AddressLine1: "4 Allen Avenue", City: "Ikeja", State: "Lagos", IdType: "bvn", IdNumber: "22212345678",
	}); err != nil {
		t.Fatal(err)
	}
	if err := gateway.SavePayoutOnboardingBank(context.Background(), unverified, services.OnboardingBankInput{BankCode: "058", BankName: "Guaranty Trust Bank", AccountNumber: paymentstesting.TestBankAccountNumberFor(unverified)}); err != nil {
		t.Fatal(err)
	}
	if err := prepareDirectPayout(harness, unverified); err == nil {
		t.Fatal("a seller with an unconfirmed recipient and no payout verification must not be paid out directly")
	}
	verified := uuid.NewString()
	harness.OnboardConnectedAccount(verified, true)
	if err := gateway.RecordSellerVerification(context.Background(), verified, uuid.NewString(), time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := harness.Database.Exec(`INSERT INTO "`+harness.UsersSchema+`".verification_cases (account_id, status, liveness_result, face_match_result) VALUES ($1, 'approved', 'passed', 'passed')`, verified); err != nil {
		t.Fatal(err)
	}
	token := harness.Tokens.UserAccessToken(verified)
	if response := harness.Call(http.MethodPost, "/api/v1/payments/payout-onboarding/me/payout-destination-link", token, "", nil, harness.StepUpFor(token)); response.Status != http.StatusOK {
		t.Fatalf("create verified payout destination link: %d %s", response.Status, response.Raw)
	}
	account, err := gateway.FindConnectedAccountForUser(context.Background(), harness.Database, verified)
	if err != nil {
		t.Fatal(err)
	}
	destinationId := harness.Bachs.AddPayoutDestination(account.ProviderAccountID, "USD", "Temitope Adeyemi", "US_TEST", "123456789012", "approved", true)
	if response := harness.Call(http.MethodPost, "/api/v1/payments/payout-onboarding/me/payout-destinations/refresh", token, "", nil); response.Status != http.StatusOK || response.Body["status"] != "approved" {
		t.Fatalf("refresh verified payout destination %s: %d %s", destinationId, response.Status, response.Raw)
	}
	if err := prepareDirectPayout(harness, verified); err != nil {
		t.Fatalf("a verified seller with a confirmed recipient is paid: %v", err)
	}
	if err := databases.RunInMoneyTransaction(context.Background(), harness.Database, func(ctx context.Context, transaction *sql.Tx) error {
		_, err := harness.Ledger.PostBalancedJournalEntry(ctx, transaction, ledgermodels.JournalEntryRequest{Reference: "debt-" + verified, Kind: "test.debt", Lines: []ledgermodels.JournalLineRequest{
			{Account: ledgermodels.SellerDebtAccount(verified, "USD"), Direction: ledgermodels.Debit, AmountMinor: 500},
			{Account: ledgermodels.CreatorCoinPayoutExpenseAccount("USD"), Direction: ledgermodels.Credit, AmountMinor: 500},
		}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := prepareDirectPayout(harness, verified); !errors.Is(err, services.ErrDirectPayoutDebtOutstanding) {
		t.Fatalf("a seller who owes money is not paid out directly: %v", err)
	}
}
