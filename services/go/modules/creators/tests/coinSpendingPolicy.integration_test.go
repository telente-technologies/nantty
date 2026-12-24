package creators_test

import (
	"context"
	"database/sql"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"

	moneyv1 "nantty/contracts/gen/go/nantty/money/v1"
	"nantty/modules/creators/src/repositories"
	moneytesting "nantty/modules/ledger/src/databases/moneyTesting"
	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	walletmigrations "nantty/modules/wallet/src/migrations"
)

func createWalletRiskSchema(t *testing.T, database *sql.DB) string {
	t.Helper()
	return moneytesting.CreateFreshSchemaWithMigrations(t, database, "wallet", walletmigrations.Files)
}

func addCoinShortfall(t *testing.T, harness *creatorsHarness, userId string, coins int64) string {
	t.Helper()
	id := uuid.NewString()
	table := pgx.Identifier{harness.module.Container.Settings.WalletSchema, "wallet_risk_flags"}.Sanitize()
	if _, err := harness.database.Exec("INSERT INTO "+table+" (id, created_at, user_id, reason, coins_shortfall) VALUES ($1, now(), $2, 'test-shortfall', $3)", id, userId, coins); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestCoinShortfallStopsTipsWithoutConfiscatingBalanceOrBreakingReplay(t *testing.T) {
	sender, creator := uuid.NewString(), uuid.NewString()
	harness := startHttpHarness(t, repositories.StaticCreatorsDirectory{Owners: map[string]string{"post:p1": creator}})
	harness.makeCreator(creator, "top")
	harness.issueCoins(sender, 500)
	tip := func(key string) (int, map[string]any) {
		return harness.call(http.MethodPost, "/api/v1/tips", harness.tokens.UserAccessToken(sender), key, map[string]any{"targetType": "post", "targetId": "p1", "coins": 10})
	}
	addCoinShortfall(t, harness.creatorsHarness, sender, 0)
	if code, body := tip("tip-before-hold"); code != http.StatusCreated {
		t.Fatalf("zero-shortfall flag must not block a tip: %d %v", code, body)
	}
	flagId := addCoinShortfall(t, harness.creatorsHarness, sender, 5)
	if code, body := tip("tip-during-hold"); code != http.StatusForbidden || body["code"] != "COIN_SPENDING_RESTRICTED" {
		t.Fatalf("positive shortfall must block a tip: %d %v", code, body)
	}
	if balance := harness.balance(ledgermodels.UserSpendableCoinsAccount(sender)); balance != 490 {
		t.Fatalf("hold must not confiscate unrelated coins: %d", balance)
	}
	if code, body := tip("tip-before-hold"); code != http.StatusOK && code != http.StatusCreated {
		t.Fatalf("successful replay must remain successful: %d %v", code, body)
	}
	table := pgx.Identifier{harness.module.Container.Settings.WalletSchema, "wallet_risk_flags"}.Sanitize()
	if _, err := harness.database.Exec("UPDATE "+table+" SET resolved_at = now() WHERE id = $1", flagId); err != nil {
		t.Fatal(err)
	}
	if code, body := tip("tip-during-hold"); code != http.StatusCreated {
		t.Fatalf("a rejected request must be retryable after resolution: %d %v", code, body)
	}
	if balance := harness.balance(ledgermodels.UserSpendableCoinsAccount(sender)); balance != 480 {
		t.Fatalf("replay or failed request was charged: %d", balance)
	}
}

func TestCoinShortfallStopsEveryLiveMoneyDebitThroughGrpc(t *testing.T) {
	harness := startCreatorsHarness(t)
	sender, recipient := uuid.NewString(), uuid.NewString()
	harness.issueCoins(sender, 500)
	addCoinShortfall(t, harness, sender, 5)
	ctx := harness.authorized()
	cases := []struct {
		name string
		send func() error
	}{
		{"legacy-live-gift", func() error {
			_, err := harness.client.ChargeGiftAndCreditCreator(ctx, gift(sender, recipient, recipient, "held-live-gift", 1, 10, ""))
			return err
		}},
		{"legacy-space-gift", func() error {
			_, err := harness.client.ChargeSpaceCoinGift(ctx, &moneyv1.ChargeSpaceCoinGiftRequest{SenderUserId: sender, SpaceId: "space-guard", GiftId: "gift_rose", Quantity: 1, IdempotencyKey: "held-space-gift"})
			return err
		}},
		{"space-donation", func() error {
			_, err := harness.client.DonateSpaceCoins(ctx, &moneyv1.DonateSpaceCoinsRequest{SenderUserId: sender, SpaceId: "space-guard", Coins: 10, IdempotencyKey: "held-space-donation"})
			return err
		}},
		{"legacy-battle-contribution", func() error {
			_, err := harness.client.ContributeBattleCoins(ctx, &moneyv1.ContributeBattleCoinsRequest{SenderUserId: sender, RecipientUserId: recipient, BattleId: uuid.NewString(), Coins: 10, IdempotencyKey: "held-battle-contribution"})
			return err
		}},
	}
	for _, entry := range cases {
		t.Run(entry.name, func(t *testing.T) {
			if code, reason, _ := errorReason(entry.send()); code != codes.PermissionDenied || reason != "COIN_SPENDING_RESTRICTED" {
				t.Fatalf("expected a spending restriction, got %v %q", code, reason)
			}
			if balance := harness.balance(ledgermodels.UserSpendableCoinsAccount(sender)); balance != 500 {
				t.Fatalf("restricted request changed coin balance: %d", balance)
			}
		})
	}
}

func TestCoinSpendingPolicyFailsClosedAndKeepsTheSharedLock(t *testing.T) {
	harness := startCreatorsHarness(t)
	ctx := context.Background()
	sender := uuid.NewString()
	transaction, err := harness.database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}

	defer transaction.Rollback()
	if err := harness.ledger.RequireCoinSpendingAllowed(ctx, transaction, "", sender); err == nil {
		t.Fatal("missing policy schema must fail closed")
	}
	if err := harness.ledger.RequireCoinSpendingAllowed(ctx, transaction, harness.module.Container.Settings.WalletSchema, sender); err != nil {
		t.Fatal(err)
	}
	contender, err := harness.database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer contender.Rollback()
	var acquired bool
	if err := contender.QueryRowContext(ctx, "SELECT pg_try_advisory_xact_lock(hashtextextended($1, 0))", "ledger-spendable-coins:"+sender).Scan(&acquired); err != nil {
		t.Fatal(err)
	}
	if acquired {
		t.Fatal("policy must hold the same spending lock as refunds and chargebacks")
	}
	if err := transaction.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err := contender.QueryRowContext(ctx, "SELECT pg_try_advisory_xact_lock(hashtextextended($1, 0))", "ledger-spendable-coins:"+sender).Scan(&acquired); err != nil {
		t.Fatal(err)
	}
	if !acquired {
		t.Fatal("spending lock must be released with its transaction")
	}
}

func TestCoinSpendingPolicyFailsClosedOnMissingWalletTable(t *testing.T) {
	harness := startCreatorsHarness(t)
	ctx := context.Background()
	transaction, err := harness.database.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer transaction.Rollback()
	if err := harness.ledger.RequireCoinSpendingAllowed(ctx, transaction, "missing_wallet_schema", uuid.NewString()); err == nil {
		t.Fatal("missing risk flag table must fail closed")
	}
}
