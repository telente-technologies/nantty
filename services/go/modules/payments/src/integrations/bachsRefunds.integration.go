package integrations

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"nantty/modules/payments/src/interfaces"
)

type BachsRefund struct {
	Scope                BachsAccountScope
	ID                   string
	ChargeID             string
	Reference            string
	Status               string
	Currency             string
	RequestedAmountMinor int64
	RefundedAmountMinor  *int64
	FeeMinor             int64
	FeeBearer            string
}

type bachsRefundBody struct {
	ID        string  `json:"refund_id"`
	ChargeID  string  `json:"charge_id"`
	Reference string  `json:"reference"`
	Status    string  `json:"status"`
	Requested string  `json:"requested_amount"`
	Refunded  *string `json:"refunded_amount"`
	Fee       string  `json:"refund_fee_amount"`
	FeeBearer string  `json:"fee_bearer"`
	Reason    *string `json:"reason"`
}

func BachsRefundOutcome(status string) interfaces.ProviderOutcome {
	switch strings.ToLower(status) {
	case "success", "succeeded", "paid":
		return interfaces.OutcomeSucceeded
	case "failed":
		return interfaces.OutcomeFailed
	}
	return interfaces.OutcomePending
}

func (reader *BachsPaymentReader) GetRefund(ctx context.Context, refundID, chargeID, reference, currency string) (BachsRefund, error) {
	if !bachsPaymentIDPattern.MatchString(refundID) || !bachsPaymentIDPattern.MatchString(chargeID) || reference == "" {
		return BachsRefund{}, errors.New("bachs: refund ID, charge ID and reference are required")
	}
	if !reader.supports(currency) {
		return BachsRefund{}, fmt.Errorf("bachs: %w", interfaces.ErrCurrencyNotSupported)
	}
	var body bachsRefundBody
	if err := reader.get(ctx, bachsPath("refunds", refundID), &body); err != nil {
		return BachsRefund{}, err
	}
	if body.ID != refundID || body.ChargeID != chargeID || body.Reference != reference || body.Status == "" ||
		(body.FeeBearer != "org" && body.FeeBearer != "customer") {
		return BachsRefund{}, errors.New("bachs: mismatched or incomplete refund response")
	}
	requested, err := bachsAmount(body.Requested, currency)
	if err != nil || requested <= 0 {
		return BachsRefund{}, errors.New("bachs: invalid requested refund amount")
	}
	refunded, err := bachsOptionalAmount(body.Refunded, currency)
	if err != nil {
		return BachsRefund{}, fmt.Errorf("bachs: invalid refunded amount: %w", err)
	}
	fee, err := bachsAmount(body.Fee, currency)
	if err != nil {
		return BachsRefund{}, fmt.Errorf("bachs: invalid refund fee: %w", err)
	}
	return BachsRefund{
		Scope: reader.scope, ID: body.ID, ChargeID: body.ChargeID, Reference: body.Reference, Status: body.Status, Currency: currency,
		RequestedAmountMinor: requested, RefundedAmountMinor: refunded, FeeMinor: fee, FeeBearer: body.FeeBearer,
	}, nil
}

func (provider *BachsProvider) RefundCharge(ctx context.Context, request interfaces.RefundRequest) (interfaces.RefundResult, error) {
	if request.RefundReference == "" || len(request.RefundReference) > 128 || strings.ContainsAny(request.RefundReference, "\r\n") {
		return interfaces.RefundResult{}, interfaces.RefundNotSubmitted(errors.New("bachs: a refund needs a reference of at most 128 characters"))
	}
	if request.AmountMinor < 0 || (!request.FullRefund && request.AmountMinor <= 0) {
		return interfaces.RefundResult{}, interfaces.RefundNotSubmitted(errors.New("bachs: a refund needs a positive amount"))
	}
	if request.ProviderChargeId == "" {
		resolved, err := provider.paymentForCheckout(ctx, request.ProviderCheckoutId, request.ChargeReference)
		if err != nil {
			return interfaces.RefundResult{}, interfaces.RefundNotSubmitted(err)
		}
		request.ProviderChargeId = resolved
	}
	if !validBachsId(request.ProviderChargeId) {
		return interfaces.RefundResult{}, interfaces.RefundNotSubmitted(errors.New("bachs: a refund needs the verified payment id"))
	}
	payment, err := provider.reader.GetPayment(ctx, request.ProviderChargeId)
	if err != nil {
		return interfaces.RefundResult{}, interfaces.RefundNotSubmitted(err)
	}
	if !payment.IsRefundable {
		return interfaces.RefundResult{}, interfaces.RefundNotSubmitted(errors.New("bachs: payment is not refundable"))
	}
	method := strings.ToLower(strings.TrimSpace(payment.PaymentMethod))
	if payment.Currency == "NGN" && method != "card" {
		return interfaces.RefundResult{}, interfaces.RefundNotSubmitted(errors.New("bachs: NGN refunds require a card payment"))
	}
	if request.ChargeReference != "" && payment.Reference != request.ChargeReference {
		return interfaces.RefundResult{}, interfaces.RefundNotSubmitted(errors.New("bachs: the payment does not belong to this charge reference"))
	}
	currency := strings.ToUpper(strings.TrimSpace(request.Currency))
	if currency != "" && currency != payment.Currency {
		return interfaces.RefundResult{}, interfaces.RefundNotSubmitted(fmt.Errorf("bachs: refund currency %s differs from the settled %s", currency, payment.Currency))
	}
	body := map[string]any{"charge_id": payment.ID, "reference": request.RefundReference, "fee_bearer": "org"}
	if reason := strings.TrimSpace(request.Reason); reason != "" {
		body["reason"] = truncate(reason, 250)
	}
	if !request.FullRefund {
		if payment.PaidMinor != nil && request.AmountMinor > *payment.PaidMinor {
			return interfaces.RefundResult{}, interfaces.RefundNotSubmitted(errors.New("bachs: the refund exceeds the amount paid"))
		}
		amount, err := bachsDecimal(request.AmountMinor, payment.Currency)
		if err != nil {
			return interfaces.RefundResult{}, interfaces.RefundNotSubmitted(err)
		}
		body["amount"] = amount
	}
	var refund bachsRefundBody
	err = provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: "/v1/refunds", body: body, idempotencyKey: request.RefundReference}, &refund)
	var requestError *ProviderRequestError
	if errors.As(err, &requestError) && requestError.StatusCode == http.StatusConflict {
		existing, found, lookupErr := provider.findRefundForCharge(ctx, payment.ID, request.RefundReference)
		if lookupErr == nil && found {
			return existing, nil
		}
		return interfaces.RefundResult{}, err
	}
	if err != nil {
		return interfaces.RefundResult{}, err
	}
	if !validBachsId(refund.ID) {
		return interfaces.RefundResult{}, fmt.Errorf("%w: bachs accepted the refund without a usable id", interfaces.ErrProviderUnavailable)
	}
	if refund.ChargeID != payment.ID || refund.Reference != request.RefundReference {
		return interfaces.RefundResult{ProviderRefundId: refund.ID, Outcome: interfaces.OutcomePending, FailureReason: "bachs returned a refund that does not match the request; confirm it by hand"}, nil
	}
	return bachsRefundResult(refund), nil
}

func bachsRefundResult(refund bachsRefundBody) interfaces.RefundResult {
	result := interfaces.RefundResult{ProviderRefundId: refund.ID, Outcome: BachsRefundOutcome(refund.Status)}
	if result.Outcome == interfaces.OutcomeFailed {
		result.FailureReason = "bachs refund failed"
	}
	return result
}

func (provider *BachsProvider) findRefundForCharge(ctx context.Context, chargeId, reference string) (interfaces.RefundResult, bool, error) {
	var refund bachsRefundBody
	err := provider.reader.get(ctx, bachsPath("refunds", "by-charge", chargeId), &refund)
	if err != nil && !isBachsNotFound(err) {
		return interfaces.RefundResult{}, false, err
	}
	if err == nil && refund.ChargeID == chargeId && refund.Reference == reference && validBachsId(refund.ID) {
		return bachsRefundResult(refund), true, nil
	}
	return provider.scanRefunds(ctx, chargeId, reference)
}

func (provider *BachsProvider) scanRefunds(ctx context.Context, chargeId, reference string) (interfaces.RefundResult, bool, error) {
	for offset := 0; offset < 1_000; offset += 100 {
		var page struct {
			Total int               `json:"total"`
			Items []bachsRefundBody `json:"items"`
		}
		err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: "/v1/refunds", query: url.Values{"limit": {"100"}, "offset": {strconv.Itoa(offset)}}}, &page)
		if isBachsNotFound(err) {
			return interfaces.RefundResult{}, false, nil
		}
		if err != nil {
			return interfaces.RefundResult{}, false, err
		}
		for _, item := range page.Items {
			if item.ChargeID == chargeId && item.Reference == reference && validBachsId(item.ID) {
				return bachsRefundResult(item), true, nil
			}
		}
		if len(page.Items) < 100 || offset+len(page.Items) >= page.Total {
			return interfaces.RefundResult{}, false, nil
		}
	}
	return interfaces.RefundResult{}, false, errors.Join(interfaces.ErrProviderUnavailable, errors.New("bachs refund history exceeded the scan limit"))
}

func (provider *BachsProvider) FindRefundByReference(ctx context.Context, lookup interfaces.RefundLookup) (interfaces.RefundResult, bool, error) {
	if lookup.ProviderChargeId == "" {
		resolved, err := provider.paymentForCheckout(ctx, lookup.ProviderCheckoutId, lookup.ChargeReference)
		if err != nil {
			return interfaces.RefundResult{}, false, errors.Join(interfaces.ErrProviderUnavailable, err)
		}
		lookup.ProviderChargeId = resolved
	}
	if !validBachsId(lookup.ProviderChargeId) || lookup.RefundReference == "" {
		return interfaces.RefundResult{}, false, errors.Join(interfaces.ErrProviderUnavailable, errors.New("bachs refund reconciliation requires the verified payment id and refund reference"))
	}
	return provider.findRefundForCharge(ctx, lookup.ProviderChargeId, lookup.RefundReference)
}

func (provider *BachsProvider) ReadRefund(ctx context.Context, providerRefundId string) (interfaces.RefundResult, error) {
	if !validBachsId(providerRefundId) {
		return interfaces.RefundResult{}, errors.New("bachs: invalid refund id")
	}
	var refund bachsRefundBody
	if err := provider.reader.get(ctx, bachsPath("refunds", providerRefundId), &refund); err != nil {
		return interfaces.RefundResult{}, err
	}
	if refund.ID != providerRefundId {
		return interfaces.RefundResult{}, errors.New("bachs: mismatched refund response")
	}
	return bachsRefundResult(refund), nil
}

func (provider *BachsProvider) paymentForCheckout(ctx context.Context, checkoutId, reference string) (string, error) {
	if !validBachsId(checkoutId) || reference == "" {
		return "", errors.New("bachs: a refund needs the verified payment or its checkout")
	}
	checkout, err := provider.reader.GetCheckout(ctx, checkoutId, reference)
	if err != nil {
		return "", err
	}
	if checkout.PaymentID == "" {
		return "", errors.New("bachs: the checkout has no payment to refund")
	}
	return checkout.PaymentID, nil
}
