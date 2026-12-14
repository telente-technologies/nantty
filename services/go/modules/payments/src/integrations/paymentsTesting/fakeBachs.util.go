package paymentstesting

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"nantty/platform/money"
)

const (
	FakeBachsSecretKey     = "sk_sandbox_fakebachs0000000000"
	FakeBachsWebhookSecret = "whsec_fake_bachs_webhook_secret_0123456789"
	FakeBachsPlatformId    = "acct_platform"
)

type FakeBachsCharge struct {
	Id, CheckoutId, Reference, Email, Name, CustomerId string
	AmountMinor, PaidMinor, AppFeeMinor, RefundedMinor int64
	Currency, Status, CheckoutStatus, PaymentMethod    string
	AccountId, VirtualAccount, PlanProduct             string
	SaveCard, Settled                                  bool
	Metadata                                           map[string]any
	CreatedAt                                          time.Time
}

type FakeBachsAccount struct {
	Id, Email, FirstName, LastName, VirtualAccount string
	Country                                        string
	InternationalPayouts                           bool
	Persons                                        []map[string]any
	Balances                                       map[string]int64
	Deleted                                        bool
}

type FakeBachsTransfer struct {
	Id, Reference, Kind, Status, Currency, Source, Destination string
	Leg, FailureReason, Narration, DestinationId               string
	Final                                                      bool
	AmountMinor, FeeMinor                                      int64
	CreatedAt                                                  time.Time
}

type FakeBachsDestination struct {
	Id, Currency, BankCode, AccountNumber, AccountName, Status, AccountId string
	Default                                                               bool
}

type FakeBachsRefund struct {
	Id, ChargeId, Reference, Status, Currency string
	AmountMinor                               int64
}

type FakeBachsDispute struct {
	Id, ChargeId, Status, Currency, Reason string
	AmountMinor                            int64
}

type fakeBachsReply struct {
	status int
	body   any
}

type FakeBachs struct {
	Server                  *httptest.Server
	mutex                   sync.Mutex
	nextId                  int64
	Charges                 map[string]*FakeBachsCharge
	Accounts                map[string]*FakeBachsAccount
	Transfers               []*FakeBachsTransfer
	Destinations            map[string]*FakeBachsDestination
	Refunds                 []*FakeBachsRefund
	Disputes                []*FakeBachsDispute
	Products                map[string]map[string]any
	Subscriptions           map[string]string
	MainBalance             map[string]int64
	CallCounts              map[string]int
	Requests                []string
	RequestScopes           []string
	Queries                 []string
	BankAccountNames        map[string]string
	DecliningCustomers      map[string]bool
	idempotent              map[string]fakeBachsReply
	FundingFeeMinor         int64
	BankTransferFeeMinor    int64
	RateLimitNext           int
	FailNextRequests        int
	LoseNextChargeReply     bool
	LoseNextRefundReply     bool
	LoseNextTransferReply   bool
	LoseNextPayoutReply     bool
	NextTransferStatus      string
	HideTransferHistory     bool
	DestinationsNeedReview  bool
	RefundDelay             time.Duration
	RefundStatus            string
	NullBankCatalog         bool
	RejectedVerificationBvn string
}

func StartFakeBachs(t *testing.T) *FakeBachs {
	t.Helper()
	fake := NewFakeBachs()
	fake.Server = httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(fake.Server.Close)
	return fake
}

func NewFakeBachs() *FakeBachs {
	return &FakeBachs{
		Charges: map[string]*FakeBachsCharge{}, Accounts: map[string]*FakeBachsAccount{}, Destinations: map[string]*FakeBachsDestination{},
		Products: map[string]map[string]any{}, Subscriptions: map[string]string{}, MainBalance: map[string]int64{}, CallCounts: map[string]int{},
		BankAccountNames: map[string]string{}, DecliningCustomers: map[string]bool{}, idempotent: map[string]fakeBachsReply{},
		FundingFeeMinor: 5000, BankTransferFeeMinor: 5000, nextId: 7_000_000, RejectedVerificationBvn: "999",
	}
}

func (fake *FakeBachs) newId(prefix string) string {
	fake.nextId++
	return prefix + strconv.FormatInt(fake.nextId, 10)
}

func fakeMajor(amountMinor int64, currency string) string {
	text, _ := money.FormatMajorUnits(amountMinor, currency)
	return text
}

func fakeMinor(value any, currency string) (int64, bool) {
	raw, _ := value.(string)
	amount, err := money.ParseMajorUnits(raw, currency)
	return amount, err == nil && amount > 0
}

type fakeBachsRequest struct {
	method    string
	segments  []string
	body      map[string]any
	query     map[string]string
	accountId string
	key       string
}

func (fake *FakeBachs) serve(writer http.ResponseWriter, request *http.Request) {
	if request.Header.Get("Authorization") != "Bearer "+FakeBachsSecretKey {
		writeFakeJson(writer, http.StatusUnauthorized, map[string]any{"detail": "Invalid API key", "error_code": "UNAUTHORIZED"})
		return
	}
	if fake.RefundDelay > 0 && request.Method == http.MethodPost && request.URL.Path == "/v1/refunds" {
		time.Sleep(fake.RefundDelay)
	}
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	parsed := fakeBachsRequest{method: request.Method, body: map[string]any{}, query: map[string]string{}, accountId: request.Header.Get("X-Account-Id"), key: request.Header.Get("Idempotency-Key")}
	parsed.segments = strings.Split(strings.Trim(strings.TrimPrefix(request.URL.Path, "/v1"), "/"), "/")
	if strings.HasPrefix(request.Header.Get("Content-Type"), "application/json") {
		_ = json.NewDecoder(request.Body).Decode(&parsed.body)
	}
	for name, values := range request.URL.Query() {
		parsed.query[name] = values[0]
	}
	countPath := "/" + parsed.segments[0]
	if parsed.segments[0] == "payouts" {
		countPath = strings.TrimPrefix(request.URL.Path, "/v1")
	}
	fake.CallCounts[request.Method+" "+countPath]++
	fake.Requests = append(fake.Requests, request.Method+" "+request.URL.Path)
	fake.RequestScopes = append(fake.RequestScopes, request.Method+" "+request.URL.Path+" "+parsed.accountId)
	fake.Queries = append(fake.Queries, request.URL.Query().Encode())
	if fake.RateLimitNext > 0 {
		fake.RateLimitNext--
		writer.Header().Set("Retry-After", "0")
		writeFakeJson(writer, http.StatusTooManyRequests, map[string]any{"detail": "Too many requests", "error_code": "RATE_LIMITED"})
		return
	}
	if fake.FailNextRequests > 0 {
		fake.FailNextRequests--
		writeFakeJson(writer, http.StatusServiceUnavailable, map[string]any{"detail": "Service unavailable", "error_code": "UNAVAILABLE"})
		return
	}
	cacheKey := parsed.accountId + "|" + request.Method + " " + request.URL.Path + "|" + parsed.key
	if cached, found := fake.idempotent[cacheKey]; found && parsed.key != "" {
		writeFakeJson(writer, cached.status, cached.body)
		return
	}
	status, body := fake.route(parsed)
	if status < 300 && fake.consumeLostReply(parsed) {
		writeFakeJson(writer, http.StatusServiceUnavailable, map[string]any{"detail": "Gateway timeout", "error_code": "UNAVAILABLE"})
		return
	}
	if status < 300 && parsed.key != "" && (request.Method == http.MethodPost || request.Method == http.MethodPatch) {
		fake.idempotent[cacheKey] = fakeBachsReply{status: status, body: body}
	}
	if message, failed := body.(string); failed && status >= 300 {
		code, detail, _ := strings.Cut(message, ":")
		writeFakeJson(writer, status, map[string]any{"error_code": code, "detail": strings.TrimSpace(detail)})
		return
	}
	writeFakeJson(writer, status, body)
}

func (fake *FakeBachs) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	fake.serve(writer, request)
}

func (fake *FakeBachs) consumeLostReply(request fakeBachsRequest) bool {
	if request.method != http.MethodPost {
		return false
	}
	switch {
	case request.segments[0] == "payouts" && len(request.segments) == 1 && fake.LoseNextPayoutReply:
		fake.LoseNextPayoutReply = false
		return true
	case (request.segments[0] == "payouts" || request.segments[0] == "transfers") && len(request.segments) == 1 && fake.LoseNextTransferReply:
		fake.LoseNextTransferReply = false
		return true
	case request.segments[0] == "charges" && fake.LoseNextChargeReply:
		fake.LoseNextChargeReply = false
		return true
	case request.segments[0] == "refunds" && fake.LoseNextRefundReply:
		fake.LoseNextRefundReply = false
		return true
	}
	return false
}

func (fake *FakeBachs) route(request fakeBachsRequest) (int, any) {
	switch request.segments[0] {
	case "checkout-sessions", "payments", "charges", "refunds":
		return fake.routeCharges(request)
	case "payouts", "balances", "transfers":
		return fake.routeMoney(request)
	case "accounts", "virtual-accounts", "reference", "misc", "files":
		return fake.routeConnect(request)
	case "disputes", "products", "subscriptions", "customers":
		return fake.routeBilling(request)
	}
	return http.StatusNotFound, "NOT_FOUND: Route not found"
}

func (fake *FakeBachs) BaseUrl() string { return fake.Server.URL }

func SignedBachsWebhook(event string, data map[string]any) ([]byte, http.Header) {
	body, _ := json.Marshal(map[string]any{"id": fmt.Sprintf("evt_%d", time.Now().UnixNano()), "type": event, "created_at": time.Now().UTC().Format(time.RFC3339), "data": data})
	return body, SignBachsBody(body)
}

func SignBachsBody(body []byte) http.Header {
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	mac := hmac.New(sha256.New, []byte(FakeBachsWebhookSecret))
	_, _ = mac.Write([]byte(timestamp + "."))
	_, _ = mac.Write(body)
	signature := hex.EncodeToString(mac.Sum(nil))
	return http.Header{"X-Bachs-Timestamp": {timestamp}, "X-Bachs-Signature": {signature}, "X-Bachs-Signature-V2": {"t=" + timestamp + ",v1=" + signature}}
}

func (fake *FakeBachs) Calls(pattern string) int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.CallCounts[pattern]
}

func (fake *FakeBachs) RequestLog() []string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return append([]string(nil), fake.Requests...)
}

func (fake *FakeBachs) QueryLog() []string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return append([]string(nil), fake.Queries...)
}

func (fake *FakeBachs) balanceOf(accountId, currency string) int64 {
	if accountId == "" || accountId == FakeBachsPlatformId {
		return fake.MainBalance[currency]
	}
	if account := fake.Accounts[accountId]; account != nil {
		return account.Balances[currency]
	}
	return 0
}

func (fake *FakeBachs) adjustBalance(accountId, currency string, deltaMinor int64) {
	if accountId == "" || accountId == FakeBachsPlatformId {
		fake.MainBalance[currency] += deltaMinor
		return
	}
	if account := fake.Accounts[accountId]; account != nil {
		account.Balances[currency] += deltaMinor
	}
}

func (fake *FakeBachs) AddPayoutDestination(accountID, currency, accountName, bankCode, accountNumber, status string, isDefault bool) string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	destination := &FakeBachsDestination{
		Id: fake.newId("dst_"), Currency: currency, BankCode: bankCode, AccountNumber: accountNumber,
		AccountName: accountName, Status: status, AccountId: accountID, Default: isDefault,
	}
	fake.Destinations[destination.Id] = destination
	return destination.Id
}
