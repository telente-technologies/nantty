package integrations

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"nantty/modules/payments/src/integrations/providerHttp"
	"nantty/modules/payments/src/interfaces"
)

func bachsSavedCard(payment BachsPayment, checkout *BachsCheckout) *interfaces.CardAuthorization {
	if checkout == nil || checkout.CustomerID == "" || !validBachsId(checkout.CustomerID) || !strings.EqualFold(payment.PaymentMethod, "CARD") {
		return nil
	}
	if purpose, _ := checkout.Metadata["purpose"].(string); purpose != bachsCardVerificationPurpose {
		return nil
	}
	card := &interfaces.CardAuthorization{
		AuthorizationCode: bachsSavedCustomerPrefix + checkout.CustomerID, Signature: "bachs:" + checkout.CustomerID, Reusable: true, Channel: "card",
	}
	details := payment.Card
	if nested, found := details["card"].(map[string]any); found {
		details = nested
	}
	card.Brand = truncate(bachsDetailText(details, "card_brand", "brand"), 30)
	card.Last4 = truncate(bachsDetailText(details, "card_last4", "last4"), 4)
	card.ExpiryMonth, _ = strconv.Atoi(bachsDetailText(details, "card_exp_month", "exp_month"))
	card.ExpiryYear, _ = strconv.Atoi(bachsDetailText(details, "card_exp_year", "exp_year"))
	return card
}

func bachsDetailText(details map[string]any, keys ...string) string {
	for _, key := range keys {
		switch value := details[key].(type) {
		case string:
			return value
		case float64:
			return strconv.FormatInt(int64(value), 10)
		}
	}
	return ""
}

func (provider *BachsProvider) ChargeAuthorization(ctx context.Context, request interfaces.AuthorizationChargeRequest) (interfaces.AuthorizationChargeResult, error) {
	customer, found := strings.CutPrefix(request.AuthorizationCode, bachsSavedCustomerPrefix)
	if !found || !validBachsId(customer) || request.Reference == "" || len(request.Reference) > 128 || request.AmountMinor <= 0 {
		return interfaces.AuthorizationChargeResult{}, interfaces.ErrSavedCardNotForCustomer
	}
	currency := strings.ToUpper(strings.TrimSpace(request.Currency))
	if !provider.SupportsCurrency(currency) {
		return interfaces.AuthorizationChargeResult{}, interfaces.ErrCurrencyNotSupported
	}
	if err := bachsSplitIsPlatformOnly(interfaces.ChargeRequest{SettlementAccount: request.SettlementAccount, SplitShares: request.SplitShares}); err != nil {
		return interfaces.AuthorizationChargeResult{}, err
	}
	amount, err := bachsDecimal(request.AmountMinor, currency)
	if err != nil {
		return interfaces.AuthorizationChargeResult{}, err
	}
	body := map[string]any{"customer": customer, "amount": amount, "currency": currency, "reference": request.Reference, "metadata": bachsMetadata(request.Metadata)}
	var response bachsPaymentBody
	err = provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: "/v1/charges", body: body, idempotencyKey: "charge:" + request.Reference}, &response)
	var requestError *ProviderRequestError
	switch {
	case errors.Is(err, providerhttp.ErrOutcomeUnknown):
		return interfaces.AuthorizationChargeResult{Outcome: interfaces.OutcomePending}, nil
	case errors.As(err, &requestError) && requestError.StatusCode == http.StatusConflict:
		return interfaces.AuthorizationChargeResult{Outcome: interfaces.OutcomePending}, nil
	case err != nil && errors.As(err, &requestError) && requestError.IsDefinitiveRejection():
		return interfaces.AuthorizationChargeResult{}, errors.Join(interfaces.ErrSavedCardNotForCustomer, err)
	case err != nil:
		return interfaces.AuthorizationChargeResult{}, err
	}
	payment, err := provider.reader.convertPayment(response, "")
	if err != nil || payment.Reference != request.Reference {
		return interfaces.AuthorizationChargeResult{Outcome: interfaces.OutcomePending}, nil
	}
	result := interfaces.AuthorizationChargeResult{ProviderChargeId: payment.ID, Outcome: interfaces.OutcomePending}
	if payment.Status == "failed" {
		result.Outcome, result.FailureReason = interfaces.OutcomeFailed, truncate(firstNonEmptyString(payment.FailureMessage, "card declined"), 200)
	}
	return result, nil
}

func (provider *BachsProvider) clock() time.Time {
	if provider.Now != nil {
		return provider.Now()
	}
	return time.Now()
}
