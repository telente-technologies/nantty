package integrations_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"nantty/modules/payments/src/interfaces"
)

func TestBachsPayoutCollectionIncludesFeeAndMustBePaid(t *testing.T) {
	for _, test := range []struct {
		name   string
		status string
		amount string
		post   bool
	}{
		{"pending", "pending", "60.00", false},
		{"failed", "failed", "60.00", false},
		{"missing fee", "paid", "10.00", false},
		{"paid", "paid", "60.00", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
 fake.on(http.MethodGet, "/v1/accounts/acct_source", http.StatusOK, `{"id":"acct_source","capabilities":{"platform_transfers":{"status":"active"}}}`)
 fake.on(http.MethodGet, "/v1/accounts/acct_destination", http.StatusOK, `{"id":"acct_destination","capabilities":{"platform_transfers":{"status":"active"}}}`)
 
			fake.on(http.MethodGet, "/v1/payouts/destinations/dst_1", http.StatusOK, bachsUsableDestination)
			fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
			listed := `{"id":"tr_collect","transfer_group":"payout-1","metadata":{"reference":"payout-1","leg":"collect","final":"false"}}`
			fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[`+listed+`],"pagination":{"has_more":false}}`)
			fake.on(http.MethodGet, "/v1/transfers/tr_collect", http.StatusOK, fmt.Sprintf(`{"id":"tr_collect","source":"acct_source","destination":"acct_platform","amount":%q,"currency":"NGN","status":%q,"transfer_group":"payout-1","metadata":{"reference":"payout-1","leg":"collect","final":"false"}}`, test.amount, test.status))
			fake.on(http.MethodPost, "/v1/payouts", http.StatusOK, `{"id":"po_1","status":"processing","amount":"10.00","currency":"NGN","destination":"dst_1","reference":"payout-1"}`)
			result, err := provider.CreateTransfer(context.Background(), interfaces.TransferRequest{SourceWalletRef: "acct_source", RecipientCode: "dst_1", AmountMinor: 1000, FeeMinor: 5000, Currency: "NGN", Reference: "payout-1", LegObserver: &recordingMoneyLegObserver{submittedLegs: map[string]bool{"collect": true}}})
			if len(fake.calls(http.MethodPost, "/v1/transfers")) != 0 || len(fake.calls(http.MethodGet, "/v1/transfers/tr_collect")) != 1 {
				t.Fatal("a previously submitted collection must be read, not sent again")
			}
			if (len(fake.calls(http.MethodPost, "/v1/payouts")) != 0) != test.post {
				t.Fatal("payout sent without a matching paid amount and fee")
			}
			if test.name == "missing fee" && err == nil {
				t.Fatal("a collection missing the fee must not be accepted")
			}
			if test.status == "failed" && (err != nil || result.Outcome != interfaces.OutcomeFailed) {
				t.Fatalf("a verified failed collection must be terminal: %+v %v", result, err)
			}
			if test.name != "missing fee" && (err != nil || result.Outcome != interfaces.OutcomePending) {
				if test.status != "failed" {
					t.Fatalf("unexpected result: %+v %v", result, err)
				}
			}
		})
	}
}

func TestBachsFreshPayoutCollectsAmountAndFeeBeforeSending(t *testing.T) {
	fake, provider := startBachsFake(t, "")
 fake.on(http.MethodGet, "/v1/accounts/acct_source", http.StatusOK, `{"id":"acct_source","capabilities":{"platform_transfers":{"status":"active"}}}`)
 fake.on(http.MethodGet, "/v1/accounts/acct_destination", http.StatusOK, `{"id":"acct_destination","capabilities":{"platform_transfers":{"status":"active"}}}`)
 
	fake.on(http.MethodGet, "/v1/payouts/destinations/dst_1", http.StatusOK, bachsUsableDestination)
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	collection := `{"id":"tr_collect","source":"acct_source","destination":"acct_platform","amount":"60.00","currency":"NGN","status":"paid","transfer_group":"payout-1","metadata":{"reference":"payout-1","leg":"collect","final":"false"}}`
	fake.on(http.MethodPost, "/v1/transfers", http.StatusCreated, collection)
	fake.on(http.MethodGet, "/v1/transfers/tr_collect", http.StatusOK, collection)
	fake.on(http.MethodPost, "/v1/payouts", http.StatusOK, `{"id":"po_1","status":"processing","amount":"10.00","currency":"NGN","destination":"dst_1","reference":"payout-1"}`)
	result, err := provider.CreateTransfer(context.Background(), interfaces.TransferRequest{
		SourceWalletRef: "acct_source", RecipientCode: "dst_1", AmountMinor: 1000,
		FeeMinor: 5000, Currency: "NGN", Reference: "payout-1", LegObserver: &recordingMoneyLegObserver{},
	})
	if err != nil || result.ProviderTransferId != "po_1" || result.Outcome != interfaces.OutcomePending {
		t.Fatalf("new payout must remain pending after a verified gross collection: %+v %v", result, err)
	}
	if len(fake.calls(http.MethodGet, "/v1/transfers")) != 0 || len(fake.calls(http.MethodPost, "/v1/transfers")) != 1 || len(fake.calls(http.MethodGet, "/v1/transfers/tr_collect")) != 1 || len(fake.calls(http.MethodPost, "/v1/payouts")) != 1 {
		t.Fatal("new payout must collect once, read back once and send once without scanning history")
	}
	collect := fake.last(http.MethodPost, "/v1/transfers")
	payout := fake.last(http.MethodPost, "/v1/payouts")
	if collect.body["amount"] != "60.00" || collect.body["destination"] != "self" || collect.header.Get("Idempotency-Key") != "payout-1:collect" {
		t.Fatalf("gross collection must include the fee with a stable key: %+v", collect)
	}
	if payout.body["amount"] != "10.00" || payout.body["destination"] != "dst_1" || payout.header.Get("Idempotency-Key") != "payout-1" {
		t.Fatalf("payout must send only the net amount with a stable key: %+v", payout)
	}
}
