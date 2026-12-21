package integrations_test

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strings"
	"testing"

	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/integrations/providerHttp"
	"nantty/modules/payments/src/interfaces"
)

const bachsUsableDestination = `{"id":"dst_1","name":"Ada","type":"bank_account","currency":"NGN","status":"approved","is_usable":true,"account_number":"0123456789","bank_code":"058"}`

func bachsTransfer() interfaces.TransferRequest {
	return interfaces.TransferRequest{RecipientCode: "dst_1", AmountMinor: 500_000, Currency: "NGN", Reference: "wd-1", Reason: "Nantty payout"}
}

func isDefinitive(err error) bool {
	var requestError *integrations.ProviderRequestError
	return errors.As(err, &requestError) && requestError.IsDefinitiveRejection()
}

func TestBachsCreateTransferSendsIdempotentPayoutAndStaysPending(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/payouts/destinations/dst_1", http.StatusOK, bachsUsableDestination)
	fake.on(http.MethodPost, "/v1/payouts", http.StatusOK, `{"id":"po_1","status":"completed","amount":"5000.00","currency":"NGN","source_currency":"NGN","fee":"50.00","total_debited":"5050.00","destination":"dst_1","reference":"wd-1"}`)
	result, err := provider.CreateTransfer(context.Background(), bachsTransfer())
	if err != nil || result.Outcome != interfaces.OutcomePending || result.ProviderTransferId != "po_1" || result.FeeMinor != 5_000 {
		t.Fatalf("a created payout is pending until verified: %+v %v", result, err)
	}
	sent := fake.last(http.MethodPost, "/v1/payouts")
	if sent.header.Get("Idempotency-Key") != "wd-1" || sent.body["amount"] != "5000.00" || sent.body["destination"] != "dst_1" || sent.body["reference"] != "wd-1" {
		t.Fatalf("unexpected payout request: %v %v", sent.header, sent.body)
	}
	fake.on(http.MethodPost, "/v1/payouts", http.StatusOK, `{"id":"po_1","status":"pending","amount":"4999.00","currency":"NGN","reference":"wd-1"}`)
	if _, err := provider.CreateTransfer(context.Background(), bachsTransfer()); err == nil || isDefinitive(err) {
		t.Fatalf("a payout for another amount must be held for review, not failed: %v", err)
	}
}

func TestBachsCreateTransferTreatsAmbiguousOutcomesAsPending(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/payouts/destinations/dst_1", http.StatusOK, bachsUsableDestination)
	fake.on(http.MethodPost, "/v1/payouts", http.StatusGatewayTimeout, `{}`)
	if _, err := provider.CreateTransfer(context.Background(), bachsTransfer()); !errors.Is(err, providerhttp.ErrOutcomeUnknown) || isDefinitive(err) {
		t.Fatalf("a timed out payout is unknown, never failed: %v", err)
	}
	fake.on(http.MethodPost, "/v1/payouts", http.StatusConflict, `{"detail":"in flight","error_code":"IDEMPOTENCY_IN_PROGRESS"}`)
	if _, err := provider.CreateTransfer(context.Background(), bachsTransfer()); !errors.Is(err, providerhttp.ErrOutcomeUnknown) || isDefinitive(err) {
		t.Fatalf("an in-flight idempotent payout is unknown, never failed: %v", err)
	}
	if posts := len(fake.calls(http.MethodPost, "/v1/payouts")); posts != 2 {
		t.Fatalf("ambiguous payouts must not be retried automatically, got %d posts", posts)
	}
	fake.on(http.MethodPost, "/v1/payouts", http.StatusBadRequest, `{"detail":"short","error_code":"INSUFFICIENT_BALANCE"}`)
	if _, err := provider.CreateTransfer(context.Background(), bachsTransfer()); !errors.Is(err, interfaces.ErrInsufficientProviderBalance) {
		t.Fatalf("an insufficient balance must be recognised: %v", err)
	}
}

func TestBachsCreateTransferRequiresAnApprovedPlatformDestination(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/payouts/destinations/dst_1", http.StatusOK, `{"id":"dst_1","type":"bank_account","currency":"NGN","status":"pending_review","is_usable":false}`)
	if _, err := provider.CreateTransfer(context.Background(), bachsTransfer()); err == nil || isDefinitive(err) {
		t.Fatalf("a destination under review keeps the payout waiting: %v", err)
	}
	fake.on(http.MethodGet, "/v1/payouts/destinations/dst_1", http.StatusOK, `{"id":"dst_1","type":"bank_account","currency":"NGN","status":"rejected","is_usable":false}`)
	if _, err := provider.CreateTransfer(context.Background(), bachsTransfer()); !isDefinitive(err) {
		t.Fatalf("a rejected destination is a definitive refusal: %v", err)
	}
	fake.on(http.MethodGet, "/v1/payouts/destinations/dst_1", http.StatusOK, `{"id":"dst_1","type":"bank_account","currency":"USD","status":"approved","is_usable":true}`)
	if _, err := provider.CreateTransfer(context.Background(), bachsTransfer()); !isDefinitive(err) {
		t.Fatalf("a destination in another currency is refused: %v", err)
	}
	walletSource := bachsTransfer()
	walletSource.SourceWalletRef = "acct_seller"
	if _, err := provider.CreateTransfer(context.Background(), walletSource); !isDefinitive(err) {
		t.Fatalf("payouts from another balance are refused: %v", err)
	}
	if len(fake.calls(http.MethodPost, "/v1/payouts")) != 0 {
		t.Fatal("no payout may be posted without an approved destination")
	}
}

func TestBachsCreateTransferFindsOrCreatesTheBankDestination(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/payouts/destinations", http.StatusOK, `{"destinations":[],"total":0,"limit":100,"offset":0}`)
	fake.on(http.MethodPost, "/v1/payouts/destinations", http.StatusCreated, `{"id":"dst_new","name":"Ada","type":"bank_account","currency":"NGN","status":"pending_review","is_usable":false}`)
	fake.on(http.MethodGet, "/v1/payouts/destinations/dst_new", http.StatusOK, `{"id":"dst_new","type":"bank_account","currency":"NGN","status":"pending_review","is_usable":false}`)
	request := bachsTransfer()
	request.RecipientCode, request.BankCode, request.AccountNumber, request.BeneficiaryName = "bank:058:6789", "058", "0123456789", "Ada Lovelace"
	if _, err := provider.CreateTransfer(context.Background(), request); err == nil || isDefinitive(err) {
		t.Fatalf("a new destination waits for review: %v", err)
	}
	created := fake.last(http.MethodPost, "/v1/payouts/destinations")
	if !strings.HasPrefix(created.header.Get("Idempotency-Key"), "destination:") || created.body["bank_code"] != "058" || created.body["account_number"] != "0123456789" || created.body["type"] != "bank_account" {
		t.Fatalf("unexpected destination request: %v %v", created.header, created.body)
	}
	if !strings.Contains(fake.last(http.MethodGet, "/v1/payouts/destinations").query, "currency=NGN") {
		t.Fatal("destination lookup must be scoped to the payout currency")
	}
}

func TestBachsVerifyTransferByReference(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/payouts", http.StatusOK, `{"total":0,"items":[]}`)
	if _, err := provider.VerifyTransfer(context.Background(), "wd-1"); !isDefinitive(err) {
		t.Fatalf("an unknown payout reference is a definitive not-found: %v", err)
	}
	if !strings.Contains(fake.last(http.MethodGet, "/v1/payouts").query, "reference=wd-1") {
		t.Fatal("the lookup must filter by reference")
	}
	for status, outcome := range map[string]interfaces.ProviderOutcome{"completed": interfaces.OutcomeSucceeded, "failed": interfaces.OutcomeFailed, "processing": interfaces.OutcomePending, "pending": interfaces.OutcomePending} {
		fake.on(http.MethodGet, "/v1/payouts", http.StatusOK, `{"total":1,"items":[{"id":"po_1","status":"`+status+`","amount":"5000.00","currency":"NGN","source_currency":"NGN","fee":"50.00","reference":"wd-1","failure_reason":"Account closed"}]}`)
		result, err := provider.VerifyTransfer(context.Background(), "wd-1")
		if err != nil || result.Outcome != outcome || result.ProviderTransferId != "po_1" {
			t.Fatalf("%s: %+v %v", status, result, err)
		}
	}
	fake.on(http.MethodGet, "/v1/payouts", http.StatusOK, `{"total":2,"items":[{"id":"po_1","status":"failed","amount":"1.00","currency":"NGN","reference":"wd-1"},{"id":"po_2","status":"completed","amount":"1.00","currency":"NGN","reference":"wd-1"}]}`)
	if _, err := provider.VerifyTransfer(context.Background(), "wd-1"); err == nil || isDefinitive(err) {
		t.Fatalf("duplicate payouts for one reference must be escalated: %v", err)
	}
}

func TestBachsBalancesAndPayoutFees(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_1","balances":[{"currency":"NGN","available_balance":"1250.75","pending_balance":"0.00"},{"currency":"USDT_TRC20","available_balance":"3.000000","pending_balance":"0"}],"total_balance_usd":"1.00"}`)
	balances, err := provider.ReadPlatformBalances(context.Background())
	if err != nil || len(balances) != 1 || balances[0].Currency != "NGN" || balances[0].AvailableMinor != 125_075 {
		t.Fatalf("unexpected balances: %+v %v", balances, err)
	}
	for _, testCase := range []struct {
		currency string
		amount   int64
		fee      int64
	}{{"NGN", 50_000_000, 5_000}, {"USD", 8_000, 100}, {"USD", 1_000_000, 1_500}, {"USD", 50_000, 500}, {"USD", math.MaxInt64, 1_500}} {
		if fee, err := provider.QuotePayoutFee(testCase.currency, testCase.amount); err != nil || fee != testCase.fee {
			t.Fatalf("%s %d: fee=%d err=%v", testCase.currency, testCase.amount, fee, err)
		}
		for _, amount := range []int64{0, -1} {
			if _, err := provider.QuotePayoutFee("USD", amount); err == nil {
				t.Fatalf("amount %d must be rejected", amount)
			}
		}
		if _, err := provider.QuotePayoutFee("EUR", 100); !errors.Is(err, interfaces.ErrCurrencyNotSupported) {
			t.Fatalf("unsupported currency must be rejected: %v", err)
		}
		request := bachsTransfer()
		request.Currency, request.AmountMinor, request.FeeMinor = "USD", math.MaxInt64, 1_500
		if _, err := provider.CreateTransfer(context.Background(), request); err == nil || !isDefinitive(err) {
			t.Fatalf("overflowing payout gross must be rejected: %v", err)
		}
	}
}

func TestBachsBankDirectoryAndAccountResolution(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/reference/banks", http.StatusOK, `{"country":"NG","banks":[{"name":"Guaranty Trust Bank","code":"058"},{"name":"","code":"x"}]}`)
	banks, err := provider.ListBanks(context.Background(), "ng")
	if err != nil || len(banks) != 1 || banks[0].Code != "058" || banks[0].CountryCode != "NG" {
		t.Fatalf("unexpected banks: %+v %v", banks, err)
	}
	fake.on(http.MethodPost, "/v1/misc/bank-accounts/resolve", http.StatusOK, `{"resolved":true,"lookup_supported":true,"account_name":" ADA LOVELACE ","account_number":"0123456789"}`)
	if name, err := provider.ResolveBankAccountName(context.Background(), "058", "0123456789"); err != nil || name != "ADA LOVELACE" {
		t.Fatalf("unexpected resolution: %q %v", name, err)
	}
	fake.on(http.MethodPost, "/v1/misc/bank-accounts/resolve", http.StatusOK, `{"resolved":false,"lookup_supported":true,"account_name":null,"message":"Not found"}`)
	if _, err := provider.ResolveBankAccountName(context.Background(), "058", "0123456789"); !errors.Is(err, interfaces.ErrBankAccountNotFound) {
		t.Fatalf("an unresolved account: %v", err)
	}
	fake.on(http.MethodPost, "/v1/misc/bank-accounts/resolve", http.StatusOK, `{"resolved":false,"lookup_supported":false}`)
	if _, err := provider.ResolveBankAccountName(context.Background(), "058", "0123456789"); !errors.Is(err, interfaces.ErrCapabilityNotSupported) {
		t.Fatalf("an unsupported lookup must say so: %v", err)
	}
	if _, err := provider.RequestPayoutIdentityCheck(context.Background(), interfaces.PayoutIdentityRequest{}); err == nil || errors.Is(err, interfaces.ErrCapabilityNotSupported) {
		t.Fatalf("an identity check without a user must be rejected before any call: %v", err)
	}
}

func TestBachsPayeeRecipientsUseExistingDestinations(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/payouts/destinations", http.StatusOK, `{"destinations":[{"id":"dst_old","type":"bank_account","currency":"NGN","status":"rejected","is_usable":false,"account_number":"0123456789","bank_code":"058"},`+strings.TrimPrefix(bachsUsableDestination, "")+`],"total":2,"limit":100,"offset":0}`)
	code, found, err := provider.FindTransferRecipient(context.Background(), interfaces.PayeeBankAccount{BankCode: "058", AccountNumber: "0123456789"})
	if err != nil || !found || code != "dst_1" {
		t.Fatalf("the approved destination must be reused: %q %v %v", code, found, err)
	}
	if _, found, _ := provider.FindTransferRecipient(context.Background(), interfaces.PayeeBankAccount{BankCode: "058", AccountNumber: "9999999999"}); found {
		t.Fatal("another account must not match")
	}
	settlement, found, err := provider.FindSettlementSubaccount(context.Background(), interfaces.SettlementSubaccountRequest{PayeeBankAccount: interfaces.PayeeBankAccount{BankCode: "058", AccountNumber: "0123456789"}})
	if err != nil || !found || !strings.HasPrefix(settlement, "bachsplatform:058:") {
		t.Fatalf("sellers settle through the platform balance: %q %v %v", settlement, found, err)
	}
}

func TestBachsDisputesAreReadAndAnsweredThroughTheApi(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.routes["GET /v1/disputes"] = []bachsReply{
		{status: http.StatusOK, body: `{"total":1,"items":[{"dispute_id":"dsp_1","charge_id":"pay_1","amount":"750.50","currency":"NGN","status":"needs_response","is_response_editable":true,"reason":"fraudulent","response_deadline_at":"2027-01-10T00:00:00Z","created_at":"2026-12-01T00:00:00Z","updated_at":"2026-12-01T00:00:00Z"}]}`},
		{status: http.StatusOK, body: `{"total":0,"items":[]}`},
	}
	disputes, err := provider.ListOpenDisputes(context.Background())
	if err != nil || len(disputes) != 1 || disputes[0].Status != "open" || disputes[0].AmountMinor != 75_050 || disputes[0].ResponseDeadlineAt == nil || disputes[0].ProviderChargeId != "pay_1" {
		t.Fatalf("unexpected disputes: %+v %v", disputes, err)
	}
	calls := fake.calls(http.MethodGet, "/v1/disputes")
	if len(calls) != 2 || !strings.Contains(calls[0].query, "status=needs_response") || !strings.Contains(calls[1].query, "status=under_review") {
		t.Fatalf("unexpected dispute queries: %+v", calls)
	}
	fake.on(http.MethodGet, "/v1/disputes/dsp_1", http.StatusOK, `{"dispute_id":"dsp_1","charge_id":"pay_1","amount":"750.50","currency":"NGN","status":"won","is_response_editable":false}`)
	if dispute, err := provider.ReadDispute(context.Background(), "dsp_1"); err != nil || dispute.Status != "won" {
		t.Fatalf("unexpected dispute: %+v %v", dispute, err)
	}
	fake.on(http.MethodPatch, "/v1/disputes/dsp_1/evidence", http.StatusOK, `{"dispute_id":"dsp_1","status":"needs_response","is_response_editable":true,"evidence_updated_at":"2026-12-12T12:00:00Z"}`)
	fake.on(http.MethodPost, "/v1/disputes/dsp_1/submit", http.StatusOK, `{"dispute_id":"dsp_1","status":"under_review","is_response_editable":false,"submission":{"submission_id":"sbm_1"}}`)
	if err := provider.SubmitDisputeEvidence(context.Background(), interfaces.DisputeEvidence{ProviderDisputeId: "dsp_1", CustomerName: "Ada", ProductDescription: "Shoes", Notes: "Delivered"}); err != nil {
		t.Fatal(err)
	}
	evidence := fake.last(http.MethodPatch, "/v1/disputes/dsp_1/evidence")
	if evidence.body["customer_name"] != "Ada" || evidence.body["product_description"] != "Shoes" || evidence.body["notes"] != "Delivered" {
		t.Fatalf("unexpected evidence: %v", evidence.body)
	}
	if fake.last(http.MethodPost, "/v1/disputes/dsp_1/submit").header.Get("Idempotency-Key") != "dispute-submit:dsp_1" {
		t.Fatal("dispute submission must be idempotent")
	}
}

func TestBachsSubscriptionsStartOnlyFromCheckout(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	if _, err := provider.CreateSubscription(context.Background(), interfaces.SubscriptionRequest{ProviderCustomerId: "cust_1", PlanCode: "prod_1"}); !errors.Is(err, interfaces.ErrCapabilityNotSupported) {
		t.Fatalf("bachs has no direct create-subscription endpoint: %v", err)
	}
	if _, err := provider.CreateRecurringPlan(context.Background(), interfaces.RecurringPlanRequest{Name: "Gold", AmountMinor: 500_000, Currency: "NGN", Interval: "monthly"}); !errors.Is(err, interfaces.ErrCurrencyNotSupported) {
		t.Fatalf("bachs subscriptions are USD only: %v", err)
	}
	fake.on(http.MethodPost, "/v1/products", http.StatusCreated, `{"id":"prod_1","name":"Gold","status":"active"}`)
	plan, err := provider.CreateRecurringPlan(context.Background(), interfaces.RecurringPlanRequest{Name: "Gold", AmountMinor: 999, Currency: "USD", Interval: "monthly"})
	if err != nil || plan != "prod_1" {
		t.Fatalf("unexpected plan: %q %v", plan, err)
	}
	product := fake.last(http.MethodPost, "/v1/products")
	if price, _ := product.body["price"].(map[string]any); price["amount"] != "9.99" || price["currency"] != "USD" {
		t.Fatalf("unexpected product price: %v", product.body)
	}
	fake.on(http.MethodDelete, "/v1/subscriptions/sub_1", http.StatusOK, `{"id":"sub_1","status":"active","cancel_at_period_end":true}`)
	if err := provider.DisableSubscription(context.Background(), "sub_1", ""); err != nil {
		t.Fatal(err)
	}
	if fake.last(http.MethodDelete, "/v1/subscriptions/sub_1").body["cancel_at_period_end"] != true {
		t.Fatal("cancelling keeps the paid period")
	}
	fake.on(http.MethodPost, "/v1/checkout-sessions", http.StatusCreated, `{"checkout_id":"chk_2","checkout_url":"https://checkout.bachs.io/c/2","status":"open","reference":"sub-1"}`)
	if _, err := provider.InitializeCharge(context.Background(), interfaces.ChargeRequest{Reference: "sub-1", AmountMinor: 100, Currency: "NGN", CustomerEmail: "a@b.c", PlanCode: "prod_1", Channels: []string{"card"}}); err != nil {
		t.Fatal(err)
	}
	checkout := fake.last(http.MethodPost, "/v1/checkout-sessions")
	if _, priced := checkout.body["pricing"]; priced || checkout.body["product_cart"] == nil {
		t.Fatalf("a subscription checkout sells the recurring product: %v", checkout.body)
	}
}

func TestBachsRejectsPayoutDestinationWithDifferentBankDetails(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/payouts/destinations/dst_1", http.StatusOK, bachsUsableDestination)
	for _, change := range []func(*interfaces.TransferRequest){
		func(r *interfaces.TransferRequest) { r.BankCode = "999" },
		func(r *interfaces.TransferRequest) { r.AccountNumber = "9999999999" },
	} {
		request := bachsTransfer()
		request.BankCode, request.AccountNumber = "058", "0123456789"
		change(&request)
		if _, err := provider.CreateTransfer(context.Background(), request); !isDefinitive(err) {
			t.Fatalf("mismatched destination must be refused: %v", err)
		}
	}
	if len(fake.calls(http.MethodPost, "/v1/payouts")) != 0 {
		t.Fatal("mismatched destinations must never receive a payout")
	}
}

func TestBachsCreateTransferRejectsMismatchedBankDetails(t *testing.T) {
	for _, test := range []struct {
		name, bankCode, accountNumber string
	}{
		{"different bank", "999", "0123456789"},
		{"different account", "058", "9999999999"},
	} {
		t.Run(test.name, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			fake.on(http.MethodGet, "/v1/payouts/destinations/dst_1", http.StatusOK, bachsUsableDestination)
			request := bachsTransfer()
			request.BankCode, request.AccountNumber = test.bankCode, test.accountNumber
			if _, err := provider.CreateTransfer(context.Background(), request); !isDefinitive(err) {
				t.Fatalf("mismatched bank details must be refused: %v", err)
			}
			if len(fake.calls(http.MethodPost, "/v1/payouts")) != 0 {
				t.Fatal("mismatched destination must not receive a payout")
			}
		})
	}
}
