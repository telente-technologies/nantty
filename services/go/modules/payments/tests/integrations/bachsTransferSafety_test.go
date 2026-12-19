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

type recordingMoneyLegObserver struct {
	statuses      []string
	submitted     bool
	submittedLegs map[string]bool
}

func (observer *recordingMoneyLegObserver) BeforeMoneyLeg(context.Context, interfaces.ProviderMoneyLeg) (int, error) {
	return 1, nil
}

func (observer *recordingMoneyLegObserver) BeginMoneyLegSubmission(_ context.Context, intent interfaces.ProviderMoneyLeg, _ int) error {
	if observer.submittedLegs == nil {
		observer.submittedLegs = make(map[string]bool)
	}
	observer.submittedLegs[intent.Leg] = true
	return nil
}

func (observer *recordingMoneyLegObserver) AfterMoneyLeg(_ context.Context, _ interfaces.ProviderMoneyLeg, _ string, status, _ string) error {
	observer.statuses = append(observer.statuses, status)
	return nil
}

func (*recordingMoneyLegObserver) MoneyLegProviderID(context.Context, interfaces.ProviderMoneyLeg) (string, error) {
	return "", nil
}

func (observer *recordingMoneyLegObserver) MoneyLegSubmitted(_ context.Context, intent interfaces.ProviderMoneyLeg) (bool, error) {
	return observer.submitted || observer.submittedLegs[intent.Leg], nil
}

func TestBachsCollectionOutcomeComesFromAuthoritativeReadAndNewIntentsSkipHistoryScan(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	fake.on(http.MethodPost, "/v1/transfers", http.StatusCreated,
		`{"id":"tr_collect","source":"acct_source","destination":"acct_platform","amount":"10.00","currency":"NGN","status":"paid","transfer_group":"movement-authority","metadata":{"reference":"movement-authority","leg":"collect","final":"false"}}`)
	fake.on(http.MethodGet, "/v1/transfers/tr_collect", http.StatusOK,
		`{"id":"tr_collect","source":"acct_source","destination":"acct_platform","amount":"10.00","currency":"NGN","status":"failed","transfer_group":"movement-authority","metadata":{"reference":"movement-authority","leg":"collect","final":"false"}}`)
	observer := &recordingMoneyLegObserver{}
	result, err := provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{
		FromAccountRef: "acct_source", ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN", Reference: "movement-authority", LegObserver: observer,
	})
	if err != nil || result.Outcome != interfaces.OutcomeFailed || len(fake.calls(http.MethodPost, "/v1/transfers")) != 1 {
		t.Fatalf("a collection must use the read-back status and must not deliver after a failed read: %+v %v", result, err)
	}
	if len(fake.calls(http.MethodGet, "/v1/transfers")) != 0 {
		t.Fatal("a new unsubmitted intent must not scan unbounded transfer history")
	}
	if len(observer.statuses) != 1 || observer.statuses[0] != "failed" {
		t.Fatalf("only the authoritative collection status should be persisted: %v", observer.statuses)
	}
}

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
			fake.on(http.MethodGet, "/v1/accounts/acct_destination", http.StatusOK, `{"id":"acct_destination","capabilities":{"platform_transfers":{"status":"active"}}}`)
			listed := `{"id":"tr_collect","source":"acct_source","destination":"acct_platform","amount":"10.00","currency":"NGN","status":"pending","transfer_group":"movement-1","metadata":{"reference":"movement-1","leg":"collect","final":"false"}}`
			fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[`+listed+`],"pagination":{"has_more":false}}`)
			read := fmt.Sprintf(`{"id":"tr_collect","source":%q,"destination":%q,"amount":%q,"currency":"NGN","status":%q,"transfer_group":"movement-1","metadata":{"reference":"movement-1","leg":%q,"final":%q}}`, test.source, test.destination, test.amount, test.status, test.leg, test.final)
			fake.on(http.MethodGet, "/v1/transfers/tr_collect", http.StatusOK, read)
			fake.on(http.MethodPost, "/v1/transfers", http.StatusCreated, `{"id":"tr_delivery","source":"acct_platform","destination":"acct_destination","amount":"10.00","currency":"NGN","transfer_group":"movement-1","metadata":{"reference":"movement-1","leg":"deliver","final":"true"}}`)
			result, err := provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{
				FromAccountRef: "acct_source", ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN", Reference: "movement-1",
				LegObserver: &recordingMoneyLegObserver{submitted: true},
			})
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
		{"failed", "failed", "60.00", false},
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

func TestBachsFailedCollectionNeverSendsDelivery(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	collection := `{"id":"tr_collect","source":"acct_source","destination":"acct_platform","amount":"10.00","currency":"NGN","status":"failed","transfer_group":"movement-failed","metadata":{"reference":"movement-failed","leg":"collect","final":"false"}}`
	fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[`+collection+`],"pagination":{"has_more":false}}`)
	fake.on(http.MethodGet, "/v1/transfers/tr_collect", http.StatusOK, collection)
	result, err := provider.MoveBetweenWallets(context.Background(), interfaces.WalletMove{
		FromAccountRef: "acct_source", ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN", Reference: "movement-failed",
		LegObserver: &recordingMoneyLegObserver{submitted: true},
	})
	if err != nil || result.Outcome != interfaces.OutcomeFailed || len(fake.calls(http.MethodPost, "/v1/transfers")) != 0 {
		t.Fatalf("a failed collection must not trigger delivery: %+v %v", result, err)
	}
}

func TestBachsMovementResumesDeliveryAfterLostReply(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/accounts/acct_destination", http.StatusOK, `{"id":"acct_destination","capabilities":{"platform_transfers":{"status":"active"}}}`)
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	collection := `{"id":"tr_collect","source":"acct_source","destination":"acct_platform","amount":"10.00","currency":"NGN","status":"paid","transfer_group":"movement-resume","metadata":{"reference":"movement-resume","leg":"collect","final":"false"}}`
	fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[`+collection+`],"pagination":{"has_more":false}}`)
	fake.on(http.MethodGet, "/v1/transfers/tr_collect", http.StatusOK, collection)
	delivery := `{"id":"tr_delivery","source":"acct_platform","destination":"acct_destination","amount":"10.00","currency":"NGN","status":"paid","transfer_group":"movement-resume","metadata":{"reference":"movement-resume","leg":"deliver","final":"true"}}`
	fake.onSequence(http.MethodPost, "/v1/transfers",
		bachsReply{status: http.StatusGatewayTimeout, body: `{"detail":"reply lost"}`},
		bachsReply{status: http.StatusCreated, body: delivery},
	)
	move := interfaces.WalletMove{
		FromAccountRef: "acct_source", ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN", Reference: "movement-resume",
		LegObserver: &recordingMoneyLegObserver{},
	}
	if _, err := provider.MoveBetweenWallets(context.Background(), move); err == nil {
		t.Fatal("the first delivery reply should be ambiguous")
	}
	result, err := provider.MoveBetweenWallets(context.Background(), move)
	if err != nil || result.Outcome != interfaces.OutcomeSucceeded || result.ProviderTransferId != "tr_delivery" {
		t.Fatalf("the paid collection should resume delivery: %+v %v", result, err)
	}
	posts := fake.calls(http.MethodPost, "/v1/transfers")
	if len(posts) != 2 || posts[0].header.Get("Idempotency-Key") != "movement-resume:deliver" ||
		posts[1].header.Get("Idempotency-Key") != posts[0].header.Get("Idempotency-Key") {
		t.Fatalf("delivery retries must preserve the same idempotency key: %+v", posts)
	}
}

func TestBachsNewDeliveryIntentSkipsTransferHistory(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	fake.on(http.MethodPost, "/v1/transfers", http.StatusCreated,
		`{"id":"tr_delivery","source":"acct_platform","destination":"acct_destination","amount":"10.00","currency":"NGN","status":"paid","transfer_group":"movement-new","metadata":{"reference":"movement-new","leg":"deliver","final":"true"}}`)
	move := interfaces.WalletMove{
		FromPlatformBalance: true, ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN", Reference: "movement-new",
		LegObserver: &recordingMoneyLegObserver{},
	}
	result, err := provider.MoveBetweenWallets(context.Background(), move)
	if err != nil || result.Outcome != interfaces.OutcomeSucceeded || len(fake.calls(http.MethodGet, "/v1/transfers")) != 0 {
		t.Fatalf("a new delivery must submit without scanning transfer history: %+v %v", result, err)
	}
}

func TestBachsSubmittedDeliveryIntentScansForProviderRecovery(t *testing.T) {
	fake, provider := startBachsFake(t, "")
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	delivery := `{"id":"tr_delivery","source":"acct_platform","destination":"acct_destination","amount":"10.00","currency":"NGN","status":"paid","transfer_group":"movement-recovery","metadata":{"reference":"movement-recovery","leg":"deliver","final":"true"}}`
	fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[`+delivery+`],"pagination":{"has_more":false}}`)
	fake.on(http.MethodGet, "/v1/transfers/tr_delivery", http.StatusOK, delivery)
	move := interfaces.WalletMove{
		FromPlatformBalance: true, ToBarterId: "acct_destination", AmountMinor: 1000, Currency: "NGN", Reference: "movement-recovery",
		LegObserver: &recordingMoneyLegObserver{submitted: true},
	}
	result, err := provider.MoveBetweenWallets(context.Background(), move)
	if err != nil || result.Outcome != interfaces.OutcomeSucceeded || len(fake.calls(http.MethodPost, "/v1/transfers")) != 0 {
		t.Fatalf("a submitted movement must reconcile its existing provider leg: %+v %v", result, err)
	}
}

func TestBachsCompensationOutcomesAreReadByLegBeforeReuse(t *testing.T) {
	for _, status := range []string{"pending", "paid", "failed"} {
		t.Run(status, func(t *testing.T) {
			fake, provider := startBachsFake(t, "")
			fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
			compensation := fmt.Sprintf(`{"id":"tr_compensate","source":"acct_platform","destination":"acct_source","amount":"60.00","currency":"NGN","status":%q,"transfer_group":"payout-comp","metadata":{"reference":"payout-comp","leg":"compensate","final":"true"}}`, status)
			fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[`+compensation+`],"pagination":{"has_more":false}}`)
			fake.on(http.MethodGet, "/v1/transfers/tr_compensate", http.StatusOK, compensation)
			move := interfaces.WalletMove{
				OperationType: "payout", FromAccountRef: "acct_source", FromPlatformBalance: true, ToBarterId: "acct_source",
				AmountMinor: 6000, FeeMinor: 5000, Currency: "NGN", Reference: "payout-comp", Leg: "compensate",
				LegObserver: &recordingMoneyLegObserver{submitted: true},
			}
			result, err := provider.MoveBetweenWallets(context.Background(), move)
			if err != nil || len(fake.calls(http.MethodPost, "/v1/transfers")) != 0 {
				t.Fatalf("existing compensation must be reconciled, not reissued: %+v %v", result, err)
			}
			expected := interfaces.OutcomePending
			if status == "paid" {
				expected = interfaces.OutcomeSucceeded
			} else if status == "failed" {
				expected = interfaces.OutcomeFailed
			}
			if result.Outcome != expected || result.ProviderTransferId != "tr_compensate" {
				t.Fatalf("unexpected compensation outcome: %+v", result)
			}
		})
	}
}

func TestBachsDuplicateCollectionIsAmbiguous(t *testing.T) {
	fake, provider := startBachsFake(t, "")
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
	fake.on(http.MethodGet, "/v1/accounts/acct_destination", http.StatusOK, `{"id":"acct_destination","capabilities":{"platform_transfers":{"status":"active"}}}`)
	fake.on(http.MethodGet, "/v1/balances", http.StatusOK, `{"account_id":"acct_platform"}`)
	fake.on(http.MethodGet, "/v1/transfers", http.StatusOK, `{"items":[],"pagination":{"has_more":false}}`)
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
