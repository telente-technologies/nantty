package integrations_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"strings"
	"testing"
	"time"

	"nantty/modules/payments/src/integrations"
)

const bachsTestWebhookSecret = "whsec_bachs_test_secret_0123456789"

var bachsTestNow = time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)

type bachsReply struct {
	status int
	body   string
}

type bachsRecorded struct {
	method string
	path   string
	query  string
	header http.Header
	body   map[string]any
}

type bachsFake struct {
	t        *testing.T
	mutex    sync.Mutex
	routes   map[string][]bachsReply
	requests []bachsRecorded
}

func startBachsFake(t *testing.T, accountId string) (*bachsFake, *integrations.BachsProvider) {
	t.Helper()
	fake := &bachsFake{t: t, routes: map[string][]bachsReply{}}
	server := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(server.Close)
	provider, err := integrations.NewBachsProvider(integrations.BachsSettings{
		Environment: integrations.BachsSandbox, SecretKey: "sk_sandbox_test", WebhookSecret: bachsTestWebhookSecret,
		SupportedCurrencies: []string{"NGN", "USD"}, AccountId: accountId, BaseUrl: server.URL, MaximumAttempts: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	provider.Now = func() time.Time { return bachsTestNow }
	return fake, provider
}

func (fake *bachsFake) on(method, path string, status int, body string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.routes[method+" "+path] = []bachsReply{{status: status, body: body}}
}

func (fake *bachsFake) onSequence(method, path string, replies ...bachsReply) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.routes[method+" "+path] = replies
}

func (fake *bachsFake) serve(writer http.ResponseWriter, request *http.Request) {
	raw, _ := io.ReadAll(request.Body)
	recorded := bachsRecorded{method: request.Method, path: request.URL.Path, query: request.URL.RawQuery, header: request.Header.Clone()}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &recorded.body); err != nil {
			fake.t.Errorf("request body is not JSON: %s", raw)
		}
	}
	if request.Header.Get("Authorization") != "Bearer sk_sandbox_test" {
		fake.t.Errorf("request %s %s is not authenticated", request.Method, request.URL.Path)
	}
	fake.mutex.Lock()
	fake.requests = append(fake.requests, recorded)
	key := request.Method + " " + request.URL.Path
	replies := fake.routes[key]
	reply := bachsReply{status: http.StatusNotFound, body: `{"detail":"Resource not found","error_code":"NOT_FOUND"}`}
	if len(replies) == 0 && request.Method == http.MethodGet && strings.HasPrefix(request.URL.Path, "/v1/accounts/") && strings.HasSuffix(request.URL.Path, "/capabilities") {
		accountPath := strings.TrimSuffix(request.URL.Path, "/capabilities")
		accountReplies := fake.routes[http.MethodGet+" "+accountPath]
		if len(accountReplies) > 0 && accountReplies[0].status == http.StatusOK {
			var account struct {
				Capabilities map[string]struct { Status string `json:"status"` } `json:"capabilities"`
			}
			if json.Unmarshal([]byte(accountReplies[0].body), &account) == nil && account.Capabilities != nil {
				type capabilityItem struct {
					Name string `json:"name"`
					Status string `json:"status"`
				}
				items := make([]capabilityItem, 0, len(account.Capabilities))
				for name, capability := range account.Capabilities {
					items = append(items, capabilityItem{Name: name, Status: capability.Status})
				}
				body, err := json.Marshal(struct { Items []capabilityItem `json:"items"` }{Items: items})
				if err == nil {
					reply = bachsReply{status: http.StatusOK, body: string(body)}
				}
			}
		}
	}
	if len(replies) > 0 {
		reply = replies[0]
		if len(replies) > 1 {
			fake.routes[key] = replies[1:]
		}
	}
	fake.mutex.Unlock()
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(reply.status)
	_, _ = writer.Write([]byte(reply.body))
}

func (fake *bachsFake) calls(method, path string) []bachsRecorded {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	var matched []bachsRecorded
	for _, request := range fake.requests {
		if request.method == method && request.path == path {
			matched = append(matched, request)
		}
	}
	return matched
}

func (fake *bachsFake) last(method, path string) bachsRecorded {
	fake.t.Helper()
	matched := fake.calls(method, path)
	if len(matched) == 0 {
		fake.t.Fatalf("expected a %s %s request", method, path)
	}
	return matched[len(matched)-1]
}

func (fake *bachsFake) count() int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return len(fake.requests)
}

func signBachsWebhook(body []byte, at time.Time) http.Header {
	timestamp := strconv.FormatInt(at.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(bachsTestWebhookSecret))
	_, _ = mac.Write([]byte(timestamp + "."))
	_, _ = mac.Write(body)
	signature := hex.EncodeToString(mac.Sum(nil))
	return http.Header{"X-Bachs-Timestamp": {timestamp}, "X-Bachs-Signature": {signature}, "X-Bachs-Signature-V2": {"t=" + timestamp + ",v1=" + signature}}
}
