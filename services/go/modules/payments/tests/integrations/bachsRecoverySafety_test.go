package integrations_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"nantty/modules/payments/src/interfaces"
)

func TestBachsDuplicateCollectionIsAmbiguous(t *testing.T) {
	fake, provider := startBachsFake(t, "")
 fake.on(http.MethodGet, "/v1/accounts/acct_source", http.StatusOK, `{"id":"acct_source","capabilities":{"platform_transfers":{"status":"active"}}}`)
 fake.on(http.MethodGet, "/v1/accounts/acct_destination", http.StatusOK, `{"id":"acct_destination","capabilities":{"platform_transfers":{"status":"active"}}}`)
 
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	transfer := `{"id":"tr_1","transfer_group":"movement-1","metadata":{"leg":"collect"}}`
	fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[`+transfer+`,`+strings.Replace(transfer, "tr_1", "tr_2", 1)+`],"pagination":{"has_more":false}}`)
	_, err := provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{
		FromAccountRef: "acct_source", ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN", Reference: "movement-1",
		LegObserver: &recordingMoneyLegObserver{submitted: true},
	})
	if err == nil || isDefinitive(err) || len(fake.calls(http.MethodPost, "/v1/transfers")) != 0 {
		t.Fatalf("duplicate collection must remain ambiguous: %v", err)
	}
}

func TestBachsRejectsDeliveryResponseWithWrongDestination(t *testing.T) {
	fake, provider := startBachsFake(t, "")
 fake.on(http.MethodGet, "/v1/accounts/acct_source", http.StatusOK, `{"id":"acct_source","capabilities":{"platform_transfers":{"status":"active"}}}`)
 fake.on(http.MethodGet, "/v1/accounts/acct_destination", http.StatusOK, `{"id":"acct_destination","capabilities":{"platform_transfers":{"status":"active"}}}`)
 
	fake.on(http.MethodGet, "/v1/accounts/acct_destination", http.StatusOK, `{"id":"acct_destination","capabilities":{"platform_transfers":{"status":"active"}}}`)
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[],"pagination":{"has_more":false}}`)
	fake.on(http.MethodPost, "/v1/transfers", http.StatusCreated, `{"id":"tr_1","source":"acct_platform","destination":"acct_other","amount":"10.00","currency":"NGN","transfer_group":"movement-1","metadata":{"reference":"movement-1","leg":"deliver","final":"true"}}`)
	_, err := provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{FromPlatformBalance: true, ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN", Reference: "movement-1"})
	if err == nil || isDefinitive(err) {
		t.Fatalf("mismatched delivery must remain ambiguous: %v", err)
	}
}

func TestBachsTransferRecoveryBeyondTwentyPages(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	delivery := `{"id":"tr_delivery","source":"acct_platform","destination":"acct_destination","amount":"10.00","currency":"NGN","status":"paid","transfer_group":"movement-pages","metadata":{"reference":"movement-pages","leg":"deliver","final":"true"}}`
	fake.on(http.MethodGet, "/v1/transfers/tr_delivery", http.StatusOK, delivery)
	pages := make([]bachsReply, 0, 22)
	for index := 0; index < 21; index++ {
		pages = append(pages, bachsReply{status: http.StatusOK, body: fmt.Sprintf(`{"items":[{"id":"tr_%d"}],"pagination":{"has_more":true}}`, index)})
	}
	pages = append(pages, bachsReply{status: http.StatusOK, body: `{"items":[` + delivery + `],"pagination":{"has_more":false}}`})
	fake.onSequence(http.MethodGet, "/v1/transfers", pages...)
	result, err := provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{
		FromPlatformBalance: true, ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN",
		Reference: "movement-pages", LegObserver: &recordingMoneyLegObserver{submitted: true},
	})
	if err != nil || result.Outcome != interfaces.OutcomeSucceeded || result.ProviderTransferId != "tr_delivery" {
		t.Fatalf("expected recovered delivery after older pages: %+v %v", result, err)
	}
	if len(fake.calls(http.MethodPost, "/v1/transfers")) != 0 {
		t.Fatal("recovery must not submit another transfer")
	}
}

func TestBachsTransferRecoveryRejectsBrokenPagination(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[],"pagination":{"has_more":true}}`)
	_, err := provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{
		FromPlatformBalance: true, ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN",
		Reference: "movement-broken", LegObserver: &recordingMoneyLegObserver{submitted: true},
	})
	if err == nil || len(fake.calls(http.MethodPost, "/v1/transfers")) != 0 {
		t.Fatal("incomplete history must not authorize a transfer")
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
