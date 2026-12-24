package integrations_test

import (
	"errors"
	"net/http"
	"testing"

	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/interfaces"
)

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
	refund := parse(`{"id":"evt_2","type":"refund.paid","data":{"refund_id":"rfnd_1","charge_id":"pay_1","reference":"refund-1","status":"success"}}`)
	if refund.Kind != interfaces.WebhookKindRefund || refund.ProviderObjectId != "rfnd_1" || refund.Status != "processed" || refund.Reference != "refund-1" {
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

func TestBachsRefundEventsUseDocumentedLifecycle(t *testing.T) {
	for _, tc := range []struct{ event, status, want string }{
		{"refund.created", "processing", "pending"},
		{"refund.paid", "success", "processed"},
		{"refund.failed", "failed", "failed"},
		{"refund.created", "success", "pending"},
	} {
		body := []byte(`{"id":"evt_1","type":"` + tc.event + `","organization_id":"acct_1","data":{"refund_id":"rfnd_1","charge_id":"ch_1","reference":"refund_1","status":"` + tc.status + `","requested_amount":"10.00","refunded_amount":null}}`)
		got, err := integrations.ParseBachsWebhook(body)
		if err != nil || got.Status != tc.want || got.Reference != "refund_1" || got.ProviderChargeId != "ch_1" {
			t.Fatalf("%s: %+v, %v", tc.event, got, err)
		}
	}
}
