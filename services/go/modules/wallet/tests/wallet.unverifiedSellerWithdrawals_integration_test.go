package wallet_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	moneytesting "nantty/modules/ledger/src/databases/moneyTesting"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	paymentmodels "nantty/modules/payments/src/modules/gateway/models"
)

func (harness *walletHarness) recordSale(sellerId string, amountMinor int64) {
	harness.T.Helper()
	orderId := uuid.NewString()
	if err := harness.Payments.Application.Gateway.RegisterCheckoutPayables(context.Background(), []paymentmodels.OrderPayable{{
		CheckoutId: uuid.NewString(), OrderId: orderId, OrderReference: "ZM-" + orderId[:5], BuyerUserId: uuid.NewString(), StoreId: "store-1",
		SellerUserId: sellerId, AmountMinor: amountMinor, Currency: "NGN", PaymentMode: "escrow",
	}}); err != nil {
		harness.T.Fatal(err)
	}
}

func TestUnverifiedSellersCannotWithdrawUntilBusinessVerificationPasses(t *testing.T) {
	harness := startWalletHarness(t, false)
	seller := uuid.NewString()
	token, accountId := harness.fundWithdrawableBalance(seller, 100_000)
	harness.recordSale(seller, 100_000)
	blocked := harness.withdraw(token, "unverified-withdraw-1", accountId, 50_000)
	if blocked.Status != http.StatusForbidden || blocked.Body["code"] != "SELLER_VERIFICATION_REQUIRED" {
		t.Fatalf("unverified seller withdrawal: %d %s", blocked.Status, blocked.Raw)
	}
	users := moneytesting.CreateEmptySchema(t, harness.Database, "users")
	harness.Payments.Application.Container.Settings.UsersSchema = users + "_missing"
	if failClosed := harness.withdraw(token, "unverified-withdraw-2", accountId, 50_000); failClosed.Status != http.StatusServiceUnavailable || failClosed.Body["code"] != "SELLER_VERIFICATION_UNAVAILABLE" {
		t.Fatalf("an unreadable verification status must refuse: %d %s", failClosed.Status, failClosed.Raw)
	}
	for _, statement := range []string{
		`CREATE TABLE ` + pgx.Identifier{users, "profile_checkmarks"}.Sanitize() + ` (profile_id uuid, account_id uuid, color text, status text)`,
		`CREATE TABLE ` + pgx.Identifier{users, "profiles"}.Sanitize() + ` (id uuid NOT NULL DEFAULT gen_random_uuid(), account_id uuid, kind text, country_code text)`,
		`CREATE TABLE ` + pgx.Identifier{users, "verification_cases"}.Sanitize() + ` (account_id uuid, status text, liveness_result text, face_match_result text)`,
	} {
		if _, err := harness.Database.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	paymentstesting.ApplyCountryRevisionMigration(t, harness.Database, users)
	harness.Payments.Application.Container.Settings.UsersSchema = users
	if _, err := harness.Database.Exec(`INSERT INTO `+pgx.Identifier{users, "profiles"}.Sanitize()+` (id, account_id, kind, country_code) SELECT id, account_id, kind, country_code FROM `+pgx.Identifier{harness.UsersSchema, "profiles"}.Sanitize()+` WHERE account_id = $1`, seller); err != nil {
		t.Fatal(err)
	}
	if _, err := harness.Database.Exec(`INSERT INTO `+pgx.Identifier{users, "profile_checkmarks"}.Sanitize()+` VALUES ($1, $2, 'gold', 'suspended')`, uuid.New(), seller); err != nil {
		t.Fatal(err)
	}
	if stillBlocked := harness.withdraw(token, "unverified-withdraw-3", accountId, 50_000); stillBlocked.Status != http.StatusForbidden {
		t.Fatalf("a suspended checkmark is not verification: %d", stillBlocked.Status)
	}
	if err := harness.Payments.Application.Gateway.RecordSellerVerification(context.Background(), seller, "evt-approved", time.Now()); err != nil {
		t.Fatal(err)
	}
	if allowed := harness.withdraw(token, "verified-withdraw-1", accountId, 50_000); allowed.Status != http.StatusCreated {
		t.Fatalf("verified seller withdrawal: %d %s", allowed.Status, allowed.Raw)
	}
	creator := uuid.NewString()
	if _, err := harness.Database.Exec(`INSERT INTO `+pgx.Identifier{users, "profiles"}.Sanitize()+` (account_id, kind, country_code) VALUES ($1, 'personal', 'NG')`, creator); err != nil {
		t.Fatal(err)
	}
	creatorToken, creatorAccount := harness.fundWithdrawableBalance(creator, 50_000)
	if creatorWithdrawal := harness.withdraw(creatorToken, "creator-withdraw-1", creatorAccount, 20_000); creatorWithdrawal.Status != http.StatusCreated {
		t.Fatalf("a non-seller must not need business verification: %d %s", creatorWithdrawal.Status, creatorWithdrawal.Raw)
	}
	harness.AssertLedgerHealthy()
}
