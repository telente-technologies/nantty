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
		return nil, fmt.Errorf("PAYMENTS_PROVIDER must be flutterwave or bachs, got %q", settings.DefaultProvider)
	}
	providers := map[string]interfaces.PaymentProvider{}
	if settings.Flutterwave.Configured() || settings.DefaultProvider == constants.ProviderFlutterwave {
		providers[constants.ProviderFlutterwave] = NewFlutterwaveProviderFromSettings(settings)
	}
	if settings.Bachs.Configured() {
		bachs, err := NewBachsProviderFromSettings(settings)
		if err != nil {
			return nil, fmt.Errorf("bachs payment provider: %w", err)
		}
		providers[constants.ProviderBachs] = bachs
	}
	if _, registered := providers[settings.DefaultProvider]; !registered {
		return nil, fmt.Errorf("PAYMENTS_PROVIDER=%s is not configured", settings.DefaultProvider)
	}
	return providers, nil
}

func NewBachsProviderFromSettings(settings configs.PaymentsSettings) (*integrations.BachsProvider, error) {
	bachs := settings.Bachs
	return integrations.NewBachsProvider(integrations.BachsSettings{
		Environment: integrations.BachsEnvironment(bachs.Environment), SecretKey: bachs.SecretKey, WebhookSecret: bachs.WebhookSecret,
		SupportedCurrencies: bachs.SupportedCurrencies, AccountId: bachs.AccountId, MaximumAttempts: bachs.MaximumAttempts,
		RetryBaseDelay: 250 * time.Millisecond,
	})
}

func NewFlutterwaveProviderFromSettings(settings configs.PaymentsSettings) *integrations.FlutterwaveProvider {
	flutterwave := settings.Flutterwave
	return integrations.NewFlutterwaveProvider(integrations.FlutterwaveSettings{
		BaseUrl: flutterwave.BaseUrl, SecretKey: flutterwave.SecretKey, WebhookHash: flutterwave.WebhookHash, MerchantId: flutterwave.MerchantId,
		SupportedCurrencies: flutterwave.SupportedCurrencies, TransferCallbackUrl: flutterwave.TransferCallbackUrl, MaximumAttempts: flutterwave.MaximumAttempts,
		RetryBaseDelay: 250 * time.Millisecond, RenewalRedirectUrl: firstAllowedReturnUrl(settings), CheckoutTitle: "Nantty",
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
	if _, err := container.Wallets(container.Settings.DefaultProvider); err == nil {
		return container.Settings.DefaultProvider
	}
	if _, err := container.Wallets(constants.ProviderFlutterwave); err == nil {
		return constants.ProviderFlutterwave
	}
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
