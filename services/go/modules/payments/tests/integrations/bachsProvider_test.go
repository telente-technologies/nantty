package integrations_test

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"nantty/modules/payments/src/interfaces"
)

const bachsCheckoutCreated = `{"checkout_id":"chk_1","checkout_url":"https://checkout.bachs.io/c/V8xQ2mZpLj9RfTa","status":"open","reference":"chk-ref-1","expires_at":"2026-12-12T12:15:00Z"}`

func TestBachsRefusesExistingPersonForIdentityCheck(t *testing.T) {
	for _, body := range []string{`{"items":[{"id":"per_1"}],"total":1}`, `{"items":[],"total":1}`} {
		fake, provider := startBachsFake(t, "")
		fake.on(http.MethodGet, "/v1/accounts/acct_1/persons", http.StatusOK, body)
		_, err := provider.RequestPayoutIdentityCheck(context.Background(), interfaces.PayoutIdentityRequest{SubjectId: "acct_1", Country: "NG", Bvn: "22212345678"})
		if !errors.Is(err, interfaces.ErrCapabilityNotSupported) {
			t.Fatalf("existing person must not imply BVN verification: %v", err)
		}
		if len(fake.calls(http.MethodPost, "/v1/accounts/acct_1/persons")) != 0 {
			t.Fatal("must not overwrite or create a person")
		}
	}
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/accounts/acct_1/persons", http.StatusOK, `{"items":null}`)
	if _, err := provider.RequestPayoutIdentityCheck(context.Background(), interfaces.PayoutIdentityRequest{SubjectId: "acct_1", Country: "NG", Bvn: "22212345678"}); !errors.Is(err, interfaces.ErrProviderUnavailable) {
		t.Fatalf("missing person list must fail closed: %v", err)
	}
}

func TestBachsIdentityRetryUsesPersistedIdempotencyKey(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/accounts/acct_1/persons", http.StatusOK, `{"items":[{"id":"per_existing"}],"total":1}`)
	fake.on(http.MethodPost, "/v1/accounts/acct_1/persons", http.StatusOK, `{}`)
	const key = "payout-identity:validation-1:3"
	_, err := provider.RequestPayoutIdentityCheck(context.Background(), interfaces.PayoutIdentityRequest{
		SubjectId: "acct_1", Bvn: "22212345678", IdempotencyKey: key, RetryExisting: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sent := fake.last(http.MethodPost, "/v1/accounts/acct_1/persons"); sent.header.Get("Idempotency-Key") != key {
		t.Fatalf("retry must preserve the persisted identity request key: %+v", sent)
	}
}

func TestBachsConnectAccountRequestsOnlyCurrentCapabilityNames(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodPost, "/v1/accounts", http.StatusCreated, `{"id":"acct_created"}`)
	fake.on(http.MethodGet, "/v1/accounts/acct_created/persons", http.StatusOK, `{"items":[],"total":0}`)
	fake.on(http.MethodPost, "/v1/accounts/acct_created/persons", http.StatusCreated, `{}`)
	_, err := provider.RequestPayoutIdentityCheck(context.Background(), interfaces.PayoutIdentityRequest{
		UserId: "user-1", Email: "user@example.com", FirstName: "Ada", LastName: "Buyer", Country: "NG", Bvn: "22212345678",
	})
	if err != nil {
		t.Fatal(err)
	}
	request := fake.last(http.MethodPost, "/v1/accounts")
	capabilities, ok := request.body["capabilities"].(map[string]any)
	if !ok {
		t.Fatalf("capabilities missing from request: %#v", request.body)
	}
	for _, name := range []string{"payouts", "platform_transfers", "ngn_virtual_accounts"} {
		if _, exists := capabilities[name]; !exists {
			t.Errorf("current capability %q missing: %#v", name, capabilities)
		}
	}
	for _, legacy := range []string{"transfers", "virtual_accounts"} {
		if _, exists := capabilities[legacy]; exists {
			t.Errorf("legacy capability %q must not be written: %#v", legacy, capabilities)
		}
	}
}

func bachsChargeRequest() interfaces.ChargeRequest {
	return interfaces.ChargeRequest{
		Reference: "chk-ref-1", AmountMinor: 75_050, Currency: "NGN", CustomerEmail: "buyer@example.com", CustomerLabel: "Ada Buyer",
		SuccessUrl: "https://nantty.com/pay/return?reference=chk-ref-1", Channels: []string{"card", "bank_transfer", "ussd"}, ExpiresInMinutes: 15,
		Metadata: map[string]string{"purpose": "order_checkout", "paymentIntentId": "intent-1"},
	}
}

func TestBachsInitializeChargeSendsDecimalPricingAndIdempotencyKey(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodPost, "/v1/checkout-sessions", http.StatusCreated, bachsCheckoutCreated)
	session, err := provider.InitializeCharge(context.Background(), bachsChargeRequest())
	if err != nil {
		t.Fatal(err)
	}
	if session.ProviderCheckoutId != "chk_1" || session.CheckoutUrl != "https://checkout.bachs.io/c/V8xQ2mZpLj9RfTa" || session.ExpiresAt == nil {
		t.Fatalf("unexpected session: %+v", session)
	}
	sent := fake.last(http.MethodPost, "/v1/checkout-sessions")
	if sent.header.Get("Idempotency-Key") != "checkout:chk-ref-1" || sent.header.Get("X-Account-Id") != "" {
		t.Fatalf("checkout must be idempotent and platform scoped: %v", sent.header)
	}
	pricing, _ := sent.body["pricing"].(map[string]any)
	if pricing["amount"] != "750.50" || pricing["currency"] != "NGN" || pricing["price_type"] != "fixed" {
		t.Fatalf("pricing must be a decimal string at currency precision: %v", pricing)
	}
	if !reflect.DeepEqual(sent.body["payment_method_types"], []any{"NGN_CARD", "NGN_BANK_TRANSFER"}) {
		t.Fatalf("payment methods must follow channels and currency: %v", sent.body["payment_method_types"])
	}
	if sent.body["reference"] != "chk-ref-1" || sent.body["success_url"] == "" || sent.body["cancel_url"] == "" || sent.body["expires_in_minutes"] != float64(15) {
		t.Fatalf("unexpected checkout body: %v", sent.body)
	}
	if _, split := sent.body["transfer_data"]; split {
		t.Fatal("a platform-only charge must not send transfer_data")
	}
}

func TestBachsInitializeChargeUsesConfiguredAccountScope(t *testing.T) {
	fake, provider := startBachsFake(t, "acct_platform")
	fake.on(http.MethodPost, "/v1/checkout-sessions", http.StatusCreated, bachsCheckoutCreated)
	if _, err := provider.InitializeCharge(context.Background(), bachsChargeRequest()); err != nil {
		t.Fatal(err)
	}
	if got := fake.last(http.MethodPost, "/v1/checkout-sessions").header.Get("X-Account-Id"); got != "acct_platform" {
		t.Fatalf("configured account scope must be sent, got %q", got)
	}
}

func TestBachsInitializeChargeRejectsUnsupportedSplitsAndUntrustedResponses(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	for name, modify := range map[string]func(*interfaces.ChargeRequest){
		"settlement account": func(request *interfaces.ChargeRequest) { request.SettlementAccount = "acct_seller" },
		"platform share":     func(request *interfaces.ChargeRequest) { request.PlatformShareMinor = 1_000 },
		"seller split": func(request *interfaces.ChargeRequest) {
			request.SplitShares = []interfaces.SplitShare{{Subaccount: "acct_seller", ShareMinor: 50_000}}
		},
	} {
		request := bachsChargeRequest()
		modify(&request)
		if _, err := provider.InitializeCharge(context.Background(), request); !errors.Is(err, interfaces.ErrCapabilityNotSupported) {
			t.Fatalf("%s must be explicitly unsupported: %v", name, err)
		}
	}
	if _, err := provider.InitializeCharge(context.Background(), interfaces.ChargeRequest{Reference: "x", AmountMinor: 100, Currency: "GBP", CustomerEmail: "a@b.c"}); !errors.Is(err, interfaces.ErrCurrencyNotSupported) {
		t.Fatalf("unsupported currency: %v", err)
	}
	if fake.count() != 0 {
		t.Fatal("rejected charges must not reach bachs")
	}
	request := bachsChargeRequest()
	request.SplitShares = []interfaces.SplitShare{{Subaccount: "main", ShareMinor: 70_000}}
	for _, response := range []string{
		`{"checkout_id":"chk_1","checkout_url":"https://evil.example/c/1","status":"open","reference":"chk-ref-1"}`,
		`{"checkout_id":"chk_1","checkout_url":"https://checkout.bachs.io.evil.example/c/1","status":"open","reference":"chk-ref-1"}`,
		`{"checkout_id":"chk_1","checkout_url":"https://checkout.bachs.io/c/1","status":"open","reference":"other"}`,
		`{"checkout_id":"../x","checkout_url":"https://checkout.bachs.io/c/1","status":"open","reference":"chk-ref-1"}`,
	} {
		fake.on(http.MethodPost, "/v1/checkout-sessions", http.StatusCreated, response)
		if _, err := provider.InitializeCharge(context.Background(), request); err == nil {
			t.Fatalf("untrusted checkout response must be rejected: %s", response)
		}
	}
}

func TestBachsCardVerificationCheckoutSavesTheCard(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodPost, "/v1/checkout-sessions", http.StatusCreated, bachsCheckoutCreated)
	request := bachsChargeRequest()
	request.Metadata["purpose"] = "card_verification"
	if _, err := provider.InitializeCharge(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	sent := fake.last(http.MethodPost, "/v1/checkout-sessions")
	if sent.body["save_payment_method"] != true || sent.body["customer_creation"] != "always" || !reflect.DeepEqual(sent.body["payment_method_types"], []any{"NGN_CARD"}) {
		t.Fatalf("card verification must save a card: %v", sent.body)
	}
}

func bachsCheckout(status, paymentStatus, purpose string) string {
	return `{"checkout_id":"chk_1","reference":"chk-ref-1","status":"` + status + `","payment_status":"` + paymentStatus + `","amount":"750.50","currency":"NGN","customer":{"id":"cust_1"},"metadata":{"purpose":"` + purpose + `"},"charge":{"payment_id":"pay_1"}}`
}

func bachsPayment(status, paid, remaining string) string {
	return `{"payment_id":"pay_1","checkout_id":"chk_1","reference":"chk-ref-1","status":"` + status + `","amount":"750.50","amount_paid":"` + paid + `","amount_remaining":"` + remaining + `","currency":"NGN","payment_method":"CARD","fees":{"amount":"11.26","currency":"NGN"},"customer":{"email":"Buyer@Example.com"},"payment_method_details":{"card_brand":"visa","card_last4":"4242","card_exp_month":12,"card_exp_year":2034}}`
}

func TestBachsVerifyChargeSucceedsOnlyOnExactSettlement(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/checkout-sessions/chk_1", http.StatusOK, bachsCheckout("completed", "succeeded", "order_checkout"))
	fake.on(http.MethodGet, "/v1/payments/pay_1", http.StatusOK, bachsPayment("succeeded", "750.50", "0.00"))
	verification, err := provider.VerifyCharge(context.Background(), interfaces.ChargeLookup{Reference: "chk-ref-1", ProviderCheckoutId: "chk_1"})
	if err != nil {
		t.Fatal(err)
	}
	if verification.Outcome != interfaces.OutcomeSucceeded || verification.AmountMinor != 75_050 || verification.Currency != "NGN" || verification.ProviderChargeId != "pay_1" ||
		verification.ProviderFeeMinor != 1_126 || verification.CustomerEmail != "buyer@example.com" || verification.ProviderCustomerId != "cust_1" || verification.Authorization != nil {
		t.Fatalf("unexpected verification: %+v", verification)
	}
}

func TestBachsVerifyChargeNeverSucceedsOnPartialOrUnconfirmedPayments(t *testing.T) {
	cases := []struct {
		name     string
		checkout string
		payment  string
		outcome  interfaces.ProviderOutcome
		amount   int64
	}{
		{"underpaid after expiry", bachsCheckout("expired", "failed", ""), bachsPayment("underpaid", "500.00", "250.50"), interfaces.OutcomeFailed, 50_000},
		{"underpaid while open", bachsCheckout("open", "processing", ""), bachsPayment("underpaid", "500.00", "250.50"), interfaces.OutcomePending, 75_050},
		{"overpaid", bachsCheckout("completed", "succeeded", ""), bachsPayment("overpaid", "800.00", "0.00"), interfaces.OutcomeFailed, 80_000},
		{"succeeded with short payment", bachsCheckout("completed", "succeeded", ""), bachsPayment("succeeded", "750.00", "0.50"), interfaces.OutcomeFailed, 75_000},
		{"accepted", bachsCheckout("completed", "processing", ""), bachsPayment("accepted", "750.50", "0.00"), interfaces.OutcomePending, 75_050},
		{"processing", bachsCheckout("open", "processing", ""), bachsPayment("processing", "0.00", "750.50"), interfaces.OutcomePending, 75_050},
		{"checkout not completed", bachsCheckout("open", "processing", ""), bachsPayment("succeeded", "750.50", "0.00"), interfaces.OutcomePending, 75_050},
		{"failed", bachsCheckout("expired", "failed", ""), bachsPayment("failed", "0.00", "750.50"), interfaces.OutcomeFailed, 75_050},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			fake.on(http.MethodGet, "/v1/checkout-sessions/chk_1", http.StatusOK, testCase.checkout)
			fake.on(http.MethodGet, "/v1/payments/pay_1", http.StatusOK, testCase.payment)
			verification, err := provider.VerifyCharge(context.Background(), interfaces.ChargeLookup{Reference: "chk-ref-1", ProviderCheckoutId: "chk_1"})
			if err != nil {
				t.Fatal(err)
			}
			if verification.Outcome != testCase.outcome || verification.AmountMinor != testCase.amount {
				t.Fatalf("outcome=%s amount=%d, want %s %d", verification.Outcome, verification.AmountMinor, testCase.outcome, testCase.amount)
			}
		})
	}
}

func TestBachsVerifyChargeWithoutPaymentOrWithForeignPayment(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/checkout-sessions/chk_1", http.StatusOK, `{"checkout_id":"chk_1","reference":"chk-ref-1","status":"open","amount":"750.50","currency":"NGN","charge":null}`)
	verification, err := provider.VerifyCharge(context.Background(), interfaces.ChargeLookup{Reference: "chk-ref-1", ProviderCheckoutId: "chk_1"})
	if err != nil || verification.Outcome != interfaces.OutcomePending {
		t.Fatalf("an unpaid open checkout is pending: %+v %v", verification, err)
	}
	fake.on(http.MethodGet, "/v1/checkout-sessions/chk_1", http.StatusOK, `{"checkout_id":"chk_1","reference":"chk-ref-1","status":"expired","amount":"750.50","currency":"NGN","charge":null}`)
	verification, err = provider.VerifyCharge(context.Background(), interfaces.ChargeLookup{Reference: "chk-ref-1", ProviderCheckoutId: "chk_1"})
	if err != nil || verification.Outcome != interfaces.OutcomeFailed || verification.AmountMinor != 75_050 {
		t.Fatalf("an expired unpaid checkout failed: %+v %v", verification, err)
	}
	fake.on(http.MethodGet, "/v1/payments/pay_other", http.StatusOK, `{"payment_id":"pay_other","reference":"someone-else","status":"succeeded","amount":"750.50","amount_paid":"750.50","amount_remaining":"0.00","currency":"NGN"}`)
	verification, err = provider.VerifyCharge(context.Background(), interfaces.ChargeLookup{Reference: "chk-ref-1", ProviderChargeId: "pay_other"})
	if err != nil || verification.Outcome != interfaces.OutcomePending || verification.ProviderChargeId != "" {
		t.Fatalf("a payment for another reference must never settle this one: %+v %v", verification, err)
	}
	verification, err = provider.VerifyCharge(context.Background(), interfaces.ChargeLookup{Reference: "chk-ref-1", ProviderChargeId: "pay_missing"})
	if err != nil || verification.Outcome != interfaces.OutcomePending {
		t.Fatalf("an unknown payment is pending: %+v %v", verification, err)
	}
}

func TestBachsCardVerificationYieldsAReusableCustomerAuthorization(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/checkout-sessions/chk_1", http.StatusOK, bachsCheckout("completed", "succeeded", "card_verification"))
	fake.on(http.MethodGet, "/v1/payments/pay_1", http.StatusOK, bachsPayment("succeeded", "750.50", "0.00"))
	verification, err := provider.VerifyCharge(context.Background(), interfaces.ChargeLookup{Reference: "chk-ref-1", ProviderCheckoutId: "chk_1"})
	if err != nil {
		t.Fatal(err)
	}
	card := verification.Authorization
	if card == nil || card.AuthorizationCode != "bachs-cust:cust_1" || !card.Reusable || card.Brand != "visa" || card.Last4 != "4242" || card.ExpiryMonth != 12 || card.ExpiryYear != 2034 {
		t.Fatalf("unexpected saved card: %+v", card)
	}
}

func TestBachsChargeAuthorizationIsIdempotentAndNeverSucceedsSynchronously(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	request := interfaces.AuthorizationChargeRequest{AuthorizationCode: "bachs-cust:cust_1", Reference: "ren-1", AmountMinor: 2_900, Currency: "USD", CustomerEmail: "a@b.c"}
	fake.on(http.MethodPost, "/v1/charges", http.StatusCreated, `{"payment_id":"pay_9","reference":"ren-1","status":"succeeded","amount":"29.00","amount_paid":"29.00","currency":"USD"}`)
	result, err := provider.ChargeAuthorization(context.Background(), request)
	if err != nil || result.Outcome != interfaces.OutcomePending || result.ProviderChargeId != "pay_9" {
		t.Fatalf("a charge is confirmed only by verification: %+v %v", result, err)
	}
	sent := fake.last(http.MethodPost, "/v1/charges")
	if sent.header.Get("Idempotency-Key") != "charge:ren-1" || sent.body["customer"] != "cust_1" || sent.body["amount"] != "29.00" || sent.body["currency"] != "USD" {
		t.Fatalf("unexpected charge request: %v %v", sent.header, sent.body)
	}
	fake.on(http.MethodPost, "/v1/charges", http.StatusCreated, `{"payment_id":"pay_10","reference":"ren-1","status":"failed","failure_message":"Card declined","amount":"29.00","currency":"USD"}`)
	if result, err = provider.ChargeAuthorization(context.Background(), request); err != nil || result.Outcome != interfaces.OutcomeFailed {
		t.Fatalf("a declined card is a failed outcome: %+v %v", result, err)
	}
	fake.on(http.MethodPost, "/v1/charges", http.StatusBadGateway, `{}`)
	if result, err = provider.ChargeAuthorization(context.Background(), request); err != nil || result.Outcome != interfaces.OutcomePending {
		t.Fatalf("an ambiguous charge stays pending: %+v %v", result, err)
	}
	if _, err := provider.ChargeAuthorization(context.Background(), interfaces.AuthorizationChargeRequest{AuthorizationCode: "tok_other_provider", Reference: "ren-2", AmountMinor: 100, Currency: "USD"}); !errors.Is(err, interfaces.ErrSavedCardNotForCustomer) {
		t.Fatalf("another provider's token must not be charged: %v", err)
	}
}
