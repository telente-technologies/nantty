package wallet_test

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"nantty/modules/ledger/src/databases"
	moneytesting "nantty/modules/ledger/src/databases/moneyTesting"
	ledgerutils "nantty/modules/ledger/src/utils"
	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/wallet/src"
	"nantty/modules/wallet/src/configs"
	walletmigrations "nantty/modules/wallet/src/migrations"
)

type fakeStoreVerifier struct {
	store         string
	accountTokens *sync.Map
}

func (verifier fakeStoreVerifier) Store() string              { return verifier.store }
func (verifier fakeStoreVerifier) StoreFeeBasisPoints() int64 { return 3000 }

func (verifier fakeStoreVerifier) VerifyPurchaseReceipt(_ context.Context, receipt interfaces.StoreReceipt) (interfaces.VerifiedStorePurchase, error) {
	if receipt.ReceiptData != "valid-receipt" {
		return interfaces.VerifiedStorePurchase{}, interfaces.ErrStoreReceiptInvalid
	}
	accountToken, _ := verifier.accountTokens.Load(receipt.ReceiptData)
	token, _ := accountToken.(string)
	return interfaces.VerifiedStorePurchase{StoreTransactionId: receipt.TransactionId, ProductId: receipt.ProductId, PriceMinor: 999, Currency: "USD", Environment: "sandbox", AccountToken: token}, nil
}

func (verifier fakeStoreVerifier) VerifySignedRefundNotification(_ context.Context, rawBody []byte, _ http.Header) (interfaces.StoreRefundNotification, error) {
	return interfaces.StoreRefundNotification{NotificationId: "notification-" + string(rawBody), StoreTransactionId: string(rawBody)}, nil
}

type walletHarness struct {
	*paymentstesting.MoneyHarness
	wallet        *src.Module
	creatorSchema string
	walletSchema string
	storeTokens   *sync.Map
}

func startWalletHarness(t *testing.T, requireReview bool, adjustments ...func(*configs.WalletSettings)) *walletHarness {
	t.Helper()
	storeTokens := &sync.Map{}
	money := paymentstesting.StartMoneyHarnessWithPayments(t, map[string]interfaces.StoreReceiptVerifier{
		"apple_iap":   fakeStoreVerifier{store: "apple_iap", accountTokens: storeTokens},
		"google_play": fakeStoreVerifier{store: "google_play", accountTokens: storeTokens},
	})
	walletSchema := moneytesting.CreateFreshSchemaWithMigrations(t, money.Database, "wallet", walletmigrations.Files)
	creatorSchema := moneytesting.CreateEmptySchema(t, money.Database, "creators")
	if _, err := money.Database.Exec("CREATE TABLE " + pgx.Identifier{creatorSchema, "creator_program_members"}.Sanitize() + " (user_id text PRIMARY KEY, status text NOT NULL, suspended_at timestamptz NULL)"); err != nil {
		t.Fatal(err)
	}
	var walletTables string
	if err := money.Database.QueryRow("SELECT COALESCE(string_agg(table_name, ',' ORDER BY table_name), '') FROM information_schema.tables WHERE table_schema = $1 AND table_name IN ('coin_packages', 'coin_purchases', 'coin_store_account_tokens', 'coin_transfers')", walletSchema).Scan(&walletTables); err != nil {
		t.Fatal(err)
	}
	if walletTables != "coin_packages,coin_purchases,coin_store_account_tokens,coin_transfers" {
		t.Fatalf("wallet test schema is missing required migrations: %s", walletTables)
	}
	creatorMembers := pgx.Identifier{walletSchema, "creator_program_members"}.Sanitize()
	if _, err := money.Database.Exec("CREATE TABLE " + creatorMembers + " (user_id text PRIMARY KEY, status text NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	settings := configs.WalletSettings{
		Money:                        moneytesting.MoneyModuleSettingsForTests("wallet", walletSchema, money.LedgerSchema),
		CreatorsSchema:               walletSchema,
		CoinTransferFeeBps:           200,
		CoinCashValueMinorByCurrency: configs.ParseCurrencyAmounts("NGN:1000,USD:1"),
		MinimumPayoutMinorByCurrency: configs.ParseCurrencyAmounts("NGN:1000,USD:1000"),
		MinimumWithdrawalMinor:       100, DataEncryptionKey: bytes.Repeat([]byte{9}, 32),
		DefaultCurrency: "NGN", TrustedCountryHeader: "CloudFront-Viewer-Country", WithdrawalsRequireReview: requireReview, PayoutRunInterval: time.Hour,
		CreatorTransferMinimum:      configs.ParseCurrencyAmounts("NGN:10000"),
		CoinNetValueMinorByCurrency: configs.ParseCurrencyAmounts("NGN:1000,USD:1"),
		CoinChannelFeeBps:           configs.ParseChannelFees("web:200,ios:3000,android:1500"),
		CreatorProgramSchema:        creatorSchema,
		InternalApiToken:            strings.Repeat("w", 32), AdPrepaidRefundsEnabled: true, SellerReserveHoldDays: 90,
	}
	for _, adjust := range adjustments {
		adjust(&settings)
	}
	module, err := src.StartWalletModuleWithSettings(context.Background(), settings, money.Dependencies, money.Overrides(), money.Payments.Application.Gateway)
	if err != nil {
		t.Fatal(err)
	}
	money.MountModule(module)
	return &walletHarness{MoneyHarness: money, wallet: module, creatorSchema: creatorSchema, walletSchema: walletSchema, storeTokens: storeTokens}
}

func (harness *walletHarness) post(entry ledgermodels.JournalEntryRequest) {
	harness.T.Helper()
	err := databases.RunInMoneyTransaction(context.Background(), harness.Database, func(ctx context.Context, transaction *sql.Tx) error {
		_, err := harness.Ledger.PostBalancedJournalEntry(ctx, transaction, entry)
		return err
	})
	if err != nil {
		harness.T.Fatal(err)
	}
}

func (harness *walletHarness) balance(account ledgermodels.AccountRef) int64 {
	balance, err := harness.Ledger.ReadAccountBalance(context.Background(), harness.Database, account)
	if err != nil {
		harness.T.Fatal(err)
	}
	return balance
}

func (harness *walletHarness) approveCreatorProgramMember(userID string) {
	harness.T.Helper()
	table := pgx.Identifier{harness.wallet.Coins.Container.Settings.CreatorsSchema, "creator_program_members"}.Sanitize()
	if _, err := harness.Database.Exec("INSERT INTO "+table+" (user_id, status) VALUES ($1, 'approved') ON CONFLICT (user_id) DO UPDATE SET status = 'approved'", userID); err != nil {
		harness.T.Fatal(err)
	}
}

func (harness *walletHarness) buyCoinsOnTheWeb(userId, packageId string) {
	harness.T.Helper()
	started := harness.Call(http.MethodPost, "/api/v1/coins/purchases", harness.Tokens.UserAccessToken(userId), "buy-"+userId[:8], map[string]any{"packageId": packageId}, http.Header{"CloudFront-Viewer-Country": {"NG"}})
	if started.Status != http.StatusCreated || started.Body["purchaseChannel"] != "web_checkout" {
		harness.T.Fatalf("start purchase: %d %s", started.Status, started.Raw)
	}
	if url, _ := started.Body["authorizationUrl"].(string); url == "" {
		harness.T.Fatalf("no hosted checkout url: %s", started.Raw)
	}
	harness.CompleteCheckoutThroughWebhook(started.Body["reference"].(string), 0, 2_000)
}

func TestWebCoinPurchaseCreditsOnceAndAppClientsMustUseInAppPurchase(t *testing.T) {
	harness := startWalletHarness(t, true)
	buyer := uuid.NewString()
	token := harness.Tokens.UserAccessToken(buyer)
	packages := harness.Call(http.MethodGet, "/api/v1/coins/packages", "", "", nil, http.Header{"CloudFront-Viewer-Country": {"NG"}})
	first := packages.Body["data"].([]any)[0].(map[string]any)
	if first["id"] != "web-coins-1" || first["coins"].(float64) != 100 || first["price"].(map[string]any)["currency"] != "NGN" || first["price"].(map[string]any)["amountMinor"].(float64) != 100_000 {
		t.Fatalf("web packages: %v", packages.Body)
	}
	appPackages := harness.Call(http.MethodGet, "/api/v1/coins/packages", "", "", nil, http.Header{"X-Client-Platform": {"ios"}})
	if iosPack := appPackages.Body["data"].([]any)[0].(map[string]any); iosPack["purchaseChannel"] != "store_iap" || iosPack["clientPlatform"] != "ios" || iosPack["coins"].(float64) != 100 || iosPack["storeProductId"] != "com.nantty.app.coins.tier1" {
		t.Fatalf("app packages: %v", appPackages.Body)
	}
	if blocked := harness.Call(http.MethodPost, "/api/v1/coins/purchases", token, "app-web-key", map[string]any{"packageId": "web-coins-1"}, http.Header{"X-Client-Platform": {"android"}, "CloudFront-Viewer-Country": {"NG"}}); blocked.Status != http.StatusConflict {
		t.Fatalf("app client bought a web pack: %d", blocked.Status)
	}
	harness.buyCoinsOnTheWeb(buyer, "web-coins-3")
	verified := harness.Call(http.MethodPost, "/api/v1/coins/purchases/"+lastPurchaseReference(t, harness, buyer)+"/verify", token, "", nil)
	if verified.Body["status"] != "succeeded" || verified.Body["balance"].(float64) != 1030 {
		t.Fatalf("verify: %v", verified.Body)
	}
	if balance := harness.Call(http.MethodGet, "/api/v1/coins/balance", token, "", nil); balance.Body["coins"].(float64) != 1030 || balance.Body["earnedCoins"].(float64) != 0 {
		t.Fatalf("balance: %v", balance.Body)
	}
	if harness.balance(ledgermodels.CoinSalesRevenueAccount("NGN")) != 1_000_000 || harness.balance(ledgermodels.PaymentProcessingFeeExpenseAccount("NGN")) != 2_000 ||
		harness.balance(ledgermodels.PlatformProviderBalanceAccount("flutterwave", "NGN")) != harness.Flutterwave.MainBalanceOf("NGN") {
		t.Fatal("coin sale revenue, processing fee or platform balance not mirrored")
	}
	harness.AssertLedgerHealthy()
}

func TestCountrySpecificCoinPriceIsShownAndRecheckedAtCheckout(t *testing.T) {
	harness := startWalletHarness(t, true)
	schema := harness.wallet.Coins.Container.Settings.Money.DatabaseSchema
	if _, err := harness.Database.Exec(fmt.Sprintf(`UPDATE %q.coin_packages SET prices = prices || '{"@NG:NGN":125000}'::jsonb WHERE id = 'web-coins-1'`, schema)); err != nil {
		t.Fatal(err)
	}
	ngHeaders := http.Header{"CloudFront-Viewer-Country": {"NG"}}
	packages := harness.Call(http.MethodGet, "/api/v1/coins/packages", "", "", nil, ngHeaders)
	first := packages.Body["data"].([]any)[0].(map[string]any)
	if first["price"].(map[string]any)["amountMinor"] != float64(125_000) {
		t.Fatalf("country override not listed: %v", first)
	}
	userId := uuid.NewString()
	started := harness.Call(http.MethodPost, "/api/v1/coins/purchases", harness.Tokens.UserAccessToken(userId), "country-price-key", map[string]any{"packageId": "web-coins-1"}, ngHeaders)
	purchase := started.Body["purchase"].(map[string]any)
	if started.Status != http.StatusCreated || purchase["amount"].(map[string]any)["amountMinor"] != float64(125_000) {
		t.Fatalf("checkout must re-resolve the trusted country price: %d %v", started.Status, started.Body)
	}
}

func lastPurchaseReference(t *testing.T, harness *walletHarness, userId string) string {
	var reference string
	schema := harness.wallet.Coins.Container.Settings.Money.DatabaseSchema
	if err := harness.Database.QueryRow(`SELECT reference FROM "`+schema+`".coin_purchases WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`, userId).Scan(&reference); err != nil {
		t.Fatal(err)
	}
	return reference
}

func TestLegacyCoinTransferCanReplayWithoutAQuote(t *testing.T) {
	harness := startWalletHarness(t, false)
	sender, token := harness.RegisterUser("legacy-sender@example.com")
	recipient, _ := harness.RegisterUser("legacy-recipient@example.com")
	harness.post(ledgermodels.JournalEntryRequest{
		Reference: "legacy-transfer-funding", Kind: "test.funding", Description: "Test funding",
		Lines: []ledgermodels.JournalLineRequest{
			{Account: ledgermodels.PlatformCoinIssuanceAccount(), Direction: ledgermodels.Debit, AmountMinor: 100},
			{Account: ledgermodels.UserSpendableCoinsAccount(sender), Direction: ledgermodels.Credit, AmountMinor: 100},
		},
	})
	body := map[string]any{"recipientUserId": recipient, "coins": 40, "expectedFeeBasisPoints": 200}
	first := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "legacy-transfer-key", body)
	if first.Status != http.StatusCreated {
		t.Fatalf("initial transfer: %d %s", first.Status, first.Raw)
	}
	table := pgx.Identifier{harness.walletSchema, "idempotent_requests"}.Sanitize()
	result, err := harness.Database.Exec("UPDATE "+table+" SET request_hash = $1 WHERE scope = $2 AND key = $3",
		ledgerutils.HashRequestFingerprint(recipient, int64(40), ""), sender+":coins.transfer", "legacy-transfer-key")
	if err != nil { t.Fatal(err) }
	if count, err := result.RowsAffected(); err != nil || count != 1 { t.Fatalf("legacy record update: %d %v", count, err) }
	replay := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "legacy-transfer-key", map[string]any{"recipientUserId": recipient, "coins": 40})
	if replay.Status != http.StatusCreated || replay.Body["transferId"] != first.Body["transferId"] {
		t.Fatalf("legacy replay: %d %s", replay.Status, replay.Raw)
	}
	missing := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "legacy-new-transfer", map[string]any{"recipientUserId": recipient, "coins": 40})
	if missing.Status != http.StatusConflict { t.Fatalf("new unquoted transfer: %d", missing.Status) }
	if harness.balance(ledgermodels.UserSpendableCoinsAccount(sender)) != 60 { t.Fatal("replay changed balance") }
}

func TestCoinTransfersTakeTwoPercentAndConcurrentTransfersNeverOverdraw(t *testing.T) {
	harness := startWalletHarness(t, true)
	sender, recipient := uuid.NewString(), uuid.NewString()
	harness.buyCoinsOnTheWeb(sender, "web-coins-1")
	token := harness.Tokens.UserAccessToken(sender)
	if quote := harness.Call(http.MethodGet, "/api/v1/coins/transfers/quote?coins=7", token, "", nil); quote.Body["feeCoins"].(float64) != 1 || quote.Body["netCoins"].(float64) != 6 {
		t.Fatalf("quote: %v", quote.Body)
	}
	if quote := harness.Call(http.MethodGet, "/api/v1/coins/transfers/quote?coins=40", token, "", nil); quote.Body["feePercent"].(float64) != 2 || quote.Body["feeBasisPoints"].(float64) != 200 {
		t.Fatalf("quote must expose exact configured fee: %v", quote.Body)
	}
	staleQuote := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "transfer-stale-quote", map[string]any{"recipientUserId": recipient, "coins": 40, "expectedFeeBasisPoints": 201})
	if staleQuote.Status != http.StatusConflict || staleQuote.Body["code"] != "COIN_TRANSFER_FEE_CHANGED" {
		t.Fatalf("stale transfer fee must require a new quote: %d %s", staleQuote.Status, staleQuote.Raw)
	}
	missingQuote := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "transfer-missing-quote", map[string]any{"recipientUserId": recipient, "coins": 40})
	if missingQuote.Status != http.StatusBadRequest {
		t.Fatalf("a transfer without a reviewed fee must be rejected: %d %s", missingQuote.Status, missingQuote.Raw)
	}
	invalidQuote := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "transfer-invalid-quote", map[string]any{"recipientUserId": recipient, "coins": 40, "expectedFeeBasisPoints": -1})
	if invalidQuote.Status != http.StatusBadRequest {
		t.Fatalf("out-of-range expected fee must be rejected: %d %s", invalidQuote.Status, invalidQuote.Raw)
	}
	body := map[string]any{"recipientUserId": recipient, "coins": 40, "expectedFeeBasisPoints": 200}
	first := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "transfer-key-1", body)
	replay := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "transfer-key-1", body)
	reused := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "transfer-key-1", map[string]any{"recipientUserId": recipient, "coins": 41, "expectedFeeBasisPoints": 200})
	if first.Status != http.StatusCreated || first.Body["netCoins"].(float64) != 39 || replay.Body["transferId"] != first.Body["transferId"] || reused.Status != http.StatusConflict {
		t.Fatalf("transfer idempotency: %v / %v / %d", first.Body, replay.Body, reused.Status)
	}
	if self := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, "transfer-self-1", map[string]any{"recipientUserId": sender, "coins": 1, "expectedFeeBasisPoints": 200}); self.Status != http.StatusUnprocessableEntity {
		t.Fatalf("self transfer: %d", self.Status)
	}
	var succeeded, refused atomic.Int64
	var group sync.WaitGroup
	for attempt := range 20 {
		group.Add(1)
		go func() {
			defer group.Done()
			response := harness.Call(http.MethodPost, "/api/v1/coins/transfers", token, fmt.Sprintf("concurrent-transfer-%02d", attempt), map[string]any{"recipientUserId": recipient, "coins": 6, "expectedFeeBasisPoints": 200})
			switch response.Status {
			case http.StatusCreated:
				succeeded.Add(1)
			case http.StatusPaymentRequired:
				refused.Add(1)
			default:
				t.Errorf("unexpected %d %s", response.Status, response.Raw)
			}
		}()
	}
	group.Wait()
	if succeeded.Load() != 10 || refused.Load() != 10 || harness.balance(ledgermodels.UserSpendableCoinsAccount(sender)) != 0 {
		t.Fatalf("succeeded=%d refused=%d balance=%d", succeeded.Load(), refused.Load(), harness.balance(ledgermodels.UserSpendableCoinsAccount(sender)))
	}
	if harness.balance(ledgermodels.UserSpendableCoinsAccount(recipient)) != 39+10*5 || harness.balance(ledgermodels.PlatformCoinTransferFeeRevenueAccount()) != 1+10 {
		t.Fatal("transfer split not booked as 98/2")
	}
	harness.AssertLedgerHealthy()
}
