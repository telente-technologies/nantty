package integrations

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"nantty/modules/payments/src/interfaces"
)

type bachsDisputeBody struct {
	ID          string  `json:"dispute_id"`
	ChargeID    *string `json:"charge_id"`
	Amount      string  `json:"amount"`
	Currency    string  `json:"currency"`
	Status      string  `json:"status"`
	Reason      *string `json:"reason"`
	ResponseDue *string `json:"response_deadline_at"`
}

func (reader *BachsPaymentReader) convertDispute(body bachsDisputeBody) (interfaces.ProviderDispute, error) {
	if !validBachsId(body.ID) || body.Status == "" {
		return interfaces.ProviderDispute{}, fmt.Errorf("%w: bachs returned an incomplete dispute", interfaces.ErrProviderUnavailable)
	}
	if !reader.supports(body.Currency) {
		return interfaces.ProviderDispute{}, fmt.Errorf("bachs: %w", interfaces.ErrCurrencyNotSupported)
	}
	amount, err := bachsAmount(body.Amount, body.Currency)
	if err != nil || amount <= 0 {
		return interfaces.ProviderDispute{}, fmt.Errorf("%w: bachs returned an invalid dispute amount", interfaces.ErrProviderUnavailable)
	}
	dispute := interfaces.ProviderDispute{
		ProviderDisputeId: body.ID, AmountMinor: amount, Currency: body.Currency, Status: BachsDisputeStatus(body.Status), ResponseDeadlineAt: bachsTime(body.ResponseDue),
	}
	if body.ChargeID != nil {
		dispute.ProviderChargeId = *body.ChargeID
	}
	if body.Reason != nil {
		dispute.Reason = truncate(*body.Reason, 200)
	}
	return dispute, nil
}

func (provider *BachsProvider) listDisputes(ctx context.Context, status string, since *time.Time) ([]interfaces.ProviderDispute, error) {
	var disputes []interfaces.ProviderDispute
	for offset := 0; offset < 5_000; offset += 100 {
		query := url.Values{"status": {status}, "limit": {"100"}, "offset": {strconv.Itoa(offset)}}
		if since != nil {
			query.Set("from_date", since.UTC().Format(time.RFC3339))
		}
		var page struct {
			Total int                `json:"total"`
			Items []bachsDisputeBody `json:"items"`
		}
		if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: "/v1/disputes", query: query}, &page); err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			dispute, err := provider.reader.convertDispute(item)
			if err != nil {
				return nil, err
			}
			disputes = append(disputes, dispute)
		}
		if len(page.Items) < 100 || offset+len(page.Items) >= page.Total {
			return disputes, nil
		}
	}
	return nil, errors.Join(interfaces.ErrProviderUnavailable, errors.New("bachs dispute history exceeded the pagination limit"))
}

func (provider *BachsProvider) ListOpenDisputes(ctx context.Context) ([]interfaces.ProviderDispute, error) {
	var disputes []interfaces.ProviderDispute
	for _, status := range []string{"needs_response", "under_review"} {
		page, err := provider.listDisputes(ctx, status, nil)
		if err != nil {
			return nil, err
		}
		disputes = append(disputes, page...)
	}
	return disputes, nil
}

func (provider *BachsProvider) ListResolvedDisputes(ctx context.Context, since time.Time) ([]interfaces.ProviderDispute, error) {
	var disputes []interfaces.ProviderDispute
	for _, status := range []string{"won", "lost", "closed", "prevented"} {
		page, err := provider.listDisputes(ctx, status, &since)
		if err != nil {
			return nil, err
		}
		disputes = append(disputes, page...)
	}
	return disputes, nil
}

func (provider *BachsProvider) ReadDispute(ctx context.Context, providerDisputeId string) (interfaces.ProviderDispute, error) {
	if !validBachsId(providerDisputeId) {
		return interfaces.ProviderDispute{}, errors.New("bachs: invalid dispute id")
	}
	var body bachsDisputeBody
	if err := provider.reader.get(ctx, bachsPath("disputes", providerDisputeId), &body); err != nil {
		return interfaces.ProviderDispute{}, err
	}
	if body.ID != providerDisputeId {
		return interfaces.ProviderDispute{}, fmt.Errorf("%w: bachs returned another dispute", interfaces.ErrProviderUnavailable)
	}
	return provider.reader.convertDispute(body)
}

func (provider *BachsProvider) SubmitDisputeEvidence(ctx context.Context, evidence interfaces.DisputeEvidence) error {
	if !validBachsId(evidence.ProviderDisputeId) {
		return errors.New("bachs: invalid dispute id")
	}
	body := map[string]any{}
	for key, value := range map[string]string{
		"customer_name": evidence.CustomerName, "customer_email_address": evidence.CustomerEmail,
		"product_description": evidence.ProductDescription, "notes": evidence.Notes,
	} {
		if value = strings.TrimSpace(value); value != "" {
			body[key] = truncate(value, 2_000)
		}
	}
	if len(body) == 0 {
		return errors.New("bachs: dispute evidence is empty")
	}
	path := bachsPath("disputes", evidence.ProviderDisputeId, "evidence")
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodPatch, path: path, body: body}, nil); err != nil {
		return err
	}
	return provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: bachsPath("disputes", evidence.ProviderDisputeId, "submit"), body: map[string]any{}, idempotencyKey: "dispute-submit:" + evidence.ProviderDisputeId}, nil)
}

func bachsInterval(interval string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(interval)) {
	case "day", "daily":
		return "day", true
	case "week", "weekly":
		return "week", true
	case "month", "monthly":
		return "month", true
	case "year", "yearly", "annually", "annual":
		return "year", true
	}
	return "", false
}

func (provider *BachsProvider) CreateRecurringPlan(ctx context.Context, request interfaces.RecurringPlanRequest) (string, error) {
	currency := strings.ToUpper(strings.TrimSpace(request.Currency))
	interval, known := bachsInterval(request.Interval)
	if !known || strings.TrimSpace(request.Name) == "" {
		return "", errors.New("bachs: a recurring plan needs a name and a day, week, month or year interval")
	}
	if !provider.SupportsCurrency(currency) || currency != "USD" {
		return "", fmt.Errorf("%w: bachs bills subscriptions in USD only", interfaces.ErrCurrencyNotSupported)
	}
	amount, err := bachsDecimal(request.AmountMinor, currency)
	if err != nil {
		return "", err
	}
	body := map[string]any{
		"name": truncate(request.Name, 255), "price": map[string]any{"currency": currency, "price_type": "fixed", "amount": amount},
		"billing_cycle": map[string]any{"interval": interval, "frequency": 1},
	}
	var product struct {
		ID string `json:"id"`
	}
	key := "plan:" + currency + ":" + amount + ":" + interval + ":" + truncate(request.Name, 120)
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: "/v1/products", body: body, idempotencyKey: key}, &product); err != nil {
		return "", err
	}
	if !validBachsId(product.ID) {
		return "", fmt.Errorf("%w: bachs returned no product id", interfaces.ErrProviderUnavailable)
	}
	return product.ID, nil
}

func (provider *BachsProvider) CreateSubscription(context.Context, interfaces.SubscriptionRequest) (interfaces.ProviderSubscription, error) {
	return interfaces.ProviderSubscription{}, fmt.Errorf("%w: bachs subscriptions start only from a recurring-product checkout", interfaces.ErrCapabilityNotSupported)
}

func (provider *BachsProvider) DisableSubscription(ctx context.Context, subscriptionCode, _ string) error {
	if !validBachsId(subscriptionCode) {
		return errors.New("bachs: invalid subscription id")
	}
	var subscription struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	err := provider.reader.send(ctx, bachsCall{method: http.MethodDelete, path: bachsPath("subscriptions", subscriptionCode), body: map[string]any{"cancel_at_period_end": true}}, &subscription)
	if err != nil {
		return err
	}
	if subscription.ID != "" && subscription.ID != subscriptionCode {
		return fmt.Errorf("%w: bachs cancelled another subscription", interfaces.ErrProviderUnavailable)
	}
	return nil
}

func (provider *BachsProvider) ReadSubscription(ctx context.Context, subscriptionCode string) (interfaces.ProviderSubscriptionUpdate, error) {
	if !validBachsId(subscriptionCode) {
		return interfaces.ProviderSubscriptionUpdate{}, errors.New("bachs: invalid subscription id")
	}
	var body struct {
		ID       string  `json:"id"`
		Status   string  `json:"status"`
		PeriodTo *string `json:"current_period_end"`
		TrialEnd *string `json:"trial_end"`
		Customer *struct {
			CustomerID string `json:"customer_id"`
		} `json:"customer"`
		Product *struct {
			ID string `json:"id"`
		} `json:"product"`
	}
	if err := provider.reader.get(ctx, bachsPath("subscriptions", subscriptionCode), &body); err != nil {
		return interfaces.ProviderSubscriptionUpdate{}, err
	}
	if body.ID != subscriptionCode || body.Status == "" {
		return interfaces.ProviderSubscriptionUpdate{}, fmt.Errorf("%w: bachs returned another subscription", interfaces.ErrProviderUnavailable)
	}
	update := interfaces.ProviderSubscriptionUpdate{ProviderSubscriptionId: body.ID, Status: body.Status, CurrentPeriodEndsAt: bachsTime(body.PeriodTo), TrialEndsAt: bachsTime(body.TrialEnd)}
	if body.Customer != nil {
		update.ProviderCustomerId = body.Customer.CustomerID
	}
	if body.Product != nil {
		update.PlanCode = body.Product.ID
	}
	return update, nil
}

func (provider *BachsProvider) CreateBillingPortalSession(ctx context.Context, customerId string) (string, error) {
	if !validBachsId(customerId) {
		return "", errors.New("bachs: invalid customer id")
	}
	var session struct {
		ID  string `json:"id"`
		Url string `json:"url"`
	}
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: bachsPath("customers", customerId, "portal-sessions"), body: map[string]any{}}, &session); err != nil {
		return "", err
	}
	parsed, err := url.Parse(session.Url)
	if err != nil || parsed.Scheme != "https" || !strings.HasSuffix(parsed.Hostname(), ".bachs.io") {
		return "", fmt.Errorf("%w: bachs returned an unexpected portal url", interfaces.ErrProviderUnavailable)
	}
	return session.Url, nil
}
