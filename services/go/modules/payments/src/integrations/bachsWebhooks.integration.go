package integrations

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"

	"nantty/modules/payments/src/interfaces"
)

type bachsEventEnvelope struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Account string          `json:"account"`
	Data    json.RawMessage `json:"data"`
}

type bachsEventCustomer struct {
	ID         string `json:"id"`
	CustomerID string `json:"customer_id"`
	Email      string `json:"email"`
}

type bachsEventData struct {
	ChargeID       string              `json:"charge_id"`
	CheckoutID     string              `json:"checkout_id"`
	Reference      string              `json:"reference"`
	Status         string              `json:"status"`
	Amount         string              `json:"amount"`
	Currency       string              `json:"currency"`
	Reason         string              `json:"reason"`
	RefundID       string              `json:"refund_id"`
	WithdrawalID   string              `json:"withdrawal_id"`
	DisputeID      string              `json:"dispute_id"`
	ResponseDue    *string             `json:"response_deadline_at"`
	SubscriptionID string              `json:"subscription_id"`
	ProductID      string              `json:"product_id"`
	PeriodEnd      *string             `json:"current_period_end"`
	InvoicePeriod  *string             `json:"period_end"`
	TrialEnd       *string             `json:"trial_end"`
	InvoiceID      string              `json:"invoice_id"`
	Account        string              `json:"account"`
	TransferID     string              `json:"transfer_id"`
	TransferGroup  string              `json:"transfer_group"`
	Customer       *bachsEventCustomer `json:"customer"`
	Subscription   *struct {
		SubscriptionID string `json:"subscription_id"`
	} `json:"subscription"`
	Charge *struct {
		ID string `json:"id"`
	} `json:"charge"`
	Metadata       map[string]any `json:"metadata"`
	PaymentDetails *struct {
		BankTransfer *struct {
			VirtualAccount *struct {
				AccountNumber string `json:"account_number"`
				Type          string `json:"type"`
			} `json:"virtual_account"`
		} `json:"bank_transfer"`
	} `json:"payment_method_details"`
}

func (provider *BachsProvider) VerifyWebhookSignatureAndParse(rawBody []byte, headers http.Header) (interfaces.WebhookNotification, error) {
	if err := VerifyBachsWebhookSignature(rawBody, headers, provider.settings.WebhookSecret, provider.clock()); err != nil {
		return interfaces.WebhookNotification{}, err
	}
	return ParseBachsWebhook(rawBody)
}

func (provider *BachsProvider) ParseVerifiedWebhookPayload(rawBody []byte) (interfaces.WebhookNotification, error) {
	return ParseBachsWebhook(rawBody)
}

func BachsDisputeStatus(status string) string {
	switch strings.ToLower(status) {
	case "won":
		return "won"
	case "lost", "prevented":
		return "lost"
	case "closed":
		return "closed"
	}
	return "open"
}

func ParseBachsWebhook(rawBody []byte) (interfaces.WebhookNotification, error) {
	var envelope bachsEventEnvelope
	if err := json.Unmarshal(rawBody, &envelope); err != nil || envelope.Type == "" || !validBachsId(envelope.ID) || len(envelope.Data) == 0 {
		return interfaces.WebhookNotification{}, interfaces.ErrMalformedWebhookPayload
	}
	var data bachsEventData
	decoder := json.NewDecoder(bytes.NewReader(envelope.Data))
	if err := decoder.Decode(&data); err != nil {
		return interfaces.WebhookNotification{}, interfaces.ErrMalformedWebhookPayload
	}
	currency := strings.ToUpper(data.Currency)
	notification := interfaces.WebhookNotification{
		EventType: envelope.Type, Kind: interfaces.WebhookKindOther, Status: strings.ToLower(data.Status), Currency: currency,
	}
	if amount, err := bachsAmount(data.Amount, currency); err == nil {
		notification.AmountMinor = amount
	}
	switch {
	case strings.HasPrefix(envelope.Type, "collection."):
		notification.Kind, notification.Reference, notification.ProviderChargeId = interfaces.WebhookKindCharge, data.Reference, data.ChargeID
		if envelope.Type == "collection.failed" {
			notification.FailureReason = truncate(data.Reason, 200)
		}
		if account := bachsPermanentVirtualAccount(data); account != "" && data.CheckoutID == "" && data.Reference == "" {
			notification.Kind, notification.Reference, notification.AccountNumber = interfaces.WebhookKindWalletFunding, data.ChargeID, account
		}
		if !validBachsId(data.ChargeID) {
			return interfaces.WebhookNotification{}, interfaces.ErrMalformedWebhookPayload
		}
	case envelope.Type == "checkout.completed" || envelope.Type == "checkout.expired":
		notification.Kind, notification.Reference = interfaces.WebhookKindCharge, data.Reference
		if data.Charge != nil && validBachsId(data.Charge.ID) {
			notification.ProviderChargeId = data.Charge.ID
		}
	case strings.HasPrefix(envelope.Type, "refund."):
		if !validBachsId(data.RefundID) {
			return interfaces.WebhookNotification{}, interfaces.ErrMalformedWebhookPayload
		}
		status := map[interfaces.ProviderOutcome]string{interfaces.OutcomeSucceeded: "processed", interfaces.OutcomeFailed: "failed"}[BachsRefundOutcome(data.Status)]
		if status == "" {
			status = "pending"
		}
		notification.Kind, notification.ProviderObjectId, notification.ProviderChargeId = interfaces.WebhookKindRefund, data.RefundID, data.ChargeID
		notification.EventType, notification.Status = "refund."+status, status
	case strings.HasPrefix(envelope.Type, "payout."):
		if data.Reference == "" {
			return interfaces.WebhookNotification{}, interfaces.ErrMalformedWebhookPayload
		}
		notification.Kind, notification.Reference, notification.ProviderObjectId = interfaces.WebhookKindTransfer, data.Reference, data.WithdrawalID
		notification.FailureReason = truncate(data.Reason, 200)
	case envelope.Type == "transfer.created":
		reference := firstNonEmptyString(data.TransferGroup, bachsMetadataText(data.Metadata, "reference"))
		if reference == "" || !validBachsId(data.TransferID) {
			notification.Kind = interfaces.WebhookKindOther
			break
		}
		notification.Kind, notification.Reference, notification.ProviderObjectId = interfaces.WebhookKindTransfer, reference, data.TransferID
	case envelope.Type == "account.updated" || envelope.Type == "capability.updated" || envelope.Type == "account.tasks_requested":
		account := firstNonEmptyString(data.Account, envelope.Account)
		if !validBachsId(account) {
			return interfaces.WebhookNotification{}, interfaces.ErrMalformedWebhookPayload
		}
		notification.Kind, notification.ProviderObjectId, notification.ProviderCustomerId = interfaces.WebhookKindAccount, account, account
	case strings.HasPrefix(envelope.Type, "dispute."):
		if !validBachsId(data.DisputeID) {
			return interfaces.WebhookNotification{}, interfaces.ErrMalformedWebhookPayload
		}
		dispute := interfaces.ProviderDispute{
			ProviderDisputeId: data.DisputeID, ProviderChargeId: data.ChargeID, AmountMinor: notification.AmountMinor, Currency: currency,
			Status: BachsDisputeStatus(data.Status), Reason: truncate(data.Reason, 200), ResponseDeadlineAt: bachsTime(data.ResponseDue),
		}
		notification.Kind, notification.Dispute, notification.ProviderObjectId, notification.ProviderChargeId = interfaces.WebhookKindDispute, &dispute, data.DisputeID, data.ChargeID
		notification.Status = dispute.Status
	case strings.HasPrefix(envelope.Type, "customer.subscription."):
		update := bachsSubscriptionUpdate(data, data.SubscriptionID)
		update.CurrentPeriodEndsAt, update.TrialEndsAt = bachsTime(data.PeriodEnd), bachsTime(data.TrialEnd)
		notification.Kind, notification.Subscription, notification.ProviderObjectId = interfaces.WebhookKindSubscription, &update, data.SubscriptionID
		notification.EventType = map[string]string{
			"customer.subscription.created": "subscription.create", "customer.subscription.updated": "subscription.update", "customer.subscription.deleted": "subscription.disable",
		}[envelope.Type]
		if notification.EventType == "" {
			notification.Kind, notification.Subscription, notification.EventType = interfaces.WebhookKindOther, nil, envelope.Type
		}
	case envelope.Type == "invoice.paid" || envelope.Type == "invoice.payment_failed":
		subscriptionId := ""
		if data.Subscription != nil {
			subscriptionId = data.Subscription.SubscriptionID
		}
		update := bachsSubscriptionUpdate(data, subscriptionId)
		notification.Kind, notification.Subscription, notification.ProviderObjectId = interfaces.WebhookKindInvoice, &update, data.InvoiceID
		if envelope.Type == "invoice.paid" {
			notification.EventType, update.Status, update.CurrentPeriodEndsAt = "invoice.update", "active", bachsTime(data.InvoicePeriod)
		}
	}
	notification.EventKey = truncate(envelope.Type+":"+envelope.ID, 255)
	if notification.Kind == interfaces.WebhookKindOther {
		digest := sha256.Sum256(rawBody)
		notification.EventKey = truncate(envelope.Type+":"+envelope.ID+":"+hex.EncodeToString(digest[:6]), 255)
	}
	return notification, nil
}

func bachsSubscriptionUpdate(data bachsEventData, subscriptionId string) interfaces.ProviderSubscriptionUpdate {
	update := interfaces.ProviderSubscriptionUpdate{ProviderSubscriptionId: subscriptionId, PlanCode: data.ProductID, Status: strings.ToLower(data.Status)}
	if data.Customer != nil {
		update.ProviderCustomerId = firstNonEmptyString(data.Customer.CustomerID, data.Customer.ID)
	}
	if len(data.Metadata) > 0 {
		update.Metadata = map[string]string{}
		for key, value := range data.Metadata {
			if text, isText := value.(string); isText {
				update.Metadata[key] = text
			}
		}
	}
	return update
}

func bachsPermanentVirtualAccount(data bachsEventData) string {
	if data.PaymentDetails == nil || data.PaymentDetails.BankTransfer == nil || data.PaymentDetails.BankTransfer.VirtualAccount == nil {
		return ""
	}
	account := data.PaymentDetails.BankTransfer.VirtualAccount
	if !strings.EqualFold(account.Type, "permanent") {
		return ""
	}
	return account.AccountNumber
}

func bachsMetadataText(metadata map[string]any, key string) string {
	text, _ := metadata[key].(string)
	return text
}
