package integrations

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"nantty/modules/payments/src/integrations/providerHttp"
	"nantty/modules/payments/src/interfaces"
)

const (
	bachsCardVerificationPurpose = "card_verification"
	bachsSavedCustomerPrefix     = "bachs-cust:"
	bachsPlatformShareSubaccount = "main"
)

var bachsMobileMoneyCurrencies = map[string]bool{"GHS": true, "KES": true, "TZS": true, "UGX": true, "XAF": true, "XOF": true, "RWF": true, "MWK": true, "ZMW": true}

func BachsPaymentMethodTypes(currency string, channels []string) []string {
	wanted := map[string]bool{}
	for _, channel := range channels {
		wanted[strings.ToLower(strings.TrimSpace(channel))] = true
	}
	var methods []string
	if wanted["card"] && (currency == "NGN" || currency == "USD") {
		methods = append(methods, currency+"_CARD")
	}
	if (wanted["bank_transfer"] || wanted["bank"]) && currency == "NGN" {
		methods = append(methods, "NGN_BANK_TRANSFER")
	}
	if (wanted["mobile_money"] || wanted["momo"]) && bachsMobileMoneyCurrencies[currency] {
		methods = append(methods, "MOMO_"+currency)
	}
	return methods
}

func bachsMetadata(source map[string]string) map[string]string {
	priority := []string{"purpose", "paymentIntentId", "subjectId"}
	result := map[string]string{}
	for _, key := range priority {
		if value, found := source[key]; found && value != "" {
			result[key] = truncate(value, 200)
		}
	}
	keys := make([]string, 0, len(source))
	for key := range source {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if len(result) >= 20 {
			break
		}
		if _, taken := result[key]; taken || source[key] == "" || len(key) > 40 {
			continue
		}
		result[key] = truncate(source[key], 200)
	}
	return result
}

func bachsSplitIsPlatformOnly(request interfaces.ChargeRequest) error {
	if request.SettlementAccount != "" || request.PlatformShareMinor != 0 {
		return fmt.Errorf("%w: bachs destination charges need a non-zero platform fee and connected-account ledger postings Nantty does not use", interfaces.ErrCapabilityNotSupported)
	}
	for _, share := range request.SplitShares {
		if share.Subaccount != bachsPlatformShareSubaccount {
			return fmt.Errorf("%w: bachs cannot split one checkout across several sub-accounts", interfaces.ErrCapabilityNotSupported)
		}
	}
	return nil
}

func validBachsCheckoutUrl(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || parsed.Port() != "" {
		return false
	}
	return parsed.Host == BachsCheckoutHost || parsed.Host == BachsSandboxCheckoutHost
}

func (provider *BachsProvider) InitializeCharge(ctx context.Context, request interfaces.ChargeRequest) (interfaces.ChargeSession, error) {
	if request.CustomerEmail == "" || request.Reference == "" || len(request.Reference) > 128 || request.AmountMinor <= 0 {
		return interfaces.ChargeSession{}, errors.New("bachs: a charge needs the account email, a reference of at most 128 characters and a positive amount")
	}
	currency := strings.ToUpper(strings.TrimSpace(request.Currency))
	if !provider.SupportsCurrency(currency) {
		return interfaces.ChargeSession{}, interfaces.ErrCurrencyNotSupported
	}
	if err := bachsSplitIsPlatformOnly(request); err != nil {
		return interfaces.ChargeSession{}, err
	}
	minutes := request.ExpiresInMinutes
	if minutes <= 0 || minutes > 1440 {
		minutes = 30
	}
	customer := map[string]any{"email": request.CustomerEmail}
	if name := strings.TrimSpace(request.CustomerLabel); name != "" {
		customer["name"] = truncate(name, 120)
	}
	body := map[string]any{
		"reference": request.Reference, "success_url": request.SuccessUrl, "cancel_url": request.SuccessUrl,
		"expires_in_minutes": minutes, "metadata": bachsMetadata(request.Metadata), "customer": customer,
	}
	if request.PlanCode != "" {
		if !validBachsId(request.PlanCode) {
			return interfaces.ChargeSession{}, errors.New("bachs: invalid recurring product")
		}
		body["product_cart"] = []map[string]any{{"product_id": request.PlanCode, "quantity": 1}}
	} else {
		amount, err := bachsDecimal(request.AmountMinor, currency)
		if err != nil {
			return interfaces.ChargeSession{}, err
		}
		body["pricing"] = map[string]any{"currency": currency, "amount": amount, "price_type": "fixed"}
		methods := BachsPaymentMethodTypes(currency, request.Channels)
		if request.Metadata["purpose"] == bachsCardVerificationPurpose {
			methods = BachsPaymentMethodTypes(currency, []string{"card"})
			body["save_payment_method"], body["customer_creation"] = true, "always"
		}
		if len(methods) == 0 {
			return interfaces.ChargeSession{}, interfaces.ErrCurrencyNotSupported
		}
		body["payment_method_types"] = methods
	}
	var response struct {
		CheckoutID  string  `json:"checkout_id"`
		CheckoutUrl string  `json:"checkout_url"`
		Reference   *string `json:"reference"`
		ExpiresAt   *string `json:"expires_at"`
	}
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: "/v1/checkout-sessions", body: body, idempotencyKey: "checkout:" + request.Reference}, &response); err != nil {
		return interfaces.ChargeSession{}, err
	}
	if !validBachsId(response.CheckoutID) || response.Reference == nil || *response.Reference != request.Reference || !validBachsCheckoutUrl(response.CheckoutUrl) {
		return interfaces.ChargeSession{}, fmt.Errorf("%w: bachs returned an unexpected checkout session", interfaces.ErrProviderUnavailable)
	}
	return interfaces.ChargeSession{CheckoutUrl: response.CheckoutUrl, ProviderCheckoutId: response.CheckoutID, ExpiresAt: bachsTime(response.ExpiresAt)}, nil
}

func (provider *BachsProvider) VerifyCharge(ctx context.Context, lookup interfaces.ChargeLookup) (interfaces.ChargeVerification, error) {
	if lookup.Reference == "" {
		return interfaces.ChargeVerification{}, errors.New("bachs: charge verification needs the payment reference")
	}
	pending := interfaces.ChargeVerification{Reference: lookup.Reference, Outcome: interfaces.OutcomePending}
	var checkout *BachsCheckout
	paymentId := lookup.ProviderChargeId
	if lookup.ProviderCheckoutId != "" {
		found, err := provider.reader.GetCheckout(ctx, lookup.ProviderCheckoutId, lookup.Reference)
		if err != nil {
			return interfaces.ChargeVerification{}, err
		}
		checkout = &found
		if paymentId == "" {
			paymentId = found.PaymentID
		}
	}
	if paymentId == "" {
		if checkout != nil && (checkout.Status == "expired" || checkout.Status == "cancelled") {
			pending.Outcome, pending.FailureReason = interfaces.OutcomeFailed, "checkout "+checkout.Status
			pending.AmountMinor, pending.Currency = checkout.AmountMinor, checkout.Currency
		}
		return pending, nil
	}
	if !validBachsId(paymentId) {
		return pending, nil
	}
	payment, err := provider.reader.GetPayment(ctx, paymentId)
	if isBachsNotFound(err) {
		return pending, nil
	}
	if err != nil {
		return interfaces.ChargeVerification{}, err
	}
	if payment.Reference != lookup.Reference || (checkout != nil && payment.CheckoutID != "" && payment.CheckoutID != checkout.ID) {
		return pending, nil
	}
	if checkout != nil && checkout.PaymentID != payment.ID {
		checkout = nil
	}
	return bachsVerification(lookup.Reference, payment, checkout), nil
}

func bachsVerification(reference string, payment BachsPayment, checkout *BachsCheckout) interfaces.ChargeVerification {
	verification := interfaces.ChargeVerification{
		Reference: reference, Outcome: interfaces.OutcomePending, AmountMinor: payment.AmountMinor, Currency: payment.Currency,
		ProviderChargeId: payment.ID, Channel: strings.ToLower(payment.PaymentMethod), CustomerEmail: payment.CustomerEmail,
	}
	if checkout != nil {
		verification.ProviderCustomerId = checkout.CustomerID
	}
	paid := int64(0)
	if payment.PaidMinor != nil {
		paid = *payment.PaidMinor
	}
	checkoutOpen := checkout != nil && checkout.Status == "open"
	switch payment.Status {
	case "succeeded":
		if checkout != nil && (checkout.Status != "completed" || (checkout.PaymentStatus != "" && checkout.PaymentStatus != "succeeded")) {
			return verification
		}
		if payment.confirmExactAmount(payment.Currency, payment.AmountMinor) != nil {
			if checkoutOpen {
				return verification
			}
			verification.Outcome, verification.AmountMinor = interfaces.OutcomeFailed, paid
			verification.FailureReason = fmt.Sprintf("amountMismatch: bachs reported %d paid of %d %s", paid, payment.AmountMinor, payment.Currency)
			return verification
		}
		verification.Outcome = interfaces.OutcomeSucceeded
		if payment.FeeMinor != nil {
			verification.ProviderFeeMinor = *payment.FeeMinor
		}
		verification.Authorization = bachsSavedCard(payment, checkout)
	case "underpaid", "overpaid":
		if payment.Status == "underpaid" && checkoutOpen {
			return verification
		}
		verification.Outcome, verification.AmountMinor = interfaces.OutcomeFailed, paid
		verification.FailureReason = fmt.Sprintf("%s: bachs reported %d paid of %d %s", payment.Status, paid, payment.AmountMinor, payment.Currency)
	case "failed", "expired", "cancelled", "refunded", "partially_refunded", "auto_refunded":
		verification.Outcome = interfaces.OutcomeFailed
		verification.FailureReason = payment.Status
		if payment.FailureMessage != "" {
			verification.FailureReason = truncate(payment.Status+": "+payment.FailureMessage, 200)
		}
	}
	return verification
}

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
