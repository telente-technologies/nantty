package integrations_test

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strings"
	"testing"

	"nantty/modules/payments/src/interfaces"
)

func TestBachsCollectionRequiresAuthoritativePaidMatchingTransfer(t *testing.T) {
	for _, test := range []struct {
		name        string
		status      string
		source      string
		destination string
		amount      string
		leg         string
		final       string
		deliver     bool
	}{
		{"pending", "pending", "acct_source", "acct_platform", "10.00", "collect", "false", false},
		{"paid", "paid", "acct_source", "acct_platform", "10.00", "collect", "false", true},
		{"wrong source", "paid", "acct_other", "acct_platform", "10.00", "collect", "false", false},
		{"wrong destination", "paid", "acct_source", "acct_other", "10.00", "collect", "false", false},
		{"wrong amount", "paid", "acct_source", "acct_platform", "9.00", "collect", "false", false},
		{"wrong leg", "paid", "acct_source", "acct_platform", "10.00", "deliver", "false", false},
		{"wrong final", "paid", "acct_source", "acct_platform", "10.00", "collect", "true", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
			listed := `{"id":"tr_collect","source":"acct_source","destination":"acct_platform","amount":"10.00","currency":"NGN","status":"pending","transfer_group":"movement-1","metadata":{"reference":"movement-1","leg":"collect","final":"false"}}`
			fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[`+listed+`],"pagination":{"has_more":false}}`)
			read := fmt.Sprintf(`{"id":"tr_collect","source":%q,"destination":%q,"amount":%q,"currency":"NGN","status":%q,"transfer_group":"movement-1","metadata":{"reference":"movement-1","leg":%q,"final":%q}}`, test.source, test.destination, test.amount, test.status, test.leg, test.final)
			fake.on(http.MethodGet, "/v1/transfers/tr_collect", http.StatusOK, read)
			fake.on(http.MethodPost, "/v1/transfers", http.StatusCreated, `{"id":"tr_delivery","source":"acct_platform","destination":"acct_destination","amount":"10.00","currency":"NGN","transfer_group":"movement-1","metadata":{"reference":"movement-1","leg":"deliver","final":"true"}}`)
			result, err := provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{FromAccountRef: "acct_source", ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN", Reference: "movement-1"})
			if test.deliver && (err != nil || result.ProviderTransferId != "tr_delivery") {
				t.Fatalf("paid collection should allow delivery: %+v %v", result, err)
			}
			if !test.deliver && len(fake.calls(http.MethodPost, "/v1/transfers")) != 0 {
				t.Fatalf("delivery was sent for %s", test.name)
			}
			if test.name == "pending" && (err != nil || result.Outcome != interfaces.OutcomePending) {
				t.Fatalf("pending collection must remain pending: %+v %v", result, err)
			}
			if test.name != "pending" && !test.deliver && err == nil {
				t.Fatal("mismatched collection must not be accepted")
			}
		})
	}
}

func TestBachsPayoutRejectsUnsupportedBankDetailsBeforeCalls(t *testing.T) {
	for _, request := range []interfaces.TransferRequest{
		{RecipientCode: "dst_1", AmountMinor: 1000, Currency: "NGN", Reference: "payout-1", BranchCode: "branch"},
		{AmountMinor: 1000, Currency: "USD", Reference: "payout-2", BankCode: "123", AccountNumber: "123456"},
		{RecipientCode: "dst_1", AmountMinor: math.MaxInt64, FeeMinor: 1, Currency: "NGN", Reference: "payout-3"},
	} {
		fake, provider := startBachsFake(t, "")
		_, err := provider.CreateTransfer(context.Background(), request)
		if err == nil || !isDefinitive(err) || fake.count() != 0 {
			t.Fatalf("unsupported details must be refused before provider calls: %v", err)
		}
	}
}

func TestBachsPayoutCollectionIncludesFeeAndMustBePaid(t *testing.T) {
	for _, test := range []struct {
		name   string
		status string
		amount string
		post   bool
	}{
		{"pending", "pending", "60.00", false},
		{"missing fee", "paid", "10.00", false},
		{"paid", "paid", "60.00", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			fake.on(http.MethodGet, "/v1/payouts/destinations/dst_1", http.StatusOK, bachsUsableDestination)
			fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
			listed := `{"id":"tr_collect","transfer_group":"payout-1","metadata":{"reference":"payout-1","leg":"collect","final":"false"}}`
			fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[`+listed+`],"pagination":{"has_more":false}}`)
			fake.on(http.MethodGet, "/v1/transfers/tr_collect", http.StatusOK, fmt.Sprintf(`{"id":"tr_collect","source":"acct_source","destination":"acct_platform","amount":%q,"currency":"NGN","status":%q,"transfer_group":"payout-1","metadata":{"reference":"payout-1","leg":"collect","final":"false"}}`, test.amount, test.status))
			fake.on(http.MethodPost, "/v1/payouts", http.StatusOK, `{"id":"po_1","status":"processing","amount":"10.00","currency":"NGN","destination":"dst_1","reference":"payout-1"}`)
			result, err := provider.CreateTransfer(context.Background(), interfaces.TransferRequest{SourceWalletRef: "acct_source", RecipientCode: "dst_1", AmountMinor: 1000, FeeMinor: 5000, Currency: "NGN", Reference: "payout-1"})
			if (len(fake.calls(http.MethodPost, "/v1/payouts")) != 0) != test.post {
				t.Fatal("payout sent without a matching paid amount and fee")
			}
			if test.name == "missing fee" && err == nil {
				t.Fatal("a collection missing the fee must not be accepted")
			}
			if test.name != "missing fee" && (err != nil || result.Outcome != interfaces.OutcomePending) {
				t.Fatalf("unexpected result: %+v %v", result, err)
			}
		})
	}
}

func TestBachsDuplicateCollectionIsAmbiguous(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	transfer := `{"id":"tr_1","transfer_group":"movement-1","metadata":{"leg":"collect"}}`
	fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[`+transfer+`,`+strings.Replace(transfer, "tr_1", "tr_2", 1)+`],"pagination":{"has_more":false}}`)
	_, err := provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{FromAccountRef: "acct_source", ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN", Reference: "movement-1"})
	if err == nil || isDefinitive(err) || len(fake.calls(http.MethodPost, "/v1/transfers")) != 0 {
		t.Fatalf("duplicate collection must remain ambiguous: %v", err)
	}
}

func TestBachsRejectsDeliveryResponseWithWrongDestination(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	fake.on(http.MethodPost, "/v1/transfers", http.StatusCreated, `{"id":"tr_1","source":"acct_platform","destination":"acct_other","amount":"10.00","currency":"NGN","transfer_group":"movement-1","metadata":{"reference":"movement-1","leg":"deliver","final":"true"}}`)
	_, err := provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{FromPlatformBalance: true, ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN", Reference: "movement-1"})
	if err == nil || isDefinitive(err) {
		t.Fatalf("mismatched delivery must remain ambiguous: %v", err)
	}
}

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
