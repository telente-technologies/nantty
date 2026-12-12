package configs_test

import (
	"slices"
	"testing"

	"nantty/modules/payments/src/configs"
	"nantty/modules/payments/src/container"
	"nantty/platform/config"
)

func readPaymentsSettings(t *testing.T, environment map[string]string) configs.PaymentsSettings {
	t.Helper()
	t.Setenv("APP_ENV", "development")
	for name, value := range environment {
		t.Setenv(name, value)
	}
	return configs.ReadPaymentsSettingsFromEnvironment(config.NewEnvironmentReader())
}

func TestBachsSettingsAreValidatedAgainstTheAppEnvironment(t *testing.T) {
	settings := readPaymentsSettings(t, map[string]string{
		"PAYMENTS_PROVIDER": "bachs", "BACHS_ENVIRONMENT": "sandbox", "BACHS_SECRET_KEY": "sk_sandbox_abc", "BACHS_WEBHOOK_SECRET": "whsec_0123456789abcdef",
	})
	if problems := configs.ProviderKeyEnvironmentMismatches(settings); len(problems) != 0 {
		t.Fatalf("a sandbox bachs setup is valid outside production: %v", problems)
	}
	for name, change := range map[string]func(*configs.PaymentsSettings){
		"BACHS_SECRET_KEY": func(settings *configs.PaymentsSettings) { settings.Bachs.SecretKey = "" },
		"BACHS_SECRET_KEY_AND_ENVIRONMENT_MUST_MATCH_APP_ENV": func(settings *configs.PaymentsSettings) { settings.Bachs.SecretKey = "sk_live_abc" },
		"BACHS_ENVIRONMENT_SANDBOX_OR_LIVE":                   func(settings *configs.PaymentsSettings) { settings.Bachs.Environment = "staging" },
		"BACHS_WEBHOOK_SECRET_AT_LEAST_16_CHARACTERS":         func(settings *configs.PaymentsSettings) { settings.Bachs.WebhookSecret = "short" },
		"BACHS_ACCOUNT_ID":                                    func(settings *configs.PaymentsSettings) { settings.Bachs.AccountId = "acct\r\nX" },
		"PAYMENTS_PROVIDER_FLUTTERWAVE_OR_BACHS":              func(settings *configs.PaymentsSettings) { settings.DefaultProvider = "stripe" },
	} {
		changed := settings
		change(&changed)
		if problems := configs.ProviderKeyEnvironmentMismatches(changed); !slices.Contains(problems, name) {
			t.Fatalf("expected %s, got %v", name, problems)
		}
	}
}

func TestProvidersAreRegisteredFromConfigurationWithoutFailover(t *testing.T) {
	settings := readPaymentsSettings(t, map[string]string{"PAYMENTS_PROVIDER": "bachs"})
	if _, err := container.NewProvidersFromSettings(settings); err == nil {
		t.Fatal("an unconfigured default provider must fail fast")
	}
	settings.Bachs.SecretKey, settings.Bachs.WebhookSecret = "sk_sandbox_abc", "whsec_0123456789abcdef"
	providers, err := container.NewProvidersFromSettings(settings)
	if err != nil {
		t.Fatal(err)
	}
	if _, found := providers["bachs"]; !found {
		t.Fatal("bachs must be registered when configured")
	}
	if _, found := providers["flutterwave"]; found {
		t.Fatal("an unconfigured flutterwave must not be registered when it is not the default")
	}
	settings.Flutterwave.SecretKey = "FLWSECK_TEST-abc"
	if providers, err = container.NewProvidersFromSettings(settings); err != nil || len(providers) != 2 {
		t.Fatalf("both configured providers serve their own records: %v %v", providers, err)
	}
	settings.DefaultProvider = "flutterwave"
	settings.Bachs.SecretKey = ""
	if providers, err = container.NewProvidersFromSettings(settings); err != nil || providers["flutterwave"] == nil || providers["bachs"] != nil {
		t.Fatalf("flutterwave alone: %v %v", providers, err)
	}
}
