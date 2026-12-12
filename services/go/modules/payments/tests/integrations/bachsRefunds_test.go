package integrations_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"nantty/modules/payments/src/integrations"
)

func TestBachsRefundLookupKeepsProcessingAndExactAmounts(t *testing.T) {
	response := `{"refund_id":"ref_123","charge_id":"pay_123","reference":"refund_123","status":"processing","requested_amount":"75.50","refunded_amount":null,"refund_fee_amount":"0.25","fee_bearer":"org"}`
	client := &http.Client{Transport: bachsRoundTrip(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodGet || request.URL.String() != "https://sandbox-api.bachs.io/v1/refunds/ref_123" ||
			request.Header.Get("Authorization") != "Bearer test-secret" || request.Header.Get("X-Account-Id") != "acct_123" {
			t.Fatalf("unexpected refund request: %s %s", request.Method, request.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(response))}, nil
	})}
	reader, err := integrations.NewBachsPaymentReader(integrations.BachsSandbox, "test-secret", integrations.BachsAccountScope{AccountID: "acct_123"}, client)
	if err != nil {
		t.Fatal(err)
	}
	refund, err := reader.GetRefund(context.Background(), "ref_123", "pay_123", "refund_123", "NGN")
	if err != nil || refund.Scope.AccountID != "acct_123" || refund.Status != "processing" ||
		refund.RequestedAmountMinor != 7_550 || refund.RefundedAmountMinor != nil || refund.FeeMinor != 25 || refund.FeeBearer != "org" {
		t.Fatalf("unexpected refund: %+v err=%v", refund, err)
	}
	response = `{"refund_id":"ref_123","charge_id":"pay_123","reference":"refund_123","status":"success","requested_amount":"75.50","refunded_amount":"75.25","refund_fee_amount":"0.25","fee_bearer":"customer"}`
	refund, err = reader.GetRefund(context.Background(), "ref_123", "pay_123", "refund_123", "NGN")
	if err != nil || refund.RefundedAmountMinor == nil || *refund.RefundedAmountMinor != 7_525 || refund.FeeBearer != "customer" {
		t.Fatalf("refund and fee must be kept separate: %+v err=%v", refund, err)
	}
}

func TestBachsRefundLookupRejectsMismatchesAndInvalidAmounts(t *testing.T) {
	for _, response := range []string{
		`{"refund_id":"other","charge_id":"pay_123","reference":"refund_123","status":"success","requested_amount":"75","refund_fee_amount":"0","fee_bearer":"org"}`,
		`{"refund_id":"ref_123","charge_id":"other","reference":"refund_123","status":"success","requested_amount":"75","refund_fee_amount":"0","fee_bearer":"org"}`,
		`{"refund_id":"ref_123","charge_id":"pay_123","reference":"other","status":"success","requested_amount":"75","refund_fee_amount":"0","fee_bearer":"org"}`,
		`{"refund_id":"ref_123","charge_id":"pay_123","reference":"refund_123","status":"success","requested_amount":"0","refund_fee_amount":"0","fee_bearer":"org"}`,
		`{"refund_id":"ref_123","charge_id":"pay_123","reference":"refund_123","status":"success","requested_amount":"75.001","refund_fee_amount":"0","fee_bearer":"org"}`,
		`{"refund_id":"ref_123","charge_id":"pay_123","reference":"refund_123","status":"success","requested_amount":"75","refund_fee_amount":"-1","fee_bearer":"org"}`,
		`{"refund_id":"ref_123","charge_id":"pay_123","reference":"refund_123","status":"success","requested_amount":"75","refund_fee_amount":"0","fee_bearer":"unknown"}`,
	} {
		t.Run(response, func(t *testing.T) {
			client := &http.Client{Transport: bachsRoundTrip(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(response))}, nil
			})}
			reader, err := integrations.NewBachsPaymentReader(integrations.BachsLive, "secret", integrations.BachsAccountScope{Platform: true}, client)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := reader.GetRefund(context.Background(), "ref_123", "pay_123", "refund_123", "NGN"); err == nil {
				t.Fatal("invalid refund data must fail closed")
			}
		})
	}
}

func TestBachsRefundLookupRejectsInvalidInputsBeforeSending(t *testing.T) {
	calls := 0
	client := &http.Client{Transport: bachsRoundTrip(func(*http.Request) (*http.Response, error) {
		calls++
		return nil, nil
	})}
	reader, err := integrations.NewBachsPaymentReader(integrations.BachsLive, "secret", integrations.BachsAccountScope{Platform: true}, client)
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][4]string{
		{"../bad", "pay_123", "refund_123", "NGN"},
		{"ref_123", "../bad", "refund_123", "NGN"},
		{"ref_123", "pay_123", "", "NGN"},
		{"ref_123", "pay_123", "refund_123", "EUR"},
	} {
		if _, err := reader.GetRefund(context.Background(), args[0], args[1], args[2], args[3]); err == nil {
			t.Fatalf("invalid refund lookup must fail: %v", args)
		}
	}
	if calls != 0 {
		t.Fatal("invalid refund lookups must not reach the provider")
	}
}
