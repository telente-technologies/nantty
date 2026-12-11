package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"nantty/modules/payments/src/integrations/providerHttp"
	"nantty/modules/payments/src/interfaces"
	"nantty/platform/money"
)

type BachsEnvironment string

const (
	BachsSandbox BachsEnvironment = "sandbox"
	BachsLive    BachsEnvironment = "live"
)

var bachsPaymentIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,120}$`)

type BachsPaymentReader struct {
	http      *providerhttp.Client
	accountID string
}

type BachsAccountScope struct {
	Platform  bool
	AccountID string
}

type BachsPayment struct {
	ID             string
	Reference      string
	Status         string
	Currency       string
	AmountMinor    int64
	PaidMinor      *int64
	RemainingMinor *int64
}

// NewBachsPaymentReader creates a read-only client; it is not a registered payment provider.
func NewBachsPaymentReader(environment BachsEnvironment, secret string, scope BachsAccountScope, httpClient *http.Client) (*BachsPaymentReader, error) {
	var baseURL string
	switch environment {
	case BachsSandbox:
		baseURL = "https://sandbox-api.bachs.io"
	case BachsLive:
		baseURL = "https://api.bachs.io"
	default:
		return nil, errors.New("bachs: invalid environment")
	}
	if secret == "" {
		return nil, interfaces.ErrProviderNotConfigured
	}
	if scope.Platform == (scope.AccountID != "") || (scope.AccountID != "" && !bachsPaymentIDPattern.MatchString(scope.AccountID)) {
		return nil, errors.New("bachs: specify exactly one valid account scope")
	}
	client := http.Client{Timeout: 35 * time.Second}
	if httpClient != nil {
		client = *httpClient
		if client.Timeout <= 0 {
			client.Timeout = 35 * time.Second
		}
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return errors.New("bachs: redirects are not permitted")
	}
	return &BachsPaymentReader{accountID: scope.AccountID, http: &providerhttp.Client{
		Provider: "bachs", BaseUrl: baseURL, HttpClient: &client,
		ReadAttempts: 1, Breaker: providerhttp.NewBreaker(),
		Authorize: func(request *http.Request) { request.Header.Set("Authorization", "Bearer "+secret) },
	}}, nil
}

// GetPayment retrieves a payment by its provider ID without interpreting settlement status.
func (reader *BachsPaymentReader) GetPayment(ctx context.Context, paymentID string) (BachsPayment, error) {
	if !bachsPaymentIDPattern.MatchString(paymentID) {
		return BachsPayment{}, errors.New("bachs: invalid payment ID")
	}
	headers := make(http.Header)
	if reader.accountID != "" {
		headers.Set("X-Account-Id", reader.accountID)
	}
	response, err := reader.http.Do(ctx, providerhttp.Request{Method: http.MethodGet, Path: "/v1/payments/" + paymentID, Headers: headers})
	if err != nil {
		return BachsPayment{}, err
	}
	if response.StatusCode != http.StatusOK {
		return BachsPayment{}, fmt.Errorf("bachs: payment lookup returned HTTP %d", response.StatusCode)
	}
	var body struct {
		PaymentID string  `json:"payment_id"`
		Reference *string `json:"reference"`
		Status    string  `json:"status"`
		Currency  string  `json:"currency"`
		Amount    string  `json:"amount"`
		Paid      *string `json:"amount_paid"`
		Remaining *string `json:"amount_remaining"`
	}
	if err := json.Unmarshal(response.Body, &body); err != nil {
		return BachsPayment{}, fmt.Errorf("bachs: invalid payment response: %w", err)
	}
	if body.PaymentID != paymentID || body.Status == "" {
		return BachsPayment{}, errors.New("bachs: mismatched or incomplete payment response")
	}
	if body.Currency != "NGN" && body.Currency != "USD" {
		return BachsPayment{}, fmt.Errorf("bachs: %w", interfaces.ErrCurrencyNotSupported)
	}
	amount, err := bachsAmount(body.Amount, body.Currency)
	if err != nil {
		return BachsPayment{}, fmt.Errorf("bachs: invalid requested amount: %w", err)
	}
	paid, err := bachsOptionalAmount(body.Paid, body.Currency)
	if err != nil {
		return BachsPayment{}, fmt.Errorf("bachs: invalid paid amount: %w", err)
	}
	remaining, err := bachsOptionalAmount(body.Remaining, body.Currency)
	if err != nil {
		return BachsPayment{}, fmt.Errorf("bachs: invalid remaining amount: %w", err)
	}
	payment := BachsPayment{
		ID: body.PaymentID, Status: body.Status, Currency: body.Currency,
		AmountMinor: amount, PaidMinor: paid, RemainingMinor: remaining,
	}
	if body.Reference != nil {
		payment.Reference = *body.Reference
	}
	return payment, nil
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
