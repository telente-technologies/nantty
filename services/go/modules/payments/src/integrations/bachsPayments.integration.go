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
	http  *providerhttp.Client
	scope BachsAccountScope
}

type BachsAccountScope struct {
	Platform  bool
	AccountID string
}

type BachsPayment struct {
	Scope          BachsAccountScope
	ID             string
	CheckoutID     string
	Reference      string
	Status         string
	Currency       string
	AmountMinor    int64
	PaidMinor      *int64
	RemainingMinor *int64
}

type BachsCheckout struct {
	Scope         BachsAccountScope
	ID            string
	Reference     string
	Status        string
	PaymentStatus string
	PaymentID     string
}

// ConfirmExactSettlement checks correlation and exact amounts; it does not post funds.
func (payment BachsPayment) ConfirmExactSettlement(checkout BachsCheckout, currency string, amountMinor int64) error {
	if amountMinor <= 0 || (currency != "NGN" && currency != "USD") {
		return errors.New("bachs: invalid expected settlement amount or currency")
	}
	if !checkout.Scope.valid() || payment.Scope != checkout.Scope ||
		checkout.ID == "" || checkout.Reference == "" || checkout.PaymentID == "" ||
		payment.ID != checkout.PaymentID || payment.CheckoutID != checkout.ID || payment.Reference != checkout.Reference {
		return errors.New("bachs: checkout and payment do not match")
	}
	if checkout.Status != "completed" || payment.Status != "succeeded" ||
		(checkout.PaymentStatus != "" && checkout.PaymentStatus != "succeeded") {
		return errors.New("bachs: checkout or payment is not fully settled")
	}
	if payment.Currency != currency || payment.AmountMinor != amountMinor || payment.PaidMinor == nil ||
		*payment.PaidMinor != amountMinor || (payment.RemainingMinor != nil && *payment.RemainingMinor != 0) {
		return errors.New("bachs: settlement amount or currency does not match")
	}
	return nil
}

func (scope BachsAccountScope) valid() bool {
	return scope.Platform != (scope.AccountID != "") &&
		(scope.AccountID == "" || bachsPaymentIDPattern.MatchString(scope.AccountID))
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
	if !scope.valid() {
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
	return &BachsPaymentReader{scope: scope, http: &providerhttp.Client{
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
	bodyBytes, err := reader.get(ctx, "/v1/payments/"+paymentID)
	if err != nil {
		return BachsPayment{}, err
	}
	var body struct {
		PaymentID  string  `json:"payment_id"`
		CheckoutID *string `json:"checkout_id"`
		Reference  *string `json:"reference"`
		Status     string  `json:"status"`
		Currency   string  `json:"currency"`
		Amount     string  `json:"amount"`
		Paid       *string `json:"amount_paid"`
		Remaining  *string `json:"amount_remaining"`
	}
	if err := json.Unmarshal(bodyBytes, &body); err != nil {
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
		Scope: reader.scope, ID: body.PaymentID, Status: body.Status, Currency: body.Currency,
		AmountMinor: amount, PaidMinor: paid, RemainingMinor: remaining,
	}
	if body.Reference != nil {
		payment.Reference = *body.Reference
	}
	if body.CheckoutID != nil {
		if !bachsPaymentIDPattern.MatchString(*body.CheckoutID) {
			return BachsPayment{}, errors.New("bachs: invalid payment checkout ID")
		}
		payment.CheckoutID = *body.CheckoutID
	}
	return payment, nil
}

// GetCheckout retrieves the payment ID for a checkout without determining settlement.
func (reader *BachsPaymentReader) GetCheckout(ctx context.Context, checkoutID, expectedReference string) (BachsCheckout, error) {
	if !bachsPaymentIDPattern.MatchString(checkoutID) || expectedReference == "" {
		return BachsCheckout{}, errors.New("bachs: checkout ID and expected reference are required")
	}
	bodyBytes, err := reader.get(ctx, "/v1/checkout-sessions/"+checkoutID)
	if err != nil {
		return BachsCheckout{}, err
	}
	var body struct {
		ID            string  `json:"checkout_id"`
		Reference     *string `json:"reference"`
		Status        string  `json:"status"`
		PaymentStatus *string `json:"payment_status"`
		Charge        *struct {
			PaymentID string `json:"payment_id"`
		} `json:"charge"`
	}
	if err := json.Unmarshal(bodyBytes, &body); err != nil {
		return BachsCheckout{}, fmt.Errorf("bachs: invalid checkout response: %w", err)
	}
	if body.ID != checkoutID || body.Reference == nil || *body.Reference != expectedReference || body.Status == "" {
		return BachsCheckout{}, errors.New("bachs: mismatched or incomplete checkout response")
	}
	checkout := BachsCheckout{Scope: reader.scope, ID: body.ID, Reference: *body.Reference, Status: body.Status}
	if body.PaymentStatus != nil {
		checkout.PaymentStatus = *body.PaymentStatus
	}
	if body.Charge != nil {
		if !bachsPaymentIDPattern.MatchString(body.Charge.PaymentID) {
			return BachsCheckout{}, errors.New("bachs: invalid checkout payment ID")
		}
		checkout.PaymentID = body.Charge.PaymentID
	}
	return checkout, nil
}

func (reader *BachsPaymentReader) get(ctx context.Context, path string) ([]byte, error) {
	headers := make(http.Header)
	if reader.scope.AccountID != "" {
		headers.Set("X-Account-Id", reader.scope.AccountID)
	}
	response, err := reader.http.Do(ctx, providerhttp.Request{Method: http.MethodGet, Path: path, Headers: headers})
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bachs: lookup returned HTTP %d", response.StatusCode)
	}
	return response.Body, nil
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
