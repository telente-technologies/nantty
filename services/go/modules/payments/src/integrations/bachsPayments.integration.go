package integrations

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"nantty/modules/payments/src/interfaces"
)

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
	FeeMinor       *int64
	IsRefundable   bool
	PaymentMethod  string
	CustomerEmail  string
	FailureMessage string
	SubscriptionID string
	Card           map[string]any
}

type BachsCheckout struct {
	Scope         BachsAccountScope
	ID            string
	Reference     string
	Status        string
	PaymentStatus string
	PaymentID     string
	Currency      string
	AmountMinor   int64
	CustomerID    string
	Metadata      map[string]any
}

func (payment BachsPayment) ConfirmExactSettlement(checkout BachsCheckout, currency string, amountMinor int64) error {
	if amountMinor <= 0 || currency == "" {
		return errors.New("bachs: invalid expected settlement amount or currency")
	}
	if !checkout.Scope.valid() || payment.Scope != checkout.Scope ||
		checkout.ID == "" || checkout.Reference == "" || checkout.PaymentID == "" ||
		payment.ID != checkout.PaymentID || payment.CheckoutID != checkout.ID || payment.Reference != checkout.Reference {
		return errors.New("bachs: checkout and payment do not match")
	}
	if checkout.Status != "completed" || (checkout.PaymentStatus != "" && checkout.PaymentStatus != "succeeded") {
		return errors.New("bachs: checkout or payment is not fully settled")
	}
	return payment.confirmExactAmount(currency, amountMinor)
}

func (payment BachsPayment) confirmExactAmount(currency string, amountMinor int64) error {
	if payment.Status != "succeeded" {
		return errors.New("bachs: checkout or payment is not fully settled")
	}
	if payment.Currency != currency || payment.AmountMinor != amountMinor || payment.PaidMinor == nil ||
		*payment.PaidMinor != amountMinor || (payment.RemainingMinor != nil && *payment.RemainingMinor != 0) {
		return errors.New("bachs: settlement amount or currency does not match")
	}
	return nil
}

type bachsPaymentBody struct {
	PaymentID      string         `json:"payment_id"`
	CheckoutID     *string        `json:"checkout_id"`
	Reference      *string        `json:"reference"`
	Status         string         `json:"status"`
	Currency       string         `json:"currency"`
	Amount         string         `json:"amount"`
	Paid           *string        `json:"amount_paid"`
	Remaining      *string        `json:"amount_remaining"`
	FailureMessage *string        `json:"failure_message"`
	IsRefundable   *bool          `json:"is_refundable"`
	PaymentMethod  *string        `json:"payment_method"`
	SubscriptionID *string        `json:"subscription_id"`
	Details        map[string]any `json:"payment_method_details"`
	Fees           *struct {
		Amount   string `json:"amount"`
		Currency string `json:"currency"`
	} `json:"fees"`
	Customer *struct {
		Email *string `json:"email"`
	} `json:"customer"`
}

func (reader *BachsPaymentReader) GetPayment(ctx context.Context, paymentID string) (BachsPayment, error) {
	return reader.getPaymentIn(ctx, paymentID, "")
}

func (reader *BachsPaymentReader) getPaymentIn(ctx context.Context, paymentID, accountId string) (BachsPayment, error) {
	if !bachsPaymentIDPattern.MatchString(paymentID) {
		return BachsPayment{}, errors.New("bachs: invalid payment ID")
	}
	var body bachsPaymentBody
	if err := reader.send(ctx, bachsCall{method: "GET", path: bachsPath("payments", paymentID), accountId: accountId}, &body); err != nil {
		return BachsPayment{}, err
	}
	if body.PaymentID != paymentID {
		return BachsPayment{}, errors.New("bachs: mismatched or incomplete payment response")
	}
	return reader.convertPayment(body, accountId)
}

func (reader *BachsPaymentReader) convertPayment(body bachsPaymentBody, accountId string) (BachsPayment, error) {
	if body.PaymentID == "" || body.Status == "" {
		return BachsPayment{}, errors.New("bachs: mismatched or incomplete payment response")
	}
	if !reader.supports(body.Currency) {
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
	scope := reader.scope
	if accountId != "" {
		scope = BachsAccountScope{AccountID: accountId}
	}
	payment := BachsPayment{
		Scope: scope, ID: body.PaymentID, Status: body.Status, Currency: body.Currency,
		AmountMinor: amount, PaidMinor: paid, RemainingMinor: remaining, Card: body.Details,
	}
	if body.Fees != nil && body.Fees.Currency == body.Currency {
		fee, err := bachsAmount(body.Fees.Amount, body.Currency)
		if err != nil {
			return BachsPayment{}, fmt.Errorf("bachs: invalid fee amount: %w", err)
		}
		payment.FeeMinor = &fee
	}
	if body.Reference != nil {
		payment.Reference = *body.Reference
	}
	if body.CheckoutID != nil && *body.CheckoutID != "" {
		if !bachsPaymentIDPattern.MatchString(*body.CheckoutID) {
			return BachsPayment{}, errors.New("bachs: invalid payment checkout ID")
		}
		payment.CheckoutID = *body.CheckoutID
	}
	payment.IsRefundable = body.IsRefundable != nil && *body.IsRefundable
	if body.PaymentMethod != nil {
		payment.PaymentMethod = *body.PaymentMethod
	}
	if body.FailureMessage != nil {
		payment.FailureMessage = truncate(*body.FailureMessage, 200)
	}
	if body.SubscriptionID != nil {
		payment.SubscriptionID = *body.SubscriptionID
	}
	if body.Customer != nil && body.Customer.Email != nil {
		payment.CustomerEmail = strings.ToLower(strings.TrimSpace(*body.Customer.Email))
	}
	return payment, nil
}

func (reader *BachsPaymentReader) GetCheckout(ctx context.Context, checkoutID, expectedReference string) (BachsCheckout, error) {
	if !bachsPaymentIDPattern.MatchString(checkoutID) || expectedReference == "" {
		return BachsCheckout{}, errors.New("bachs: checkout ID and expected reference are required")
	}
	var body struct {
		ID            string         `json:"checkout_id"`
		Reference     *string        `json:"reference"`
		Status        string         `json:"status"`
		PaymentStatus *string        `json:"payment_status"`
		Amount        *string        `json:"amount"`
		Currency      string         `json:"currency"`
		Metadata      map[string]any `json:"metadata"`
		Customer      *struct {
			ID *string `json:"id"`
		} `json:"customer"`
		Charge *struct {
			PaymentID string `json:"payment_id"`
		} `json:"charge"`
	}
	if err := reader.get(ctx, bachsPath("checkout-sessions", checkoutID), &body); err != nil {
		return BachsCheckout{}, err
	}
	if body.ID != checkoutID || body.Reference == nil || *body.Reference != expectedReference || body.Status == "" {
		return BachsCheckout{}, errors.New("bachs: mismatched or incomplete checkout response")
	}
	checkout := BachsCheckout{Scope: reader.scope, ID: body.ID, Reference: *body.Reference, Status: body.Status, Currency: body.Currency, Metadata: body.Metadata}
	if body.PaymentStatus != nil {
		checkout.PaymentStatus = *body.PaymentStatus
	}
	if body.Amount != nil && reader.supports(body.Currency) {
		if amount, err := bachsAmount(*body.Amount, body.Currency); err == nil {
			checkout.AmountMinor = amount
		}
	}
	if body.Customer != nil && body.Customer.ID != nil {
		checkout.CustomerID = *body.Customer.ID
	}
	if body.Charge != nil {
		if !bachsPaymentIDPattern.MatchString(body.Charge.PaymentID) {
			return BachsCheckout{}, errors.New("bachs: invalid checkout payment ID")
		}
		checkout.PaymentID = body.Charge.PaymentID
	}
	return checkout, nil
}
