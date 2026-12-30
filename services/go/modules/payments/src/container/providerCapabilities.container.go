package container

import (
	"fmt"
	"net/http"
	"sort"
	"time"

	"nantty/modules/payments/src/configs"
	"nantty/modules/payments/src/constants"
	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/interfaces"
	"nantty/platform/httpserver"
)

var ErrProviderCapabilityMissing = httpserver.NewApiError(http.StatusUnprocessableEntity, "PAYMENT_PROVIDER_CAPABILITY_MISSING", "This payment provider does not support this operation.")

func NewProvidersFromSettings(settings configs.PaymentsSettings) (map[string]interfaces.PaymentProvider, error) {
	if !constants.IsKnownProvider(settings.DefaultProvider) {
		return nil, fmt.Errorf("PAYMENTS_PROVIDER must be bachs, got %q", settings.DefaultProvider)
	}
	bachs, err := NewBachsProviderFromSettings(settings)
	if err != nil {
		return nil, fmt.Errorf("bachs payment provider: %w", err)
	}
	return map[string]interfaces.PaymentProvider{constants.ProviderBachs: bachs}, nil
}

func NewBachsProviderFromSettings(settings configs.PaymentsSettings) (*integrations.BachsProvider, error) {
	bachs := settings.Bachs
	return integrations.NewBachsProvider(integrations.BachsSettings{
		Environment: integrations.BachsEnvironment(bachs.Environment), SecretKey: bachs.SecretKey, WebhookSecret: bachs.WebhookSecret,
		SupportedCurrencies: bachs.SupportedCurrencies, AccountId: bachs.AccountId, MaximumAttempts: bachs.MaximumAttempts,
		BaseUrl: bachs.BaseUrl, RetryBaseDelay: 250 * time.Millisecond,
	})
}

func firstAllowedReturnUrl(settings configs.PaymentsSettings) string {
	if len(settings.AllowedReturnUrls) > 0 {
		return settings.AllowedReturnUrls[0]
	}
	return constants.AppPaymentReturnUrl
}

func (container *Container) DefaultWallets() (interfaces.WalletProvider, error) {
	return container.Wallets(container.WalletProviderName())
}

func (container *Container) WalletProviderName() string {
	return container.Settings.DefaultProvider
}

func (container *Container) ProviderNames() []string {
	names := make([]string, 0, len(container.Providers))
	for name := range container.Providers {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func capabilityOf[Capability any](container *Container, name string) (Capability, error) {
	var missing Capability
	provider, err := container.Provider(name)
	if err != nil {
		return missing, err
	}
	capable, supported := provider.(Capability)
	if !supported {
		return missing, ErrProviderCapabilityMissing
	}
	return capable, nil
}

func (container *Container) Payouts(name string) (interfaces.PayoutProvider, error) {
	return capabilityOf[interfaces.PayoutProvider](container, name)
}

func (container *Container) Identity(name string) (interfaces.IdentityVerifier, error) {
	return capabilityOf[interfaces.IdentityVerifier](container, name)
}

func (container *Container) Wallets(name string) (interfaces.WalletProvider, error) {
	return capabilityOf[interfaces.WalletProvider](container, name)
}

func (container *Container) Payees(name string) (interfaces.PayeeProvider, error) {
	return capabilityOf[interfaces.PayeeProvider](container, name)
}

func (container *Container) Disputes(name string) (interfaces.DisputeProvider, error) {
	return capabilityOf[interfaces.DisputeProvider](container, name)
}

func (container *Container) Subscriptions(name string) (interfaces.SubscriptionProvider, error) {
	return capabilityOf[interfaces.SubscriptionProvider](container, name)
}

func (container *Container) SavedCards(name string) (interfaces.SavedCardProvider, error) {
	return capabilityOf[interfaces.SavedCardProvider](container, name)
}

func (container *Container) RefundBankDetails(name string) (interfaces.RefundBankDetailsProvider, error) {
	return capabilityOf[interfaces.RefundBankDetailsProvider](container, name)
}

func (container *Container) DefaultPayouts() (interfaces.PayoutProvider, error) {
	return container.Payouts(container.Settings.DefaultProvider)
}

func (container *Container) DefaultIdentity() (interfaces.IdentityVerifier, error) {
	return container.Identity(container.Settings.DefaultProvider)
}

func (container *Container) DefaultPayees() (interfaces.PayeeProvider, error) {
	return container.Payees(container.Settings.DefaultProvider)
}

func (container *Container) DefaultDisputes() (interfaces.DisputeProvider, error) {
	return container.Disputes(container.Settings.DefaultProvider)
}

func (container *Container) DefaultSubscriptions() (interfaces.SubscriptionProvider, error) {
	return container.Subscriptions(container.Settings.DefaultProvider)
}
