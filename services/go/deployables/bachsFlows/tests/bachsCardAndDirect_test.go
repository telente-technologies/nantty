package bachsflows

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	escrowoutbox "nantty/modules/escrow/src/generated/ent/outboxevent"
	"nantty/modules/escrow/src/modules/escrows/services"
	"nantty/modules/ledger/src/databases"
	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/payments/src/interfaces"
	"nantty/platform/httpserver"
)

func (harness *flowHarness) refundEscrow(placed order, reason string) error {
	return databases.RunInMoneyTransaction(context.Background(), harness.Database, func(ctx context.Context, transaction *sql.Tx) error {
		_, err := harness.escrow.Application.Escrows.RefundEscrowInTransaction(ctx, transaction, placed.orderId, reason, services.EscrowActor{Type: "staff", Id: "staff-1"})
		return err
	})
}

func (harness *flowHarness) refundDestinationAnnounced(placed order) string {
	harness.T.Helper()
	event, err := harness.escrowClient().OutboxEvent.Query().Where(escrowoutbox.EventType("escrow.refunded"), escrowoutbox.Subject(placed.orderId)).Only(context.Background())
	if err != nil {
		harness.T.Fatal(err)
	}
	var envelope struct {
		Data struct {
			RefundDestination string `json:"refundDestination"`
		} `json:"data"`
	}
	if err := json.Unmarshal(event.Payload, &envelope); err != nil {
		harness.T.Fatal(err)
	}
	return envelope.Data.RefundDestination
}

func (harness *flowHarness) enrollApprovedUSDPayoutDestination(buyerID, sellerID string) (string, string) {
	harness.T.Helper()
	token := harness.Tokens.UserAccessToken(sellerID)
	path := "/api/v1/payments/payout-onboarding/me/payout-destination-link"
	if denied := harness.Call(http.MethodPost, path, token, "", nil); denied.Status != http.StatusForbidden {
		harness.T.Fatalf("payout destination link requires step-up: %d %s", denied.Status, denied.Raw)
	}
	proof := harness.StepUpFor(token)
	link := harness.Call(http.MethodPost, path, token, "", nil, proof)
	if link.Status != http.StatusOK {
		harness.T.Fatalf("payout destination link: %d %s", link.Status, link.Raw)
	}
	if replay := harness.Call(http.MethodPost, path, token, "", nil, proof); replay.Status != http.StatusUnauthorized || replay.Body["code"] != "STEP_UP_REUSED" {
		harness.T.Fatalf("payout destination link rejects replayed proof: %d %s", replay.Status, replay.Raw)
	}
	account, err := harness.gateway.FindConnectedAccountForUser(context.Background(), harness.Database, sellerID)
	if err != nil || account.ProviderAccountID == "" || account.ProviderAccountID == account.RecipientCode {
		harness.T.Fatalf("verified connected payout account: %+v %v", account, err)
	}
	destinationID := harness.fake.AddPayoutDestination(account.ProviderAccountID, "USD", "Temitope Adeyemi", "US_TEST", "123456789012", "pending_review", true)
	pending := harness.Call(http.MethodPost, "/api/v1/payments/payout-onboarding/me/payout-destinations/refresh", token, "", nil)
	if pending.Status != http.StatusOK || pending.Body["status"] != "pending_review" {
		harness.T.Fatalf("pending USD destination refresh: %d %s", pending.Status, pending.Raw)
	}
	requireCheckoutRejected := func(stage string) {
		err := harness.gateway.RegisterCheckoutPayables(context.Background(), harness.payablesFor(buyerID, sellerID, 50_000, "USD"))
		var apiError *httpserver.ApiError
		if !errors.As(err, &apiError) || apiError.Code != "PAYOUT_DESTINATION_REQUIRED" {
			harness.T.Fatalf("%s destination must block checkout with PAYOUT_DESTINATION_REQUIRED, got %v", stage, err)
		}
	}
	requireCheckoutRejected("pending")
	destination := harness.fake.Destinations[destinationID]
	destination.Status = "approved"
	if refreshed := harness.Call(http.MethodPost, "/api/v1/payments/payout-onboarding/me/payout-destinations/refresh", token, "", nil); refreshed.Status != http.StatusOK || refreshed.Body["status"] != "approved" {
		harness.T.Fatalf("approved USD destination refresh: %d %s", refreshed.Status, refreshed.Raw)
	}
	for _, invalid := range []struct {
		name   string
		change func()
		reset  func()
	}{
		{name: "wrong owner", change: func() { destination.AccountId = "acct_other" }, reset: func() { destination.AccountId = account.ProviderAccountID }},
		{name: "wrong currency", change: func() { destination.Currency = "EUR" }, reset: func() { destination.Currency = "USD" }},
		{name: "pending", change: func() { destination.Status = "pending_review" }, reset: func() { destination.Status = "approved" }},
	} {
		invalid.change()
		requireCheckoutRejected(invalid.name)
		invalid.reset()
	}
	return account.ProviderAccountID, destinationID
}

func TestCardBuyerRefundedBeforeSettlementGetsTheCardRefundAndAfterSettlementGetsTheWalletUnlocked(t *testing.T) {
	harness := startFlowHarness(t)
	buyer, seller := harness.newUser("NG"), harness.newUser("NG")
	harness.verifyToLevelOne(seller)
	early := harness.registerOrder(buyer, seller, 200_000, "NGN", "escrow")
	harness.initialize(buyer, &early)
	harness.payByCard(early, 3_000)
	if held := harness.escrowFor(early); held.WalletFundedAt != nil || string(held.Custody) != "buyerWalletLock" {
		t.Fatalf("a card escrow waits for settlement before it reaches the buyer's wallet: %+v", held)
	}
	harness.fake.FundMainBalance("NGN", 1_000_000)
	if err := harness.refundEscrow(early, "seller cancelled"); err != nil {
		t.Fatal(err)
	}
	harness.gateway.RetryPendingRefunds(context.Background(), 10)
	if len(harness.fake.Refunds) != 1 {
		t.Fatalf("the refund goes back to the card through the outbox: %v", harness.fake.Refunds)
	}
	if destination := harness.refundDestinationAnnounced(early); destination != "paymentMethod" {
		t.Fatalf("the buyer is told the refund goes back to the card, got %q", destination)
	}
	late := harness.registerOrder(buyer, seller, 150_000, "NGN", "escrow")
	harness.initialize(buyer, &late)
	harness.payByCard(late, 2_250)
	harness.settleCard("NGN")
	held := harness.escrowFor(late)
	if held.WalletFundedAt == nil {
		movement, _ := harness.gateway.FindMovementBySubject(context.Background(), harness.Database, "escrowFundIn", held.ID.String())
		t.Fatalf("after settlement the card money must move into the buyer's wallet: %+v", movement)
	}
	if got := harness.fake.WalletBalance(harness.walletRef(buyer), "NGN"); got != 150_000 {
		t.Fatalf("buyer wallet holds %d, want the full order", got)
	}
	if err := harness.refundEscrow(late, "item not as described"); err != nil {
		t.Fatal(err)
	}
	if available := harness.balance(ledgermodels.WalletAvailableAccount(buyer, "NGN")); available != 150_000 {
		t.Fatalf("refund must unlock the order in the buyer's wallet, available %d", available)
	}
	if destination := harness.refundDestinationAnnounced(late); destination != "wallet" {
		t.Fatalf("the buyer is told the refund is in their Nantty wallet, got %q", destination)
	}
	harness.assertWalletMatchesProvider(buyer)
	harness.AssertLedgerHealthy()
}

func TestGhanaBuyerAndVerifiedGhanaSellerUseDirectModeAndTheSellerIsPaidAfterSettlement(t *testing.T) {
	harness := startFlowHarness(t)
	buyer, seller := harness.newUser("GH"), harness.newUser("GH")
	harness.markIdentityVerified(seller)
	harness.markSellerBusinessVerified(seller)
	harness.verifyToLevelOne(seller)
	providerAccountID, destinationID := harness.enrollApprovedUSDPayoutDestination(buyer, seller)
	providerAccount := harness.fake.Accounts[providerAccountID]
	if providerAccount == nil || providerAccount.Country != "GH" || !providerAccount.InternationalPayouts {
		t.Fatalf("the connected payout account preserves Ghana ownership and USD capability: %+v", providerAccount)
	}
	placed := harness.registerOrder(buyer, seller, 50_000, "USD", "escrow")
	harness.initialize(buyer, &placed)
	harness.payByCard(placed, 1_000)
	held := harness.escrowFor(placed)
	if held.PaymentMode != "direct" || held.Status != "released" {
		t.Fatalf("outside Nigeria orders are direct with no escrow: %+v", held)
	}
	harness.fake.FundMainBalance("USD", 100_000)
	harness.advance(73 * time.Hour)
	harness.settleCard("USD")
	if sent := harness.escrow.Application.Escrows.PayDirectSellersAfterSettlement(context.Background(), 10); sent != 1 {
		t.Fatalf("seller payout after settlement: %d", sent)
	}
	paidOut := harness.escrowFor(placed)
	if paidOut.DirectPayoutReference == "" {
		t.Fatal("a verified USD destination must receive a durable payout intent")
	}
	fundingTransfers, payouts := 0, 0
	for _, transfer := range harness.fake.Transfers {
		if transfer.Kind == "transfer" && transfer.Destination == providerAccountID {
			fundingTransfers++
			if transfer.AmountMinor != 49_000 {
				t.Fatalf("platform funding sends the gross payable, got %d", transfer.AmountMinor)
			}
		}
		if transfer.Kind == "payout" && transfer.Reference == paidOut.DirectPayoutReference {
			payouts++
			if transfer.Source != providerAccountID || transfer.DestinationId != destinationID || transfer.AmountMinor+transfer.FeeMinor != 49_000 {
				t.Fatalf("payout uses the seller-owned account, destination and gross amount: %+v", transfer)
			}
		}
	}
	if fundingTransfers != 1 || payouts != 1 {
		t.Fatalf("funding and payout writes must each occur once, got %d and %d", fundingTransfers, payouts)
	}
	transferCount := len(harness.fake.Transfers)
	if sent := harness.escrow.Application.Escrows.PayDirectSellersAfterSettlement(context.Background(), 10); sent != 0 || len(harness.fake.Transfers) != transferCount {
		t.Fatalf("retry must not duplicate payout funding or delivery: sent=%d transfers=%d", sent, len(harness.fake.Transfers))
	}
	if accountBalance := harness.fake.Accounts[providerAccountID].Balances["USD"]; accountBalance != 0 {
		t.Fatalf("connected USD balance after exact-once payout is %d, want 0", accountBalance)
	}
	if platformBalance := harness.fake.MainBalanceOf("USD"); platformBalance != 100_000 {
		t.Fatalf("platform balance after card collection and gross payout is %d, want 100000", platformBalance)
	}
	for _, expected := range []string{
		"POST /v1/accounts/" + providerAccountID + "/account-links " + providerAccountID,
		"GET /v1/payouts/destinations " + providerAccountID,
		"GET /v1/payouts/destinations/" + destinationID + " " + providerAccountID,
		"POST /v1/payouts " + providerAccountID,
		"POST /v1/transfers ",
	} {
		found := false
		for _, scoped := range harness.fake.RequestScopes {
			if scoped == expected {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected provider account scope %q in %v", expected, harness.fake.RequestScopes)
		}
	}
	harness.fake.SetPayoutOutcome(paidOut.DirectPayoutReference, interfaces.OutcomeSucceeded)
	body, headers := harness.fake.TransferWebhook(paidOut.DirectPayoutReference)
	if response := harness.deliver(body, headers); response.Status != http.StatusOK {
		t.Fatalf("transfer webhook: %d %s", response.Status, response.Raw)
	}
	if owed := harness.balance(ledgermodels.DirectSellerPayableAccount(seller, "USD")); owed != 0 {
		t.Fatalf("the platform must owe the seller nothing after payout, owes %d", owed)
	}
	harness.AssertLedgerHealthy()
}

func TestUnverifiedGhanaSellerCannotSell(t *testing.T) {
	harness := startFlowHarness(t)
	buyer, seller := harness.newUser("GH"), harness.newUser("GH")
	err := harness.gateway.RegisterCheckoutPayables(context.Background(), harness.payablesFor(buyer, seller, 50_000, "USD"))
	var apiError *httpserver.ApiError
	if !errors.As(err, &apiError) || apiError.Code != "VERIFICATION_REQUIRED" || apiError.VerifyUrl == "" {
		t.Fatalf("an unverified seller outside Nigeria must be refused with VERIFICATION_REQUIRED: %v", err)
	}
	eligibility := harness.Call(http.MethodGet, "/api/v1/internal/sellers/"+seller+"/selling-eligibility", "", "", nil, http.Header{"X-Internal-Token": {harness.Payments.Application.Container.Settings.InternalApiToken}})
	if eligibility.Status != http.StatusOK || eligibility.Body["canSell"] != false {
		t.Fatalf("eligibility endpoint: %d %s", eligibility.Status, eligibility.Raw)
	}
}
