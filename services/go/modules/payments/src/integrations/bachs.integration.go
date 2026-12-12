package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"nantty/modules/payments/src/integrations/providerHttp"
	"nantty/modules/payments/src/interfaces"
	"nantty/platform/money"
)

const BachsProviderName = "bachs"

type BachsEnvironment string

const (
	BachsSandbox BachsEnvironment = "sandbox"
	BachsLive    BachsEnvironment = "live"
)

const (
	BachsSandboxBaseUrl      = "https://sandbox-api.bachs.io"
	BachsLiveBaseUrl         = "https://api.bachs.io"
	BachsCheckoutHost        = "checkout.bachs.io"
	BachsSandboxCheckoutHost = "sandbox-checkout.bachs.io"
)

var bachsPaymentIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,120}$`)

type BachsAccountScope struct {
	Platform  bool
	AccountID string
}

func (scope BachsAccountScope) valid() bool {
	return scope.Platform != (scope.AccountID != "") &&
		(scope.AccountID == "" || bachsPaymentIDPattern.MatchString(scope.AccountID))
}

type BachsSettings struct {
	Environment         BachsEnvironment
	SecretKey           string
	WebhookSecret       string
	SupportedCurrencies []string
	AccountId           string
	BaseUrl             string
	HttpClient          *http.Client
	RequestTimeout      time.Duration
	MaximumAttempts     int
	RetryBaseDelay      time.Duration
}

type BachsProvider struct {
	reader   *BachsPaymentReader
	settings BachsSettings
	Now      func() time.Time
}

var (
	_ interfaces.PaymentProvider      = (*BachsProvider)(nil)
	_ interfaces.RefundLookupProvider = (*BachsProvider)(nil)
	_ interfaces.PayoutProvider       = (*BachsProvider)(nil)
	_ interfaces.IdentityVerifier     = (*BachsProvider)(nil)
	_ interfaces.PayeeProvider        = (*BachsProvider)(nil)
	_ interfaces.DisputeProvider      = (*BachsProvider)(nil)
	_ interfaces.SubscriptionProvider = (*BachsProvider)(nil)
	_ interfaces.SavedCardProvider    = (*BachsProvider)(nil)
)

type BachsPaymentReader struct {
	http       *providerhttp.Client
	scope      BachsAccountScope
	currencies map[string]bool
}

type bachsCall struct {
	method         string
	path           string
	query          url.Values
	body           any
	idempotencyKey string
	accountId      string
}

func BachsBaseUrl(environment BachsEnvironment) (string, error) {
	switch environment {
	case BachsSandbox:
		return BachsSandboxBaseUrl, nil
	case BachsLive:
		return BachsLiveBaseUrl, nil
	}
	return "", errors.New("bachs: invalid environment")
}

func NewBachsPaymentReader(environment BachsEnvironment, secret string, scope BachsAccountScope, httpClient *http.Client) (*BachsPaymentReader, error) {
	baseUrl, err := BachsBaseUrl(environment)
	if err != nil {
		return nil, err
	}
	return newBachsReader(baseUrl, secret, scope, httpClient, 35*time.Second, 1, 0, []string{"NGN", "USD"})
}

func newBachsReader(baseUrl, secret string, scope BachsAccountScope, httpClient *http.Client, timeout time.Duration, attempts int, retryDelay time.Duration, currencies []string) (*BachsPaymentReader, error) {
	if secret == "" {
		return nil, interfaces.ErrProviderNotConfigured
	}
	if !scope.valid() {
		return nil, errors.New("bachs: specify exactly one valid account scope")
	}
	parsed, err := url.Parse(baseUrl)
	if err != nil || parsed.User != nil || parsed.RawQuery != "" || (parsed.Scheme != "https" && !(parsed.Scheme == "http" && (parsed.Hostname() == "127.0.0.1" || parsed.Hostname() == "localhost"))) {
		return nil, errors.New("bachs: the API base URL must be HTTPS")
	}
	if timeout <= 0 {
		timeout = 35 * time.Second
	}
	client := http.Client{Timeout: timeout}
	if httpClient != nil {
		client = *httpClient
		if client.Timeout <= 0 {
			client.Timeout = timeout
		}
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return errors.New("bachs: redirects are not permitted")
	}
	allowed := map[string]bool{}
	for _, currency := range currencies {
		currency = strings.ToUpper(strings.TrimSpace(currency))
		if _, err := money.ParseCurrencyCode(currency); err == nil {
			allowed[currency] = true
		}
	}
	if len(allowed) == 0 {
		return nil, errors.New("bachs: at least one supported currency is required")
	}
	return &BachsPaymentReader{scope: scope, currencies: allowed, http: &providerhttp.Client{
		Provider: BachsProviderName, BaseUrl: strings.TrimRight(baseUrl, "/"), HttpClient: &client,
		ReadAttempts: max(attempts, 1), RetryBaseDelay: retryDelay, Breaker: providerhttp.NewBreaker(),
		Authorize: func(request *http.Request) { request.Header.Set("Authorization", "Bearer "+secret) },
	}}, nil
}

func NewBachsProvider(settings BachsSettings) (*BachsProvider, error) {
	baseUrl := settings.BaseUrl
	if baseUrl == "" {
		var err error
		if baseUrl, err = BachsBaseUrl(settings.Environment); err != nil {
			return nil, err
		}
	}
	if len(settings.SupportedCurrencies) == 0 {
		settings.SupportedCurrencies = []string{"NGN", "USD"}
	}
	scope := BachsAccountScope{Platform: settings.AccountId == "", AccountID: settings.AccountId}
	reader, err := newBachsReader(baseUrl, settings.SecretKey, scope, settings.HttpClient, settings.RequestTimeout, settings.MaximumAttempts, settings.RetryBaseDelay, settings.SupportedCurrencies)
	if err != nil {
		return nil, err
	}
	return &BachsProvider{reader: reader, settings: settings, Now: time.Now}, nil
}

func (provider *BachsProvider) Name() string { return BachsProviderName }

func (provider *BachsProvider) SupportsCurrency(currency string) bool {
	return provider.reader.supports(strings.ToUpper(strings.TrimSpace(currency)))
}

func (provider *BachsProvider) Reader() *BachsPaymentReader { return provider.reader }

func (reader *BachsPaymentReader) supports(currency string) bool {
	return reader.currencies[currency]
}

func (reader *BachsPaymentReader) send(ctx context.Context, call bachsCall, destination any) error {
	headers := make(http.Header)
	account := reader.scope.AccountID
	if call.accountId != "" {
		account = call.accountId
	}
	if account != "" {
		if !bachsPaymentIDPattern.MatchString(account) {
			return errors.New("bachs: invalid account scope")
		}
		headers.Set("X-Account-Id", account)
	}
	if call.idempotencyKey != "" {
		if len(call.idempotencyKey) > 255 || strings.ContainsAny(call.idempotencyKey, "\r\n") {
			return errors.New("bachs: invalid idempotency key")
		}
		headers.Set("Idempotency-Key", call.idempotencyKey)
	}
	var encoded []byte
	if call.body != nil {
		var err error
		if encoded, err = json.Marshal(call.body); err != nil {
			return err
		}
	}
	response, err := reader.http.Do(ctx, providerhttp.Request{Method: call.method, Path: call.path, Query: call.query, Body: encoded, Headers: headers})
	if err != nil && response.StatusCode == 0 {
		return err
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		var failure struct {
			Detail string `json:"detail"`
			Code   string `json:"error_code"`
		}
		_ = json.Unmarshal(response.Body, &failure)
		if response.StatusCode == http.StatusConflict && strings.EqualFold(failure.Code, "IDEMPOTENCY_IN_PROGRESS") {
			return fmt.Errorf("%w: %w: bachs is still processing the same idempotent request", interfaces.ErrProviderUnavailable, providerhttp.ErrOutcomeUnknown)
		}
		requestError := &ProviderRequestError{Provider: BachsProviderName, StatusCode: response.StatusCode, Code: truncate(failure.Code, 80), Message: providerhttp.RedactSecrets(truncate(failure.Detail, 200))}
		if err != nil {
			return errors.Join(err, requestError)
		}
		return requestError
	}
	if destination == nil {
		return nil
	}
	if err := json.Unmarshal(response.Body, destination); err != nil {
		return fmt.Errorf("%w: decode bachs response: %v", interfaces.ErrProviderUnavailable, err)
	}
	return nil
}

func (reader *BachsPaymentReader) get(ctx context.Context, path string, destination any) error {
	return reader.send(ctx, bachsCall{method: http.MethodGet, path: path}, destination)
}

func isBachsNotFound(err error) bool {
	var requestError *ProviderRequestError
	return errors.As(err, &requestError) && requestError.StatusCode == http.StatusNotFound
}

func bachsOptionalAmount(value *string, currency string) (*int64, error) {
	if value == nil {
		return nil, nil
	}
	amount, err := bachsAmount(*value, currency)
	if err != nil {
		return nil, err
	}
	return &amount, nil
}

func bachsAmount(value, currency string) (int64, error) {
	if strings.TrimSpace(value) != value || strings.Contains(value, ",") {
		return 0, money.ErrInvalidDecimalAmount
	}
	return money.ParseMajorUnits(value, currency)
}

func bachsDecimal(amountMinor int64, currency string) (string, error) {
	if amountMinor <= 0 {
		return "", errors.New("bachs: amounts must be positive")
	}
	return money.FormatMajorUnits(amountMinor, currency)
}

func bachsTime(raw *string) *time.Time {
	if raw == nil || *raw == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999-07:00", "2006-01-02"} {
		if parsed, err := time.Parse(layout, *raw); err == nil {
			parsed = parsed.UTC()
			return &parsed
		}
	}
	return nil
}

func validBachsId(id string) bool {
	return bachsPaymentIDPattern.MatchString(id)
}

func bachsPath(segments ...string) string {
	escaped := make([]string, len(segments))
	for index, segment := range segments {
		escaped[index] = url.PathEscape(segment)
	}
	return "/v1/" + strings.Join(escaped, "/")
}
