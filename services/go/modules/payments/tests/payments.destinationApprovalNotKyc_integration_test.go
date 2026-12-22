package payments_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
)

func TestAnApprovedPayoutDestinationAloneDoesNotAuthorizeADirectPayout(t *testing.T) {
	skipIntegrationWhenShort(t)
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	gateway := harness.Payments.Application.Gateway
	seller := uuid.NewString()
	harness.OnboardConnectedAccount(seller, true)
	token := harness.Tokens.UserAccessToken(seller)
	link := func() int {
		return harness.Call(http.MethodPost, "/api/v1/payments/payout-onboarding/me/payout-destination-link", token, "", nil, harness.StepUpFor(token)).Status
	}
	if status := link(); status != http.StatusForbidden {
		t.Fatalf("a destination link needs Nantty verification first: %d", status)
	}
	early, err := gateway.FindConnectedAccountForUser(context.Background(), harness.Database, seller)
	if err != nil {
		t.Fatal(err)
	}
	harness.Bachs.AddPayoutDestination(early.ProviderAccountID, "USD", "Someone Else", "US_TEST", "123456789012", "approved", true)
	if response := harness.Call(http.MethodPost, "/api/v1/payments/payout-onboarding/me/payout-destinations/refresh", token, "", nil); response.Status != http.StatusForbidden {
		t.Fatalf("an approved destination must not be accepted before Nantty verification: %d %s", response.Status, response.Raw)
	}
	if err := prepareDirectPayout(harness, seller); err == nil {
		t.Fatal("an approved, usable destination is provider usability only and must not authorize a payout without Nantty identity verification")
	}
	if err := gateway.RecordSellerVerification(context.Background(), seller, uuid.NewString(), time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := harness.Database.Exec(`INSERT INTO "`+harness.UsersSchema+`".verification_cases (account_id, status, liveness_result, face_match_result) VALUES ($1, 'approved', 'passed', 'passed')`, seller); err != nil {
		t.Fatal(err)
	}
	if status := link(); status != http.StatusOK {
		t.Fatalf("verified seller link: %d", status)
	}
	account, err := gateway.FindConnectedAccountForUser(context.Background(), harness.Database, seller)
	if err != nil {
		t.Fatal(err)
	}
	harness.Bachs.AddPayoutDestination(account.ProviderAccountID, "USD", "Someone Else", "US_TEST", "123456789012", "approved", true)
	if response := harness.Call(http.MethodPost, "/api/v1/payments/payout-onboarding/me/payout-destinations/refresh", token, "", nil); response.Status != http.StatusOK || response.Body["status"] != "approved" {
		t.Fatalf("refresh payout destination: %d %s", response.Status, response.Raw)
	}
	if err := prepareDirectPayout(harness, seller); err != nil {
		t.Fatalf("a seller verified by Nantty with a usable destination is paid: %v", err)
	}
}
