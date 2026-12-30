package paymentstesting_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"testing"

	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/interfaces"
)

func writeFakeJson(writer http.ResponseWriter, status int, body any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(body)
}

func writeSmokeBachsWebhook(writer http.ResponseWriter, body []byte, headers http.Header) {
	if body == nil {
		writeFakeJson(writer, http.StatusNotFound, map[string]any{"message": "unknown subject"})
		return
	}
	flattened := map[string]string{}
	for name := range headers {
		flattened[name] = headers.Get(name)
	}
	writeFakeJson(writer, http.StatusOK, map[string]any{"body": string(body), "headers": flattened})
}

func queryAmount(request *http.Request, name string) int64 {
	value, _ := strconv.ParseInt(request.URL.Query().Get(name), 10, 64)
	return value
}

func mountBachsSmokeControls(mux *http.ServeMux, fake *paymentstesting.FakeBachs) {
	mux.HandleFunc("POST /__smoke/charges/{reference}/complete", func(writer http.ResponseWriter, request *http.Request) {
		charge := fake.CompleteCheckout(request.PathValue("reference"), queryAmount(request, "amount"), queryAmount(request, "fee"), "card")
		if charge == nil {
			writeSmokeBachsWebhook(writer, nil, nil)
			return
		}
		if request.URL.Query().Get("card") == "decline" {
			fake.DeclineFutureChargesOn(request.PathValue("reference"))
		}
		body, headers := fake.ChargeWebhook(charge)
		writeSmokeBachsWebhook(writer, body, headers)
	})
	mux.HandleFunc("GET /__smoke/checkouts/{checkoutId}", func(writer http.ResponseWriter, request *http.Request) {
		reference := fake.ReferenceForCheckout(request.PathValue("checkoutId"))
		if reference == "" {
			writeFakeJson(writer, http.StatusNotFound, map[string]any{"message": "unknown checkout"})
			return
		}
		writeFakeJson(writer, http.StatusOK, map[string]any{"reference": reference})
	})
	mux.HandleFunc("POST /__smoke/wallets/{nuban}/fund", func(writer http.ResponseWriter, request *http.Request) {
		ref := fake.WalletRefByNuban(request.PathValue("nuban"))
		if ref == "" {
			writeSmokeBachsWebhook(writer, nil, nil)
			return
		}
		body, headers := fake.FundWalletAndSignWebhook(ref, queryAmount(request, "amount"), request.URL.Query().Get("reference"), queryAmount(request, "hint"))
		writeSmokeBachsWebhook(writer, body, headers)
	})
	mux.HandleFunc("POST /__smoke/wallets/{nuban}/{action}", func(writer http.ResponseWriter, request *http.Request) {
		ref := fake.WalletRefByNuban(request.PathValue("nuban"))
		switch request.PathValue("action") {
		case "delete":
			fake.DeleteWalletAtProvider(ref)
		case "debit":
			fake.DebitWalletOutsideLedger(ref, "NGN", queryAmount(request, "amount"))
		default:
			writeFakeJson(writer, http.StatusNotFound, map[string]any{"message": "unknown action"})
			return
		}
		writeFakeJson(writer, http.StatusOK, map[string]any{"accountRef": ref, "balanceMinor": fake.WalletBalance(ref, "NGN")})
	})
	mux.HandleFunc("POST /__smoke/transfers/{reference}/{outcome}", func(writer http.ResponseWriter, request *http.Request) {
		outcome := map[string]interfaces.ProviderOutcome{"successful": interfaces.OutcomeSucceeded, "failed": interfaces.OutcomeFailed}[request.PathValue("outcome")]
		if outcome == "" || !fake.SetPayoutOutcome(request.PathValue("reference"), outcome) {
			writeSmokeBachsWebhook(writer, nil, nil)
			return
		}
		body, headers := fake.TransferWebhook(request.PathValue("reference"))
		writeSmokeBachsWebhook(writer, body, headers)
	})
	mux.HandleFunc("POST /__smoke/main/{currency}/fund", func(writer http.ResponseWriter, request *http.Request) {
		fake.FundMainBalance(request.PathValue("currency"), queryAmount(request, "amount"))
		writeFakeJson(writer, http.StatusOK, map[string]any{"balanceMinor": fake.MainBalanceOf(request.PathValue("currency"))})
	})
	mux.HandleFunc("POST /__smoke/chargebacks/{reference}/open", func(writer http.ResponseWriter, request *http.Request) {
		dispute, opened := fake.OpenChargeback(request.PathValue("reference"), queryAmount(request, "amount"))
		if !opened {
			writeFakeJson(writer, http.StatusNotFound, map[string]any{"message": "no successful charge"})
			return
		}
		writeFakeJson(writer, http.StatusOK, dispute)
	})
	mux.HandleFunc("POST /__smoke/chargebacks/{id}/{outcome}", func(writer http.ResponseWriter, request *http.Request) {
		writeFakeJson(writer, http.StatusOK, fake.ResolveChargeback(request.PathValue("id"), request.PathValue("outcome") == "won"))
	})
	mux.HandleFunc("POST /__smoke/lose-next/{kind}", func(writer http.ResponseWriter, request *http.Request) {
		fake.LoseNextWriteReply(paymentstesting.FakeWriteKind(request.PathValue("kind")))
		writeFakeJson(writer, http.StatusOK, map[string]any{"armed": request.PathValue("kind")})
	})
	mux.HandleFunc("POST /__smoke/rate-limit/{count}", func(writer http.ResponseWriter, request *http.Request) {
		count, _ := strconv.Atoi(request.PathValue("count"))
		fake.SetRateLimitedRequests(count)
		writeFakeJson(writer, http.StatusOK, map[string]any{"rateLimited": count})
	})
	mux.HandleFunc("GET /__smoke/state", func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write(fake.SmokeStateJSON())
	})
}

func TestServeFakeBachsForLocalApiSmoke(t *testing.T) {
	address := os.Getenv("FAKE_BACHS_LISTEN_ADDRESS")
	if address == "" {
		t.Skip("set FAKE_BACHS_LISTEN_ADDRESS to serve the fake Bachs API for the sandbox stack")
	}
	fake := paymentstesting.NewFakeBachs()
	fake.FundMainBalance("NGN", 1_000_000_000)
	mux := http.NewServeMux()
	mountBachsSmokeControls(mux, fake)
	mux.Handle("/", fake)
	t.Logf("fake Bachs listening on %s", address)
	if err := http.ListenAndServe(address, mux); err != nil {
		t.Fatal(err)
	}
}

func TestFakeBachsSmokeControlsSignWebhooks(t *testing.T) {
	fake := paymentstesting.StartFakeBachs(t)
	body, headers := fake.SignWebhook("collection.succeeded", map[string]any{"charge_id": "pay_1"})
	if len(body) == 0 || headers.Get("X-Bachs-Signature") == "" || headers.Get("X-Bachs-Timestamp") == "" {
		t.Fatalf("signed webhook: %s %v", body, headers)
	}
}

func TestFakeBachsPayoutLostReplyAndExactCounts(t *testing.T) {
	fake := paymentstesting.StartFakeBachs(t)
	fake.Accounts["acct_1"] = &paymentstesting.FakeBachsAccount{Id: "acct_1", Balances: map[string]int64{}}
	call := func(method, path, body string) (int, map[string]any) {
		t.Helper()
		request, err := http.NewRequest(method, fake.BaseUrl()+path, bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}

		request.Header.Set("Authorization", "Bearer "+paymentstesting.FakeBachsSecretKey)
		request.Header.Set("Content-Type", "application/json")
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		raw, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		var result map[string]any
		if err := json.Unmarshal(raw, &result); err != nil {
			t.Fatal(err)
		}
		return response.StatusCode, result
	}
	status, destination := call("POST", "/v1/payouts/destinations", `{"account_number":"0123456789","bank_code":"058","currency":"NGN"}`)
	if status != http.StatusCreated || fake.Calls("POST /payouts") != 0 || fake.Calls("POST /payouts/destinations") != 1 {
		t.Fatalf("destination creation must not count as a payout: %d %v", status, destination)
	}
	fake.LoseNextWriteReply(paymentstesting.FakeWritePayout)
	body := `{"destination":"` + destination["id"].(string) + `","amount":"100.00","reference":"wd-1"}`
	if status, _ := call("POST", "/v1/payouts", body); status != http.StatusBadRequest {
		t.Fatalf("insufficient funds: %d", status)
	}
	fake.FundMainBalance("NGN", 50_000)
	status, transfer := call("POST", "/v1/transfers", `{"destination":"acct_1","amount":"10.00","currency":"NGN"}`)
	if status != http.StatusCreated {
		t.Fatalf("collection transfer must not lose the payout reply: %d %v", status, transfer)
	}
	status, found := call("GET", "/v1/transfers/"+transfer["id"].(string), "")
	if status != http.StatusOK || found["id"] != transfer["id"] {
		t.Fatalf("transfer lookup: %d %v", status, found)
	}
	if status, _ := call("GET", "/v1/transfers/tr_missing", ""); status != http.StatusNotFound {
		t.Fatalf("missing transfer: %d", status)
	}
	if status, _ := call("POST", "/v1/payouts", body); status != http.StatusServiceUnavailable {
		t.Fatalf("payout reply must be lost after a successful write: %d", status)
	}
	if fake.Calls("POST /payouts") != 2 || len(fake.Transfers) != 2 || fake.Transfers[1].Kind != "payout" {
		t.Fatalf("unexpected payout calls or movements: %d %+v", fake.Calls("POST /payouts"), fake.Transfers)
	}
	status, payout := call("GET", "/v1/payouts/"+fake.Transfers[1].Id, "")
	if status != http.StatusOK || payout["reference"] != "wd-1" || payout["destination"] != destination["id"] {
		t.Fatalf("payout lookup: %d %v", status, payout)
	}
	if status, _ := call("GET", "/v1/payouts/po_missing", ""); status != http.StatusNotFound {
		t.Fatalf("missing payout: %d", status)
	}
}

func TestFakeBachsDisputeFixtureKeepsChargeAndAmountBound(t *testing.T) {
	fake := paymentstesting.StartFakeBachs(t)
	charge := fake.SeedSuccessfulCharge("purchase-1", 100_000, "NGN")
	fake.SeedSuccessfulCharge("purchase-2", 100_000, "NGN")
	if !fake.SetDisputeForCharge("purchase-1", "dsp_1", "open", 25_000) {
		t.Fatal("seed dispute")
	}
	if fake.SetDisputeForCharge("purchase-2", "dsp_1", "lost", 25_000) || fake.SetDisputeForCharge("purchase-1", "dsp_1", "lost", 50_000) {
		t.Fatal("an existing dispute cannot change its charge or amount")
	}
	if !fake.SetDisputeForCharge("purchase-1", "dsp_1", "lost", 25_000) {
		t.Fatal("resolve dispute")
	}
	dispute, err := fake.NewAdapter().(interface {
		ReadDispute(context.Context, string) (interfaces.ProviderDispute, error)
	}).ReadDispute(context.Background(), "dsp_1")
	if err != nil || dispute.ProviderChargeId != charge.Id || dispute.AmountMinor != 25_000 || dispute.Status != "lost" {
		t.Fatalf("authoritative dispute: %+v %v", dispute, err)
	}
}
