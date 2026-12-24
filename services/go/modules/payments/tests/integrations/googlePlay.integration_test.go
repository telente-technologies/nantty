package integrations_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	storeintegrations "nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/interfaces"
)

func readGooglePlayFixture(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile("../../src/integrations/testdata/googlePlay/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func googlePlayNotificationForPackage(t *testing.T, raw []byte, packageName string) []byte {
	t.Helper()
	var envelope map[string]any
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatal(err)
	}
	message, ok := envelope["message"].(map[string]any)
	if !ok {
		t.Fatal("notification fixture has no message")
	}
	encoded, ok := message["data"].(string)
	if !ok {
		t.Fatal("notification fixture has no data")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	var notification map[string]any
	if err := json.Unmarshal(data, &notification); err != nil {
		t.Fatal(err)
	}
	notification["packageName"] = packageName
	data, err = json.Marshal(notification)
	if err != nil {
		t.Fatal(err)
	}
	message["data"] = base64.StdEncoding.EncodeToString(data)
	raw, err = json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func googlePlayNotificationWithRefundType(t *testing.T, raw []byte, refundType int) []byte {
	t.Helper()
	var envelope map[string]any
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatal(err)
	}
	message := envelope["message"].(map[string]any)
	data, err := base64.StdEncoding.DecodeString(message["data"].(string))
	if err != nil {
		t.Fatal(err)
	}
	var notification map[string]any
	if err := json.Unmarshal(data, &notification); err != nil {
		t.Fatal(err)
	}
	voided := notification["voidedPurchaseNotification"].(map[string]any)
	voided["refundType"] = refundType
	data, err = json.Marshal(notification)
	if err != nil {
		t.Fatal(err)
	}
	message["data"] = base64.StdEncoding.EncodeToString(data)
	updated, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	return updated
}

func startGooglePlayFixtureServer(t *testing.T, productFixture string) (*storeintegrations.GooglePlayVerifier, *[]string) {
	t.Helper()
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		calls = append(calls, request.Method+" "+request.URL.Path)
		switch {
		case request.URL.Path == "/token":
			if request.FormValue("grant_type") != "urn:ietf:params:oauth:grant-type:jwt-bearer" || strings.Count(request.FormValue("assertion"), ".") != 2 {
				writer.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = writer.Write(readGooglePlayFixture(t, "token.response.json"))
		case request.Header.Get("Authorization") != "Bearer ya29.test-access-token":
			writer.WriteHeader(http.StatusUnauthorized)
		case strings.Contains(request.URL.Path, "/subscriptionsv2/"):
			_, _ = writer.Write(readGooglePlayFixture(t, "subscriptionPurchase.response.json"))
		case strings.Contains(request.URL.Path, "/tokens/unknown"):
			writer.WriteHeader(http.StatusNotFound)
		default:
			_, _ = writer.Write(readGooglePlayFixture(t, productFixture))
		}
	}))
	t.Cleanup(server.Close)
	account := strings.ReplaceAll(string(readGooglePlayFixture(t, "serviceAccount.json")), "TOKEN_URI", server.URL+"/token")
	verifier, err := storeintegrations.NewGooglePlayVerifier(storeintegrations.GooglePlaySettings{
		PackageName: "com.nantty.app", ServiceAccountJson: []byte(account), ApiBaseUrl: server.URL, PushToken: "push-secret",
		ProductPrices:          map[string]storeintegrations.GooglePlayProductPrice{"coins.pack.1500": {AmountMinor: 150000, Currency: "NGN"}, "blue.monthly": {AmountMinor: 250000, Currency: "NGN"}},
		SubscriptionProductIds: []string{"blue.monthly"},
	})
	if err != nil {
		t.Fatal(err)
	}
	verifier.Now = func() time.Time { return time.Date(2026, 9, 22, 0, 0, 0, 0, time.UTC) }
	return verifier, &calls
}

func TestGooglePlayVerifierChecksPurchasesWithThePublisherApi(t *testing.T) {
	cases := []struct {
		name, fixture, productId, token string
		wantTransaction                 string
		wantQuantity                    int64
		wantError                       bool
	}{
		{"purchased product", "productPurchase.response.json", "coins.pack.1500", "token-coins-1", "GPA.3301-1111-2222-33333", 1, false},
		{"quantity purchase", "productPurchase.quantity.response.json", "coins.pack.1500", "token-coins-quantity", "GPA.3301-1111-2222-33333", 3, false},
		{"explicit zero quantity", "productPurchase.zeroQuantity.response.json", "coins.pack.1500", "token-coins-quantity", "", 0, true},
		{"missing multi-quantity refundable count", "productPurchase.missingRefundable.response.json", "coins.pack.1500", "token-coins-quantity", "", 0, true},
		{"missing purchase state", "productPurchase.missingState.response.json", "coins.pack.1500", "token-coins-quantity", "", 0, true},
		{"already partially refunded", "productPurchase.partialRefund.response.json", "coins.pack.1500", "token-coins-quantity", "", 0, true},
		{"cancelled product", "productPurchase.cancelled.response.json", "coins.pack.1500", "token-coins-2", "", 0, true},
		{"unknown token", "productPurchase.response.json", "coins.pack.1500", "unknown", "", 0, true},
		{"unpriced product", "productPurchase.response.json", "coins.unpriced", "token-coins-1", "", 0, true},
		{"active subscription", "productPurchase.response.json", "blue.monthly", "token-blue-1", "GPA.3301-5555-6666-77777..0", 0, false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			verifier, _ := startGooglePlayFixtureServer(t, testCase.fixture)
			verified, err := verifier.VerifyPurchaseReceipt(context.Background(), interfaces.StoreReceipt{ProductId: testCase.productId, ReceiptData: testCase.token})
			if testCase.wantError {
				if !errors.Is(err, interfaces.ErrStoreReceiptInvalid) {
					t.Fatalf("expected invalid receipt, got %v", err)
				}
				return
			}
			if err != nil || verified.StoreTransactionId != testCase.wantTransaction || verified.OriginalTransactionId != testCase.token || verified.Quantity != testCase.wantQuantity {
				t.Fatalf("verified %+v err %v", verified, err)
			}
			if testCase.name == "quantity purchase" && verified.PriceMinor != 450000 {
				t.Fatalf("quantity purchase price was not multiplied by quantity: %+v", verified)
			}
			if testCase.name == "purchased product" && verified.AccountToken != "0199a3f2-0000-7000-8000-000000000001" {
				t.Fatalf("Google Play account binding missing: %+v", verified)
			}
			if testCase.productId == "blue.monthly" && (verified.ExpiresAt == nil || !verified.IsSubscription) {
				t.Fatalf("subscription expiry missing: %+v", verified)
			}
		})
	}
}

func TestGooglePlayRefundQuantityComesFromPublisherPurchaseState(t *testing.T) {
	verifier, _ := startGooglePlayFixtureServer(t, "productPurchase.partialRefund.response.json")
	purchased, refunded, err := verifier.ReconcileRefundQuantity(context.Background(), "coins.pack.1500", "token-coins-quantity", "GPA.3301-1111-2222-33333")
	if err != nil || purchased != 3 || refunded != 2 {
		t.Fatalf("quantity reconciliation = purchased %d refunded %d err %v", purchased, refunded, err)
	}
	if _, _, err := verifier.ReconcileRefundQuantity(context.Background(), "coins.pack.1500", "token-coins-quantity", "wrong-order"); !errors.Is(err, interfaces.ErrStoreReceiptInvalid) {
		t.Fatalf("mismatched provider order must be rejected, got %v", err)
	}
	zeroQuantity, _ := startGooglePlayFixtureServer(t, "productPurchase.zeroQuantity.response.json")
	if _, _, err := zeroQuantity.ReconcileRefundQuantity(context.Background(), "coins.pack.1500", "token-coins-quantity", "GPA.3301-1111-2222-33333"); !errors.Is(err, interfaces.ErrStoreReceiptInvalid) {
		t.Fatalf("explicit zero provider quantity must fail closed, got %v", err)
	}
	withoutRefundableQuantity, _ := startGooglePlayFixtureServer(t, "productPurchase.response.json")
	if _, _, err := withoutRefundableQuantity.ReconcileRefundQuantity(context.Background(), "coins.pack.1500", "token-coins-1", "GPA.3301-1111-2222-33333"); !errors.Is(err, interfaces.ErrStoreReceiptInvalid) {
		t.Fatalf("missing authoritative refundable quantity must fail closed, got %v", err)
	}
	missingState, _ := startGooglePlayFixtureServer(t, "productPurchase.missingState.response.json")
	if _, _, err := missingState.ReconcileRefundQuantity(context.Background(), "coins.pack.1500", "token-coins-quantity", "GPA.3301-1111-2222-33333"); !errors.Is(err, interfaces.ErrStoreReceiptInvalid) {
		t.Fatalf("missing provider state must fail closed, got %v", err)
	}
	fullyVoided, _ := startGooglePlayFixtureServer(t, "productPurchase.refunded.response.json")
	if purchased, refunded, err := fullyVoided.ReconcileRefundQuantity(context.Background(), "coins.pack.1500", "token-coins-refunded", "GPA.3301-1111-2222-33333"); err != nil || purchased != 3 || refunded != 3 {
		t.Fatalf("fully voided quantity purchase = purchased %d refunded %d err %v", purchased, refunded, err)
	}
}

func TestGooglePlayRealTimeNotificationsNeedThePushTokenAndPackage(t *testing.T) {
	verifier, calls := startGooglePlayFixtureServer(t, "productPurchase.response.json")
	withToken := http.Header{storeintegrations.GooglePlayPushTokenHeader: {"push-secret"}}
	voided, err := verifier.VerifySignedRefundNotification(context.Background(), googlePlayNotificationForPackage(t, readGooglePlayFixture(t, "rtdn.voided.json"), "com.nantty.app"), withToken)
	if err != nil || !voided.IsRefund() || voided.RefundType != 1 || voided.StoreTransactionId != "GPA.3301-1111-2222-33333" || voided.NotificationId != "voided-message-1" {
		t.Fatalf("voided %+v err %v", voided, err)
	}
	partialBody := googlePlayNotificationWithRefundType(t, readGooglePlayFixture(t, "rtdn.voided.json"), 2)
	partial, err := verifier.VerifySignedRefundNotification(context.Background(), googlePlayNotificationForPackage(t, partialBody, "com.nantty.app"), withToken)
	if err != nil || partial.RefundType != 2 || !partial.IsRefund() {
		t.Fatalf("partial refund %+v err %v", partial, err)
	}
	renewed, err := verifier.VerifySignedRefundNotification(context.Background(), googlePlayNotificationForPackage(t, readGooglePlayFixture(t, "rtdn.renewed.json"), "com.nantty.app"), withToken)
	if err != nil || renewed.Kind != interfaces.StoreNotificationRenewed || renewed.ExpiresAt == nil {
		t.Fatalf("renewed %+v err %v", renewed, err)
	}
	if len(*calls) == 0 {
		t.Fatal("a renewal must re-read the subscription")
	}
	rejections := []struct {
		name    string
		body    []byte
		headers http.Header
	}{
		{"missing token", readGooglePlayFixture(t, "rtdn.voided.json"), http.Header{}},
		{"wrong token", readGooglePlayFixture(t, "rtdn.voided.json"), http.Header{storeintegrations.GooglePlayPushTokenHeader: {"guess"}}},
		{"other package", readGooglePlayFixture(t, "rtdn.otherPackage.json"), withToken},
	}
	for _, rejection := range rejections {
		if _, err := verifier.VerifySignedRefundNotification(context.Background(), rejection.body, rejection.headers); !errors.Is(err, interfaces.ErrInvalidWebhookSignature) {
			t.Fatalf("%s: expected rejection, got %v", rejection.name, err)
		}
	}
}
