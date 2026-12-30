package integrations_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/integrations/providerHttp"
	"nantty/modules/payments/src/interfaces"
)


func refundableBachsPayment(status, paid, remaining string) string {
	return strings.Replace(bachsPayment(status, paid, remaining), `"payment_id":`, `"is_refundable":true,"payment_id":`, 1)
}

const bachsRefundProcessing = `{"refund_id":"rfnd_1","charge_id":"pay_1","reference":"refund-1","status":"processing","requested_amount":"10.00","refunded_amount":null,"refund_fee_amount":"0.00","fee_bearer":"org"}`

func TestBachsRefundChargeIsIdempotentAndPendingUntilSuccess(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/payments/pay_1", http.StatusOK, refundableBachsPayment("succeeded", "750.50", "0.00"))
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
	fake.on(http.MethodGet, "/v1/payments/pay_1", http.StatusOK, refundableBachsPayment("succeeded", "750.50", "0.00"))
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
	fake.on(http.MethodGet, "/v1/payments/pay_1", http.StatusOK, refundableBachsPayment("succeeded", "750.50", "0.00"))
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
