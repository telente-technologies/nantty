package integrations_test

import (
	"context"
	"net/http"
	"testing"

	"nantty/modules/payments/src/interfaces"
)

func TestBachsRecoveredCollectionCannotFundAnotherTransfer(t *testing.T) {
	for _, collection := range []string{
		`{"id":"tr_1","source":"acct_a","destination":"acct_platform","amount":"10.00","currency":"NGN","status":"pending","transfer_group":"move-1","metadata":{"leg":"collect"}}`,
		`{"id":"tr_1","source":"acct_a","destination":"acct_platform","amount":"9.00","currency":"NGN","status":"paid","transfer_group":"move-1","metadata":{"leg":"collect"}}`,
		`{"id":"tr_1","source":"acct_other","destination":"acct_platform","amount":"10.00","currency":"NGN","status":"paid","transfer_group":"move-1","metadata":{"leg":"collect"}}`,
	} {
		t.Run(collection, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[`+collection+`],"pagination":{"has_more":false}}`)
			_, err := provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{
				FromAccountRef: "acct_a", ToBarterId: "acct_b", Reference: "move-1", Currency: "NGN", AmountMinor: 1000,
			})
			if err == nil || len(fake.calls(http.MethodPost, "/v1/transfers")) != 0 {
				t.Fatal("an unconfirmed or mismatched collection must never fund delivery")
			}
		})
	}
}

func TestBachsPayoutRejectsMismatchedResponseDestination(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/payouts/destinations/dst_1", http.StatusOK, bachsUsableDestination)
	fake.on(http.MethodPost, "/v1/payouts", http.StatusOK, `{"id":"po_1","status":"completed","amount":"5000.00","currency":"NGN","destination":"dst_other","reference":"wd-1"}`)
	if _, err := provider.CreateTransfer(context.Background(), bachsTransfer()); err == nil || isDefinitive(err) {
		t.Fatal("a mismatched payout response must remain an uncertain outcome")
	}
}
