package payments_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"nantty/modules/ledger/src/databases"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/modules/gateway/models"
	"nantty/modules/payments/src/modules/gateway/services"
)

func TestPayoutBindingRejectsCountryReversionsAndReplacedProfiles(t *testing.T) {
	for _, change := range []string{"country-reversion", "profile-replacement"} {
		t.Run(change, func(t *testing.T) {
			skipIntegrationWhenShort(t)
			harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
			userID := uuid.NewString()
			harness.OnboardConnectedAccount(userID, true)
			gateway := harness.Payments.Application.Gateway
			if err := gateway.RecordSellerVerification(context.Background(), userID, uuid.NewString(), time.Now()); err != nil {
				t.Fatal(err)
			}
			if _, err := harness.Database.Exec(`INSERT INTO "`+harness.UsersSchema+`".verification_cases (account_id, status, liveness_result, face_match_result) VALUES ($1, 'approved', 'passed', 'passed')`, userID); err != nil {
				t.Fatal(err)
			}
			token := harness.Tokens.UserAccessToken(userID)
			if response := harness.Call(http.MethodPost, "/api/v1/payments/payout-onboarding/me/payout-destination-link", token, "", nil, harness.StepUpFor(token)); response.Status != http.StatusOK {
				t.Fatalf("prepare payout account: %d %s", response.Status, response.Raw)
			}
			account, err := gateway.FindConnectedAccountForUser(context.Background(), harness.Database, userID)
			if err != nil {
				t.Fatal(err)
			}
			harness.Bachs.AddPayoutDestination(account.ProviderAccountID, "USD", "Temitope Adeyemi", "US_TEST", "123456789012", "approved", true)
			if _, err := gateway.RefreshPayoutDestinations(context.Background(), userID); err != nil {
				t.Fatal(err)
			}
			if err := gateway.RequireApprovedPayoutDestination(context.Background(), userID, "USD"); err != nil {
				t.Fatalf("unchanged verified binding must work: %v", err)
			}
			reference := "profile-binding-" + uuid.NewString()
			if err := databases.RunInMoneyTransaction(context.Background(), harness.Database, func(ctx context.Context, tx *sql.Tx) error {
				_, err := gateway.PrepareDirectSellerPayoutInTransaction(ctx, tx, models.SellerPayoutInstruction{
					Purpose: "direct_sale", SubjectId: uuid.NewString(), BeneficiaryUserId: userID, Reference: reference, AmountMinor: 9_000, FeeMinor: 100, Currency: "USD",
				})
				return err
			}); err != nil {
				t.Fatal(err)
			}
			if change == "country-reversion" {
				for _, country := range []string{"GH", "NG"} {
					if _, err := harness.Database.Exec(`UPDATE "`+harness.UsersSchema+`".profiles SET country_code = $2 WHERE account_id = $1::uuid`, userID, country); err != nil {
						t.Fatal(err)
					}
				}
			} else if _, err := harness.Database.Exec(`UPDATE "`+harness.UsersSchema+`".profiles SET id = $2::uuid WHERE account_id = $1::uuid`, userID, uuid.NewString()); err != nil {
				t.Fatal(err)
			}
			if err := gateway.RequireApprovedPayoutDestination(context.Background(), userID, "USD"); !errors.Is(err, services.ErrVerificationRequired) {
				t.Fatalf("checkout accepted a stale payout binding: %v", err)
			}
			if err := prepareDirectPayout(harness, userID); !errors.Is(err, services.ErrVerificationRequired) {
				t.Fatalf("payout preparation accepted a stale binding: %v", err)
			}
			if _, err := gateway.SendPreparedSellerPayout(context.Background(), reference); !errors.Is(err, services.ErrVerificationRequired) {
				t.Fatalf("prepared payout dispatch accepted a stale binding: %v", err)
			}
			if _, err := gateway.RefreshPayoutDestinations(context.Background(), userID); !errors.Is(err, services.ErrVerificationRequired) {
				t.Fatalf("refresh must not silently rebind old verification: %v", err)
			}
		})
	}
}
