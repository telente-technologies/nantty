package integrations_test

import (
	"bytes"
	"context"
	"net/http"
	"testing"

	"nantty/modules/payments/src/integrations"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
)

func TestBachsCheckoutPinsTheServerOwnedCurrency(t *testing.T) {
	for _, currency := range []string{"NGN", "USD"} {
		t.Run(currency, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			fake.on(http.MethodPost, "/v1/checkout-sessions", http.StatusCreated, bachsCheckoutCreated)
			request := bachsChargeRequest()
			request.Currency, request.Channels = currency, []string{"card"}
			if _, err := provider.InitializeCharge(context.Background(), request); err != nil {
				t.Fatal(err)
			}
			sent := fake.last(http.MethodPost, "/v1/checkout-sessions")
			pricing, _ := sent.body["pricing"].(map[string]any)
			if sent.body["billing_currency"] != currency || pricing["currency"] != currency {
				t.Fatalf("checkout must pin the intent currency: %v", sent.body)
			}
		})
	}
}

func TestBachsRecurringCheckoutPinsItsCurrency(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodPost, "/v1/checkout-sessions", http.StatusCreated, bachsCheckoutCreated)
	request := bachsChargeRequest()
	request.Currency, request.PlanCode = "USD", "prod_1"
	if _, err := provider.InitializeCharge(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	if sent := fake.last(http.MethodPost, "/v1/checkout-sessions"); sent.body["billing_currency"] != "USD" {
		t.Fatalf("recurring checkout must pin its currency: %v", sent.body)
	}
}

func TestBachsRefusesUnreconciledCardCorridors(t *testing.T) {
	for _, currency := range []string{"GBP", "EUR", "CAD", "AUD"} {
		fake, provider := startBachsFake(t, "")
		request := bachsChargeRequest()
		request.Currency, request.Channels = currency, []string{"card"}
		if _, err := provider.InitializeCharge(context.Background(), request); err == nil || fake.count() != 0 {
			t.Fatalf("%s must be refused before any provider call: %v", currency, err)
		}
		if methods := integrations.BachsPaymentMethodTypes(currency, []string{"card"}); len(methods) != 0 {
			t.Fatalf("%s must not offer a card method: %v", currency, methods)
		}
	}
}

func TestFakeBachsRejectsCheckoutCurrencySubstitution(t *testing.T) {
	fake := paymentstesting.StartFakeBachs(t)
	for body, want := range map[string]int{
		`{"reference":"r1","customer":{"email":"a@b.co"},"pricing":{"currency":"USD","amount":"10.00","price_type":"fixed"},"billing_currency":"GBP"}`: http.StatusBadRequest,
		`{"reference":"r2","customer":{"email":"a@b.co"},"pricing":{"currency":"USD","amount":"10.00","price_type":"fixed"}}`:                          http.StatusBadRequest,
		`{"reference":"r3","customer":{"email":"a@b.co"},"pricing":{"currency":"USD","amount":"10.00","price_type":"fixed"},"billing_currency":"USD"}`: http.StatusCreated,
	} {
		request, _ := http.NewRequest(http.MethodPost, fake.BaseUrl()+"/v1/checkout-sessions", bytes.NewBufferString(body))
		request.Header.Set("Authorization", "Bearer "+paymentstesting.FakeBachsSecretKey)
		request.Header.Set("Content-Type", "application/json")
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != want {
			t.Fatalf("%s: status %d, want %d", body, response.StatusCode, want)
		}
	}
}
