package integrations

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestFindTransferLegBeyondFirstTwentyPages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/transfers" || r.URL.Query().Get("connected_account_id") != "acct_test" {
			t.Errorf("unexpected request %s", r.URL)
		}
		offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
		if err != nil {
			t.Error(err)
			return
		}
		items := make([]map[string]any, 100)
		for i := range items {
			id := offset+i
			items[i] = map[string]any{"id": fmt.Sprintf("tr_%d", id)}
			if id == 2101 {
				items[i]["metadata"] = map[string]string{"reference": "wanted", "leg": "deliver"}
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"items": items, "pagination": map[string]bool{"has_more": offset < 2100}})
	}))
	t.Cleanup(server.Close)
	provider, err := NewBachsProvider(BachsSettings{Environment: BachsSandbox, SecretKey: "sk_sandbox_test", BaseUrl: server.URL, SupportedCurrencies: []string{"NGN"}})
	if err != nil {
		t.Fatal(err)
	}
	transfer, found, err := provider.findTransferLeg(context.Background(), "acct_test", "wanted", "deliver")
	if err != nil || !found || transfer.ID != "tr_2101" {
		t.Fatalf("transfer=%s found=%t err=%v", transfer.ID, found, err)
	}
}

func TestFindTransferLegRejectsBrokenPagination(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}, "pagination": map[string]bool{"has_more": true}})
	}))
	t.Cleanup(server.Close)
	provider, err := NewBachsProvider(BachsSettings{Environment: BachsSandbox, SecretKey: "sk_sandbox_test", BaseUrl: server.URL, SupportedCurrencies: []string{"NGN"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := provider.findTransferLeg(context.Background(), "", "wanted", "deliver"); err == nil {
		t.Fatal("expected incomplete pagination to fail closed")
	}
}
