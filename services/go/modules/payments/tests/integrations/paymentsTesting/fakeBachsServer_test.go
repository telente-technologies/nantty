package paymentstesting_test

import (
	"encoding/json"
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
