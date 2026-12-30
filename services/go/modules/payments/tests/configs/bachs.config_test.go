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
		"BACHS_SECRET_KEY": func(settings *configs.PaymentsSettings) {
			settings.Bachs.SecretKey, settings.Money.Environment = "", "staging"
		},
		"BACHS_SECRET_KEY_AND_ENVIRONMENT_MUST_MATCH_APP_ENV": func(settings *configs.PaymentsSettings) { settings.Bachs.SecretKey = "sk_live_abc" },
		"BACHS_ENVIRONMENT_SANDBOX_OR_LIVE":                   func(settings *configs.PaymentsSettings) { settings.Bachs.Environment = "staging" },
		"BACHS_WEBHOOK_SECRET_AT_LEAST_16_CHARACTERS":         func(settings *configs.PaymentsSettings) { settings.Bachs.WebhookSecret = "short" },
		"BACHS_ACCOUNT_ID":                                    func(settings *configs.PaymentsSettings) { settings.Bachs.AccountId = "acct\r\nX" },
		"PAYMENTS_PROVIDER_MUST_BE_BACHS":                     func(settings *configs.PaymentsSettings) { settings.DefaultProvider = "stripe" },
	} {
		changed := settings
		change(&changed)
		if problems := configs.ProviderKeyEnvironmentMismatches(changed); !slices.Contains(problems, name) {
			t.Fatalf("expected %s, got %v", name, problems)
		}
	}
}

func TestBachsIsTheOnlyRegisteredProvider(t *testing.T) {
	settings := readPaymentsSettings(t, map[string]string{"BACHS_SECRET_KEY": "sk_sandbox_abc", "BACHS_WEBHOOK_SECRET": "whsec_0123456789abcdef"})
	if settings.DefaultProvider != "bachs" {
		t.Fatalf("bachs is the default provider, got %q", settings.DefaultProvider)
	}
	providers, err := container.NewProvidersFromSettings(settings)
	if err != nil || len(providers) != 1 || providers["bachs"] == nil {
		t.Fatalf("only bachs is registered: %v %v", providers, err)
	}
	settings.DefaultProvider = "stripe"
	if _, err := container.NewProvidersFromSettings(settings); err == nil {
		t.Fatal("an unknown provider must fail fast")
	}
}

func TestBachsCredentialsAreRequiredOutsideLocalEnvironments(t *testing.T) {
	settings := readPaymentsSettings(t, map[string]string{})
	settings.Money.Environment = "staging"
	if problems := configs.ProviderKeyEnvironmentMismatches(settings); !slices.Contains(problems, "BACHS_SECRET_KEY") {
		t.Fatalf("staging without bachs credentials must fail fast: %v", problems)
	}
	settings.Money.Environment = "development"
	if problems := configs.ProviderKeyEnvironmentMismatches(settings); slices.Contains(problems, "BACHS_SECRET_KEY") {
		t.Fatalf("local development may run without credentials: %v", problems)
	}
}
