package integrations_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"nantty/modules/payments/src/interfaces"
)

func TestBachsMovementVerificationChecksBothLegs(t *testing.T) {
	for _, destination := range []string{"acct_destination", "acct_other"} {
		t.Run(destination, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
			collect := `{"id":"tr_collect","source":"acct_source","destination":"acct_platform","amount":"10.00","currency":"NGN","status":"paid","transfer_group":"movement-1","metadata":{"reference":"movement-1","leg":"collect","final":"false"}}`
			delivery := fmt.Sprintf(`{"id":"tr_delivery","source":"acct_platform","destination":%q,"amount":"10.00","currency":"NGN","status":"paid","transfer_group":"movement-1","metadata":{"reference":"movement-1","leg":"deliver","final":"true"}}`, destination)
			fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[`+collect+`,`+delivery+`],"pagination":{"has_more":false}}`)
			fake.on(http.MethodGet, "/v1/transfers/tr_collect", http.StatusOK, collect)
			fake.on(http.MethodGet, "/v1/transfers/tr_delivery", http.StatusOK, delivery)
			result, err := provider.VerifyBachsMovement(context.Background(), interfaces.WalletMove{FromAccountRef: "acct_source", ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN", Reference: "movement-1"})
			if destination == "acct_destination" && (err != nil || result.Outcome != interfaces.OutcomeSucceeded) {
				t.Fatalf("matching paid legs: %+v %v", result, err)
			}
			if destination != "acct_destination" && (err == nil || result.Outcome == interfaces.OutcomeSucceeded) {
				t.Fatalf("wrong destination accepted: %+v %v", result, err)
			}
		})
	}
}

func TestBachsMovementVerificationReturnsPendingDeliveryID(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	collect := `{"id":"tr_collect","source":"acct_source","destination":"acct_platform","amount":"10.00","currency":"NGN","status":"paid","transfer_group":"movement-1","metadata":{"reference":"movement-1","leg":"collect","final":"false"}}`
	delivery := `{"id":"tr_delivery","source":"acct_platform","destination":"acct_destination","amount":"10.00","currency":"NGN","status":"processing","transfer_group":"movement-1","metadata":{"reference":"movement-1","leg":"deliver","final":"true"}}`
	fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[`+collect+`,`+delivery+`],"pagination":{"has_more":false}}`)
	fake.on(http.MethodGet, "/v1/transfers/tr_collect", http.StatusOK, collect)
	fake.on(http.MethodGet, "/v1/transfers/tr_delivery", http.StatusOK, delivery)

	result, err := provider.VerifyBachsMovement(context.Background(), interfaces.WalletMove{FromAccountRef: "acct_source", ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN", Reference: "movement-1"})
	if err != nil || result.Outcome != interfaces.OutcomePending || result.ProviderTransferId != "tr_delivery" {
		t.Fatalf("pending delivery must retain its provider id: %+v %v", result, err)
	}
}

func TestBachsPayoutVerificationChecksFinancialContext(t *testing.T) {
	for _, destination := range []string{"dst_1", "dst_other"} {
		t.Run(destination, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
			collect := `{"id":"tr_collect","source":"acct_source","destination":"acct_platform","amount":"60.00","currency":"NGN","status":"paid","transfer_group":"payout-1","metadata":{"reference":"payout-1","leg":"collect","final":"false"}}`
			fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[`+collect+`],"pagination":{"has_more":false}}`)
			fake.on(http.MethodGet, "/v1/transfers/tr_collect", http.StatusOK, collect)
			fake.on(http.MethodGet, "/v1/payouts", http.StatusOK, fmt.Sprintf(`{"items":[{"id":"po_1","status":"completed","amount":"10.00","currency":"NGN","source_currency":"NGN","fee":"50.00","destination":%q,"reference":"payout-1"}]}`, destination))
			fake.on(http.MethodGet, "/v1/payouts/po_1", http.StatusOK, fmt.Sprintf(`{"id":"po_1","status":"completed","amount":"10.00","currency":"NGN","source_currency":"NGN","fee":"50.00","destination":%q,"reference":"payout-1"}`, destination))
			result, err := provider.VerifyBachsPayout(context.Background(), interfaces.TransferRequest{SourceWalletRef: "acct_source", RecipientCode: "dst_1", AmountMinor: 1000, FeeMinor: 5000, Currency: "NGN", Reference: "payout-1"})
			if destination == "dst_1" && (err != nil || result.Outcome != interfaces.OutcomeSucceeded) {
				t.Fatalf("matching payout: %+v %v", result, err)
			}
			if destination != "dst_1" && (err == nil || result.Outcome == interfaces.OutcomeSucceeded) {
				t.Fatalf("wrong destination accepted: %+v %v", result, err)
			}
		})
	}
}
