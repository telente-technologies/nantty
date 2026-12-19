package interfaces

type WebhookKind string

const (
	WebhookKindCharge         WebhookKind = "charge"
	WebhookKindChargeRejected WebhookKind = "chargeRejected"
	WebhookKindRefund         WebhookKind = "refund"
	WebhookKindTransfer       WebhookKind = "transfer"
	WebhookKindDispute        WebhookKind = "dispute"
	WebhookKindSubscription   WebhookKind = "subscription"
	WebhookKindInvoice        WebhookKind = "invoice"
	WebhookKindWalletFunding  WebhookKind = "walletFunding"
	WebhookKindAccount        WebhookKind = "account"
	WebhookKindOther          WebhookKind = "other"
)

type WebhookNotification struct {
	EventKey           string
	EventType          string
	Kind               WebhookKind
	Reference          string
	ProviderObjectId   string
	ProviderChargeId   string
	ProviderCustomerId string
	Status             string
	AmountMinor        int64
	Currency           string
	FailureReason      string
	AccountNumber      string
	Dispute            *ProviderDispute
	Subscription       *ProviderSubscriptionUpdate
}
