package paymentstesting_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
)

func connectRequest(t *testing.T, fake *paymentstesting.FakeBachs, method, path, scope string, body map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(method, path, bytes.NewReader(raw))
	request.Header.Set("Authorization", "Bearer "+paymentstesting.FakeBachsSecretKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Account-Id", scope)
	response := httptest.NewRecorder()
	fake.ServeHTTP(response, request)
	return response
}

func createConnectAccount(t *testing.T, fake *paymentstesting.FakeBachs, country string) string {
	t.Helper()
	response := connectRequest(t, fake, http.MethodPost, "/v1/accounts", "", map[string]any{
		"contact_email": "ada@example.com", "country": country,
		"capabilities": map[string]any{"payouts": map[string]any{"requested": true}, "platform_transfers": map[string]any{"requested": true}},
	})
	var account struct {
		ID string `json:"id"`
	}
	if response.Code != http.StatusCreated || json.Unmarshal(response.Body.Bytes(), &account) != nil || account.ID == "" {
		t.Fatalf("create current account: %d %s", response.Code, response.Body)
	}
	return account.ID
}

func TestFakeBachsRejectsLegacyAccountCapabilityRequests(t *testing.T) {
	for _, update := range []bool{false, true} {
		for _, name := range []string{"card_collection", "ngn_card_collection", "bank_transfer", "mobile_money", "crypto", "transfers", "virtual_accounts"} {
			path := "/v1/accounts"
			fake := paymentstesting.NewFakeBachs()
			if update {
				path += "/" + createConnectAccount(t, fake, "NG")
			}
			t.Run(path+"/"+name, func(t *testing.T) {
				response := connectRequest(t, fake, http.MethodPost, path, "", map[string]any{
					"contact_email": "ada@example.com", "country": "NG",
					"capabilities": map[string]any{name: map[string]any{"requested": true}, "platform_transfers": map[string]any{"requested": true}},
				})
				if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "capability_renamed") {
					t.Fatalf("legacy request capability must be rejected even alongside current names: %d %s", response.Code, response.Body)
				}
			})
		}
	}
}

func TestFakeBachsRejectsLegacyConfigurationAndUnknownCapabilities(t *testing.T) {
	for _, body := range []map[string]any{
		{"configuration": map[string]any{"recipient": map[string]any{}}},
		{"capabilities": map[string]any{"invented": map[string]any{"requested": true}}},
		{"capabilities": map[string]any{"platform_transfers": map[string]any{"international": true}}},
		{"responsibilities": map[string]any{"requirements": map[string]any{"collector": "platform"}}},
		{"responsibilities": map[string]any{"losses": map[string]any{"collector": "platform"}}},
	} {
		fake := paymentstesting.NewFakeBachs()
		id := createConnectAccount(t, fake, "NG")
		for _, path := range []string{"/v1/accounts", "/v1/accounts/" + id} {
			response := connectRequest(t, fake, http.MethodPost, path, "", body)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("unsupported request contract: %d %s", response.Code, response.Body)
			}
		}
	}
}

func TestFakeBachsEnforcesNgnVirtualAccountCountryEligibility(t *testing.T) {
	for _, country := range []string{"NG", "GH"} {
		fake := paymentstesting.NewFakeBachs()
		id := createConnectAccount(t, fake, country)
		for _, path := range []string{"/v1/accounts", "/v1/accounts/" + id} {
			response := connectRequest(t, fake, http.MethodPost, path, "", map[string]any{
				"contact_email": "ada@example.com", "country": country,
				"capabilities": map[string]any{"ngn_virtual_accounts": map[string]any{"requested": true}},
			})
			if (response.Code < 300) != (country == "NG") {
				t.Fatalf("capability country %s: %d %s", country, response.Code, response.Body)
			}
		}
		response := connectRequest(t, fake, http.MethodPost, "/v1/virtual-accounts", id, map[string]any{"currency": "NGN"})
		if (response.Code < 300) != (country == "NG") {
			t.Fatalf("virtual account country %s: %d %s", country, response.Code, response.Body)
		}
	}
}

func TestFakeBachsRejectsLegacyPersonFieldsOnCreateAndUpdate(t *testing.T) {
	fake := paymentstesting.NewFakeBachs()
	id := createConnectAccount(t, fake, "NG")
	path := "/v1/accounts/" + id + "/persons"
	person := map[string]any{
		"first_name": "Ada", "last_name": "Obi", "bvn": "22212345678", "nationality": "NG",
		"relationship": map[string]any{"representative": true, "owner": true},
	}
	created := connectRequest(t, fake, http.MethodPost, path, id, person)
	var response struct {
		ID          string `json:"id"`
		BvnProvided bool   `json:"bvn_provided"`
	}
	if json.Unmarshal(created.Body.Bytes(), &response) != nil || created.Code != http.StatusCreated || !response.BvnProvided {
		t.Fatalf("current person contract: %d %s", created.Code, created.Body)
	}
	for _, key := range []string{"id_number", "id_numbers", "id_type", "country", "invented"} {
		for _, endpoint := range []string{path, path + "/" + response.ID} {
			person[key] = "legacy"
			rejected := connectRequest(t, fake, http.MethodPost, endpoint, id, person)
			delete(person, key)
			if rejected.Code != http.StatusBadRequest || !strings.Contains(rejected.Body.String(), "VALIDATION_ERROR") {
				t.Fatalf("unknown person field %s: %d %s", key, rejected.Code, rejected.Body)
			}
		}
	}
	list := connectRequest(t, fake, http.MethodGet, path, id, nil)
	if list.Code != http.StatusOK || strings.Contains(list.Body.String(), `"bvn":`) || !strings.Contains(list.Body.String(), `"bvn_provided":true`) {
		t.Fatalf("person response must not return the BVN: %d %s", list.Code, list.Body)
	}
}

func TestFakeBachsRejectsGeneratedContactAliasesAndSellerOnboardingForPayoutOnlyAccounts(t *testing.T) {
	fake := paymentstesting.NewFakeBachs()
	response := connectRequest(t, fake, http.MethodPost, "/v1/accounts", "", map[string]any{"contact_email": "u+123@wallets.nantty.test", "country": "NG"})
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "email_not_persons_own") {
		t.Fatalf("alias must not masquerade as the person's contact: %d %s", response.Code, response.Body)
	}
	id := createConnectAccount(t, fake, "NG")
	path := "/v1/accounts/" + id + "/account-links"
	body := map[string]any{"type": "onboarding", "return_url": "https://nantty.com/return", "refresh_url": "https://nantty.com/refresh"}
	response = connectRequest(t, fake, http.MethodPost, path, id, body)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "ONBOARDING_LINK_IS_FOR_SELLERS") {
		t.Fatalf("payout-only accounts cannot use seller onboarding: %d %s", response.Code, response.Body)
	}
	body["type"] = "payout_destination"
	response = connectRequest(t, fake, http.MethodPost, path, id, body)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"account":"`+id+`"`) {
		t.Fatalf("payout destination link: %d %s", response.Code, response.Body)
	}
}
