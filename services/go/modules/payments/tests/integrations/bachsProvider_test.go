package integrations_test

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/integrations/providerHttp"
	"nantty/modules/payments/src/interfaces"
)

const bachsCheckoutCreated = `{"checkout_id":"chk_1","checkout_url":"https://checkout.bachs.io/c/V8xQ2mZpLj9RfTa","status":"open","reference":"chk-ref-1","expires_at":"2026-12-12T12:15:00Z"}`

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
	if _, err := provider.ChargeAuthorization(context.Background(), interfaces.AuthorizationChargeRequest{AuthorizationCode: "flw-t1-abc", Reference: "ren-2", AmountMinor: 100, Currency: "USD"}); !errors.Is(err, interfaces.ErrSavedCardNotForCustomer) {
		t.Fatalf("another provider's token must not be charged: %v", err)
	}
}

const bachsRefundProcessing = `{"refund_id":"rfnd_1","charge_id":"pay_1","reference":"refund-1","status":"processing","requested_amount":"10.00","refunded_amount":null,"refund_fee_amount":"0.00","fee_bearer":"org"}`

func TestBachsRefundChargeIsIdempotentAndPendingUntilSuccess(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/payments/pay_1", http.StatusOK, bachsPayment("succeeded", "750.50", "0.00"))
	fake.on(http.MethodPost, "/v1/refunds", http.StatusCreated, bachsRefundProcessing)
	request := interfaces.RefundRequest{ProviderChargeId: "pay_1", ChargeReference: "chk-ref-1", RefundReference: "refund-1", AmountMinor: 1_000, Currency: "NGN", Reason: "customer request"}
	result, err := provider.RefundCharge(context.Background(), request)
	if err != nil || result.Outcome != interfaces.OutcomePending || result.ProviderRefundId != "rfnd_1" {
		t.Fatalf("a processing refund must stay pending: %+v %v", result, err)
	}
	sent := fake.last(http.MethodPost, "/v1/refunds")
	if sent.header.Get("Idempotency-Key") != "refund-1" || sent.body["amount"] != "10.00" || sent.body["charge_id"] != "pay_1" || sent.body["reference"] != "refund-1" || sent.body["fee_bearer"] != "org" {
		t.Fatalf("unexpected refund request: %v %v", sent.header, sent.body)
	}
	fake.on(http.MethodPost, "/v1/refunds", http.StatusCreated, `{"refund_id":"rfnd_1","charge_id":"pay_1","reference":"refund-1","status":"success","requested_amount":"10.00","refunded_amount":"10.00","refund_fee_amount":"0.00","fee_bearer":"org"}`)
	if result, err = provider.RefundCharge(context.Background(), request); err != nil || result.Outcome != interfaces.OutcomeSucceeded {
		t.Fatalf("only success completes a refund: %+v %v", result, err)
	}
	full := request
	full.FullRefund, full.AmountMinor = true, 0
	fake.on(http.MethodPost, "/v1/refunds", http.StatusCreated, bachsRefundProcessing)
	if _, err = provider.RefundCharge(context.Background(), full); err != nil {
		t.Fatal(err)
	}
	if _, partial := fake.last(http.MethodPost, "/v1/refunds").body["amount"]; partial {
		t.Fatal("a full refund must omit the amount")
	}
}

func TestBachsRefundChargeMarksOnlyPreSubmissionFailuresAsNotSubmitted(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	request := interfaces.RefundRequest{ProviderChargeId: "pay_1", ChargeReference: "chk-ref-1", RefundReference: "refund-1", AmountMinor: 1_000, Currency: "NGN"}
	invalid := request
	invalid.ProviderChargeId = ""
	if _, err := provider.RefundCharge(context.Background(), invalid); !errors.Is(err, interfaces.ErrRefundNotSubmitted) {
		t.Fatalf("a missing charge id is not submitted: %v", err)
	}
	fake.on(http.MethodGet, "/v1/payments/pay_1", http.StatusOK, bachsPayment("succeeded", "750.50", "0.00"))
	wrongCurrency := request
	wrongCurrency.Currency = "USD"
	if _, err := provider.RefundCharge(context.Background(), wrongCurrency); !errors.Is(err, interfaces.ErrRefundNotSubmitted) {
		t.Fatalf("a currency mismatch is not submitted: %v", err)
	}
	tooMuch := request
	tooMuch.AmountMinor = 80_000
	if _, err := provider.RefundCharge(context.Background(), tooMuch); !errors.Is(err, interfaces.ErrRefundNotSubmitted) {
		t.Fatalf("an excessive refund is not submitted: %v", err)
	}
	if len(fake.calls(http.MethodPost, "/v1/refunds")) != 0 {
		t.Fatal("invalid refunds must not be posted")
	}
	fake.on(http.MethodPost, "/v1/refunds", http.StatusServiceUnavailable, `{}`)
	_, err := provider.RefundCharge(context.Background(), request)
	if err == nil || errors.Is(err, interfaces.ErrRefundNotSubmitted) || !errors.Is(err, providerhttp.ErrOutcomeUnknown) {
		t.Fatalf("a failed refund POST is ambiguous, never not-submitted: %v", err)
	}
}

func TestBachsRefundConflictResolvesTheEarlierAttempt(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/payments/pay_1", http.StatusOK, bachsPayment("succeeded", "750.50", "0.00"))
	fake.on(http.MethodPost, "/v1/refunds", http.StatusConflict, `{"detail":"A refund already exists for this charge","error_code":"CONFLICT"}`)
	fake.on(http.MethodGet, "/v1/refunds/by-charge/pay_1", http.StatusOK, bachsRefundProcessing)
	result, err := provider.RefundCharge(context.Background(), interfaces.RefundRequest{ProviderChargeId: "pay_1", RefundReference: "refund-1", AmountMinor: 1_000, Currency: "NGN"})
	if err != nil || result.ProviderRefundId != "rfnd_1" || result.Outcome != interfaces.OutcomePending {
		t.Fatalf("our earlier refund must be recovered: %+v %v", result, err)
	}
	fake.on(http.MethodPost, "/v1/refunds", http.StatusConflict, `{"detail":"A refund already exists for this charge","error_code":"CONFLICT"}`)
	fake.on(http.MethodGet, "/v1/refunds/by-charge/pay_1", http.StatusOK, `{"refund_id":"rfnd_2","charge_id":"pay_1","reference":"someone-else","status":"processing","requested_amount":"10.00","refund_fee_amount":"0.00","fee_bearer":"org"}`)
	var requestError *integrations.ProviderRequestError
	if _, err := provider.RefundCharge(context.Background(), interfaces.RefundRequest{ProviderChargeId: "pay_1", RefundReference: "refund-1", AmountMinor: 1_000, Currency: "NGN"}); !errors.As(err, &requestError) || requestError.StatusCode != http.StatusConflict {
		t.Fatalf("another refund on the charge is a definitive conflict: %v", err)
	}
}

func TestBachsFindRefundByReference(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	lookup := interfaces.RefundLookup{ProviderChargeId: "pay_1", RefundReference: "refund-1"}
	if _, found, err := provider.FindRefundByReference(context.Background(), lookup); err != nil || found {
		t.Fatalf("no refund on the charge: found=%v err=%v", found, err)
	}
	fake.on(http.MethodGet, "/v1/refunds/by-charge/pay_1", http.StatusOK, bachsRefundProcessing)
	result, found, err := provider.FindRefundByReference(context.Background(), lookup)
	if err != nil || !found || result.ProviderRefundId != "rfnd_1" || result.Outcome != interfaces.OutcomePending {
		t.Fatalf("our refund must be found: %+v %v %v", result, found, err)
	}
	if _, _, err := provider.FindRefundByReference(context.Background(), interfaces.RefundLookup{ChargeReference: "chk-ref-1", RefundReference: "refund-1"}); err == nil {
		t.Fatal("a lookup without the verified payment id must fail closed")
	}
	fake.on(http.MethodGet, "/v1/refunds/by-charge/pay_1", http.StatusInternalServerError, `{}`)
	if _, _, err := provider.FindRefundByReference(context.Background(), lookup); err == nil {
		t.Fatal("an unavailable lookup must not report not-found")
	}
}

func TestBachsWebhookVerificationAndNormalization(t *testing.T) {
	_, provider := startBachsFake(t, "")
	parse := func(body string) interfaces.WebhookNotification {
		t.Helper()
		notification, err := provider.VerifyWebhookSignatureAndParse([]byte(body), signBachsWebhook([]byte(body), bachsTestNow))
		if err != nil {
			t.Fatalf("%v: %s", err, body)
		}
		return notification
	}
	charge := parse(`{"id":"evt_1","type":"collection.succeeded","data":{"charge_id":"pay_1","checkout_id":"chk_1","reference":"chk-ref-1","status":"SUCCEEDED","amount":"750.50","currency":"NGN"}}`)
	if charge.Kind != interfaces.WebhookKindCharge || charge.Reference != "chk-ref-1" || charge.ProviderChargeId != "pay_1" || charge.EventKey != "collection.succeeded:evt_1" || charge.AmountMinor != 75_050 {
		t.Fatalf("unexpected charge notification: %+v", charge)
	}
	refund := parse(`{"id":"evt_2","type":"refund.paid","data":{"refund_id":"rfnd_1","charge_id":"pay_1","reference":"refund-1","status":"paid"}}`)
	if refund.Kind != interfaces.WebhookKindRefund || refund.ProviderObjectId != "rfnd_1" || refund.Status != "processed" || refund.Reference != "" {
		t.Fatalf("unexpected refund notification: %+v", refund)
	}
	payout := parse(`{"id":"evt_3","type":"payout.failed","data":{"withdrawal_id":"pay_4X","reference":"wd-1","status":"failed","amount":"500.00","currency":"NGN"}}`)
	if payout.Kind != interfaces.WebhookKindTransfer || payout.Reference != "wd-1" || payout.ProviderObjectId != "pay_4X" {
		t.Fatalf("unexpected payout notification: %+v", payout)
	}
	dispute := parse(`{"id":"evt_4","type":"dispute.updated","data":{"dispute_id":"dsp_1","charge_id":"pay_1","amount":"750.50","currency":"NGN","status":"lost","reason":"fraudulent"}}`)
	if dispute.Kind != interfaces.WebhookKindDispute || dispute.Dispute == nil || dispute.Dispute.Status != "lost" || dispute.Dispute.AmountMinor != 75_050 {
		t.Fatalf("unexpected dispute notification: %+v", dispute)
	}
	cancelled := parse(`{"id":"evt_5","type":"customer.subscription.deleted","data":{"subscription_id":"sub_1","customer":{"customer_id":"cust_1"},"product_id":"prod_1","status":"canceled","current_period_end":"2027-01-01T00:00:00Z"}}`)
	if cancelled.Kind != interfaces.WebhookKindSubscription || cancelled.EventType != "subscription.disable" || cancelled.Subscription == nil ||
		cancelled.Subscription.ProviderSubscriptionId != "sub_1" || cancelled.Subscription.ProviderCustomerId != "cust_1" || cancelled.Subscription.PlanCode != "prod_1" || cancelled.Subscription.CurrentPeriodEndsAt == nil {
		t.Fatalf("unexpected subscription notification: %+v", cancelled)
	}
	invoice := parse(`{"id":"evt_6","type":"invoice.paid","data":{"invoice_id":"inv_1","subscription":{"subscription_id":"sub_1"},"customer":{"customer_id":"cust_1"},"status":"paid","period_end":"2027-02-01T00:00:00Z"}}`)
	if invoice.Kind != interfaces.WebhookKindInvoice || invoice.EventType != "invoice.update" || invoice.Subscription.Status != "active" || invoice.Subscription.CurrentPeriodEndsAt == nil {
		t.Fatalf("unexpected invoice notification: %+v", invoice)
	}
	deposit := parse(`{"id":"evt_7","type":"collection.succeeded","data":{"charge_id":"pay_7","reference":null,"status":"SUCCEEDED","amount":"5000.00","currency":"NGN","payment_method_details":{"bank_transfer":{"virtual_account":{"account_number":"9902847361","type":"permanent"}}}}}`)
	if deposit.Kind != interfaces.WebhookKindWalletFunding || deposit.AccountNumber != "9902847361" || deposit.Reference != "pay_7" {
		t.Fatalf("unexpected deposit notification: %+v", deposit)
	}
	other := parse(`{"id":"evt_8","type":"payment_method.saved","data":{"payment_method_id":"pm_1"}}`)
	if other.Kind != interfaces.WebhookKindOther || other.EventKey == "" {
		t.Fatalf("unexpected other notification: %+v", other)
	}
}

func TestBachsWebhookRejectsForgedStaleAndMalformedDeliveries(t *testing.T) {
	_, provider := startBachsFake(t, "")
	body := []byte(`{"id":"evt_1","type":"collection.succeeded","data":{"charge_id":"pay_1","reference":"chk-ref-1","status":"SUCCEEDED","amount":"750.50","currency":"NGN"}}`)
	headers := signBachsWebhook(body, bachsTestNow)
	tampered := append([]byte(nil), body...)
	tampered[len(tampered)-3] = 'X'
	if _, err := provider.VerifyWebhookSignatureAndParse(tampered, headers); !errors.Is(err, interfaces.ErrInvalidWebhookSignature) {
		t.Fatalf("a changed body must fail: %v", err)
	}
	if _, err := provider.VerifyWebhookSignatureAndParse(body, signBachsWebhook(body, bachsTestNow.Add(-10*60e9))); !errors.Is(err, interfaces.ErrInvalidWebhookSignature) {
		t.Fatalf("a stale delivery must fail: %v", err)
	}
	if _, err := provider.VerifyWebhookSignatureAndParse(body, http.Header{}); !errors.Is(err, interfaces.ErrInvalidWebhookSignature) {
		t.Fatalf("an unsigned delivery must fail: %v", err)
	}
	for _, malformed := range []string{`{`, `{"id":"evt_1","data":{}}`, `{"id":"../evt","type":"collection.succeeded","data":{"charge_id":"pay_1"}}`, `{"id":"evt_1","type":"collection.succeeded","data":{"charge_id":""}}`, `{"id":"evt_1","type":"refund.paid","data":{}}`} {
		if _, err := provider.VerifyWebhookSignatureAndParse([]byte(malformed), signBachsWebhook([]byte(malformed), bachsTestNow)); !errors.Is(err, interfaces.ErrMalformedWebhookPayload) {
			t.Fatalf("malformed payload %s: %v", malformed, err)
		}
	}
}
