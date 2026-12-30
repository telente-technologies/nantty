package integrations_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/interfaces"
)

type bachsRoundTrip func(*http.Request) (*http.Response, error)

func (roundTrip bachsRoundTrip) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTrip(request)
}

func TestBachsPaymentReaderUsesScopedLookupAndExactAmounts(t *testing.T) {
	client := &http.Client{Transport: bachsRoundTrip(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodGet || request.URL.String() != "https://sandbox-api.bachs.io/v1/payments/pay_123" {
			t.Fatalf("unexpected request: %s %s", request.Method, request.URL)
		}
		if request.Header.Get("Authorization") != "Bearer test-secret" {
			t.Fatal("payment lookup must authenticate with the configured secret")
		}
		if request.Header.Get("X-Account-Id") != "acct_123" {
			t.Fatal("connected-account lookup must identify the account")
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(
			`{"payment_id":"pay_123","checkout_id":"chk_123","reference":"order_123","status":"underpaid","amount":"75.00","amount_paid":"74.99","amount_remaining":"0.01","currency":"NGN"}`,
		))}, nil
	})}
	reader, err := integrations.NewBachsPaymentReader(integrations.BachsSandbox, "test-secret", integrations.BachsAccountScope{AccountID: "acct_123"}, client)
	if err != nil {
		t.Fatal(err)
	}
	payment, err := reader.GetPayment(context.Background(), "pay_123")
	if err != nil {
		t.Fatal(err)
	}
	if payment.Scope.AccountID != "acct_123" || payment.ID != "pay_123" || payment.CheckoutID != "chk_123" || payment.Reference != "order_123" || payment.Status != "underpaid" || payment.Currency != "NGN" ||
		payment.AmountMinor != 7_500 || payment.PaidMinor == nil || *payment.PaidMinor != 7_499 ||
		payment.RemainingMinor == nil || *payment.RemainingMinor != 1 {
		t.Fatalf("unexpected payment: %+v", payment)
	}
}

func TestBachsPaymentReaderFailsClosedOnInvalidResponses(t *testing.T) {
	for _, response := range []string{
		`{"payment_id":"other","status":"succeeded","amount":"75.00","currency":"NGN"}`,
		`{"payment_id":"pay_123","status":"","amount":"75.00","currency":"NGN"}`,
		`{"payment_id":"pay_123","status":"succeeded","amount":"75.001","currency":"NGN"}`,
		`{"payment_id":"pay_123","status":"succeeded","amount":"1,000.00","currency":"NGN"}`,
		`{"payment_id":"pay_123","status":"succeeded","amount":"75.00","amount_paid":"-1.00","currency":"NGN"}`,
		`{"payment_id":"pay_123","status":"succeeded","amount":"75.00","currency":"ngn"}`,
		`{"payment_id":"pay_123","status":"succeeded","amount":"75.00","currency":"CLP"}`,
		`{"payment_id":"pay_123","checkout_id":"../bad","status":"succeeded","amount":"75.00","currency":"NGN"}`,
		`{"payment_id":"pay_123","status":"succeeded","amount":75,"currency":"NGN"}`,
		`{`,
	} {
		t.Run(response, func(t *testing.T) {
			client := &http.Client{Transport: bachsRoundTrip(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(response))}, nil
			})}
			reader, err := integrations.NewBachsPaymentReader(integrations.BachsLive, "secret", integrations.BachsAccountScope{Platform: true}, client)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := reader.GetPayment(context.Background(), "pay_123"); err == nil {
				t.Fatal("invalid provider data must not be accepted")
			}
		})
	}
}

func TestBachsCheckoutLookupRequiresMatchingReference(t *testing.T) {
	response := `{"checkout_id":"chk_123","reference":"order_123","status":"completed","payment_status":"succeeded","charge":{"payment_id":"pay_123"}}`
	calls := 0
	client := &http.Client{Transport: bachsRoundTrip(func(request *http.Request) (*http.Response, error) {
		calls++
		if request.Method != http.MethodGet || request.URL.String() != "https://sandbox-api.bachs.io/v1/checkout-sessions/chk_123" ||
			request.Header.Get("Authorization") != "Bearer test-secret" || request.Header.Get("X-Account-Id") != "acct_123" {
			t.Fatalf("unexpected checkout request: %s %s", request.Method, request.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(response))}, nil
	})}
	reader, err := integrations.NewBachsPaymentReader(integrations.BachsSandbox, "test-secret", integrations.BachsAccountScope{AccountID: "acct_123"}, client)
	if err != nil {
		t.Fatal(err)
	}
	checkout, err := reader.GetCheckout(context.Background(), "chk_123", "order_123")
	if err != nil || checkout.Scope.AccountID != "acct_123" || checkout.Reference != "order_123" || checkout.Status != "completed" || checkout.PaymentStatus != "succeeded" || checkout.PaymentID != "pay_123" {
		t.Fatalf("unexpected checkout: %+v err=%v", checkout, err)
	}
	response = `{"checkout_id":"chk_123","reference":"order_123","status":"open","payment_status":null,"charge":null}`
	checkout, err = reader.GetCheckout(context.Background(), "chk_123", "order_123")
	if err != nil || checkout.PaymentID != "" || checkout.PaymentStatus != "" {
		t.Fatalf("a checkout without a payment must remain unlinked: %+v err=%v", checkout, err)
	}
	for _, invalid := range []string{
		`{"checkout_id":"other","reference":"order_123","status":"completed"}`,
		`{"checkout_id":"chk_123","reference":"other","status":"completed"}`,
		`{"checkout_id":"chk_123","reference":null,"status":"completed"}`,
		`{"checkout_id":"chk_123","reference":"order_123","status":""}`,
		`{"checkout_id":"chk_123","reference":"order_123","status":"completed","charge":{"payment_id":"../bad"}}`,
		`{`,
	} {
		response = invalid
		if _, err := reader.GetCheckout(context.Background(), "chk_123", "order_123"); err == nil {
			t.Fatalf("invalid checkout response must fail: %s", invalid)
		}
	}
	priorCalls := calls
	if _, err := reader.GetCheckout(context.Background(), "../bad", "order_123"); err == nil {
		t.Fatal("invalid checkout ID must fail")
	}
	if _, err := reader.GetCheckout(context.Background(), "chk_123", ""); err == nil || calls != priorCalls {
		t.Fatal("missing expected reference must fail before making a request")
	}
}

func TestBachsSettlementRequiresExactMatchingPayment(t *testing.T) {
	paid, zero, under, over := int64(7_500), int64(0), int64(7_499), int64(7_501)
	scope := integrations.BachsAccountScope{AccountID: "acct_123"}
	checkout := integrations.BachsCheckout{Scope: scope, ID: "chk_123", Reference: "order_123", Status: "completed", PaymentID: "pay_123"}
	payment := integrations.BachsPayment{Scope: scope, ID: "pay_123", CheckoutID: "chk_123", Reference: "order_123", Status: "succeeded", Currency: "NGN", AmountMinor: paid, PaidMinor: &paid, RemainingMinor: &zero}
	if err := payment.ConfirmExactSettlement(checkout, "NGN", paid); err != nil {
		t.Fatalf("matching settled payment should pass: %v", err)
	}
	for name, modify := range map[string]func(*integrations.BachsPayment, *integrations.BachsCheckout){
		"wrong scope":      func(p *integrations.BachsPayment, _ *integrations.BachsCheckout) { p.Scope.AccountID = "acct_other" },
		"invalid scope":    func(_ *integrations.BachsPayment, c *integrations.BachsCheckout) { c.Scope.Platform = true },
		"wrong checkout":   func(p *integrations.BachsPayment, _ *integrations.BachsCheckout) { p.CheckoutID = "chk_other" },
		"missing checkout": func(p *integrations.BachsPayment, _ *integrations.BachsCheckout) { p.CheckoutID = "" },
		"wrong payment":    func(_ *integrations.BachsPayment, c *integrations.BachsCheckout) { c.PaymentID = "pay_other" },
		"wrong reference":  func(p *integrations.BachsPayment, _ *integrations.BachsCheckout) { p.Reference = "order_other" },
		"open checkout":    func(_ *integrations.BachsPayment, c *integrations.BachsCheckout) { c.Status = "open" },
		"checkout failure": func(_ *integrations.BachsPayment, c *integrations.BachsCheckout) { c.PaymentStatus = "failed" },
		"accepted":         func(p *integrations.BachsPayment, _ *integrations.BachsCheckout) { p.Status = "accepted" },
		"refunded":         func(p *integrations.BachsPayment, _ *integrations.BachsCheckout) { p.Status = "refunded" },
		"wrong currency":   func(p *integrations.BachsPayment, _ *integrations.BachsCheckout) { p.Currency = "USD" },
		"wrong amount":     func(p *integrations.BachsPayment, _ *integrations.BachsCheckout) { p.AmountMinor = under },
		"missing paid":     func(p *integrations.BachsPayment, _ *integrations.BachsCheckout) { p.PaidMinor = nil },
		"underpaid":        func(p *integrations.BachsPayment, _ *integrations.BachsCheckout) { p.PaidMinor = &under },
		"overpaid":         func(p *integrations.BachsPayment, _ *integrations.BachsCheckout) { p.PaidMinor = &over },
		"remaining":        func(p *integrations.BachsPayment, _ *integrations.BachsCheckout) { p.RemainingMinor = &under },
	} {
		t.Run(name, func(t *testing.T) {
			otherPayment, otherCheckout := payment, checkout
			modify(&otherPayment, &otherCheckout)
			if err := otherPayment.ConfirmExactSettlement(otherCheckout, "NGN", paid); err == nil {
				t.Fatal("unconfirmed or mismatched settlement must fail")
			}
		})
	}
	if err := payment.ConfirmExactSettlement(checkout, "NGN", 0); err == nil {
		t.Fatal("zero expected amount must fail")
	}
}

func TestBachsPaymentReaderRejectsInvalidConfigurationAndRedirects(t *testing.T) {
	if _, err := integrations.NewBachsPaymentReader("unknown", "secret", integrations.BachsAccountScope{Platform: true}, nil); err == nil {
		t.Fatal("unknown environments must be rejected")
	}
	if _, err := integrations.NewBachsPaymentReader(integrations.BachsLive, "", integrations.BachsAccountScope{Platform: true}, nil); !errors.Is(err, interfaces.ErrProviderNotConfigured) {
		t.Fatalf("missing credentials must fail explicitly: %v", err)
	}
	for _, scope := range []integrations.BachsAccountScope{
		{},
		{Platform: true, AccountID: "acct_123"},
		{AccountID: "acct_123\r\nX-Account-Id: other"},
	} {
		if _, err := integrations.NewBachsPaymentReader(integrations.BachsLive, "secret", scope, nil); err == nil {
			t.Fatalf("ambiguous or invalid account scope must be rejected: %+v", scope)
		}
	}
	calls := 0
	client := &http.Client{Transport: bachsRoundTrip(func(request *http.Request) (*http.Response, error) {
		calls++
		if request.Header.Get("X-Account-Id") != "" {
			t.Fatal("platform lookup must not set a connected-account header")
		}
		return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {"https://example.com/"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	reader, err := integrations.NewBachsPaymentReader(integrations.BachsLive, "secret", integrations.BachsAccountScope{Platform: true}, client)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reader.GetPayment(context.Background(), "../other"); err == nil || calls != 0 {
		t.Fatal("invalid IDs must be rejected before making a request")
	}
	if _, err := reader.GetPayment(context.Background(), "pay_123"); err == nil || calls != 1 {
		t.Fatal("redirects must not be followed with provider credentials")
	}
}
