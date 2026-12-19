package configs

import (
	"regexp"
	"strings"

	platformconfig "nantty/platform/config"
)

var bachsAccountIdPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,120}$`)

type BachsSettings struct {
	Environment         string
	SecretKey           string
	WebhookSecret       string
	SupportedCurrencies []string
	AccountId           string
	MaximumAttempts     int
	BaseUrl             string
}

func ReadBachsSettings(reader *platformconfig.EnvironmentReader) BachsSettings {
	return BachsSettings{
		Environment:         strings.ToLower(reader.ReadStringOrDefault("BACHS_ENVIRONMENT", "sandbox")),
		SecretKey:           reader.ReadStringOrDefault("BACHS_SECRET_KEY", ""),
		WebhookSecret:       reader.ReadStringOrDefault("BACHS_WEBHOOK_SECRET", ""),
		SupportedCurrencies: reader.ReadCommaSeparatedListOrDefault("BACHS_SUPPORTED_CURRENCIES", []string{"NGN", "USD"}),
		AccountId:           reader.ReadStringOrDefault("BACHS_ACCOUNT_ID", ""),
		MaximumAttempts:     reader.ReadIntegerOrDefault("BACHS_MAXIMUM_READ_ATTEMPTS", 3),
		BaseUrl:             reader.ReadStringOrDefault("BACHS_API_BASE_URL", ""),
	}
}

func (settings BachsSettings) Configured() bool {
	return settings.SecretKey != ""
}

func bachsKeyProblems(settings PaymentsSettings) []string {
	bachs, production := settings.Bachs, settings.Money.IsProduction()
	var problems []string
	if !bachs.Configured() {
		if settings.Money.Environment == "development" || settings.Money.Environment == "test" {
			return append(problems, depositFeeProblems(settings)...)
		}
		return append(problems, "BACHS_SECRET_KEY")
	}
	if bachs.Environment != "sandbox" && bachs.Environment != "live" {
		problems = append(problems, "BACHS_ENVIRONMENT_SANDBOX_OR_LIVE")
	}
	live := bachs.Environment == "live" && strings.HasPrefix(bachs.SecretKey, "sk_live_")
	sandbox := bachs.Environment == "sandbox" && strings.HasPrefix(bachs.SecretKey, "sk_sandbox_")
	if (production && !live) || (!production && !sandbox) {
		problems = append(problems, "BACHS_SECRET_KEY_AND_ENVIRONMENT_MUST_MATCH_APP_ENV")
	}
	if len(bachs.WebhookSecret) < 16 {
		problems = append(problems, "BACHS_WEBHOOK_SECRET_AT_LEAST_16_CHARACTERS")
	}
	if production && bachs.BaseUrl != "" && bachs.BaseUrl != "https://api.bachs.io" {
		problems = append(problems, "BACHS_API_BASE_URL_MUST_BE_UNSET_IN_PRODUCTION")
	}
	if bachs.AccountId != "" && !bachsAccountIdPattern.MatchString(bachs.AccountId) {
		problems = append(problems, "BACHS_ACCOUNT_ID")
	}
	return append(problems, depositFeeProblems(settings)...)
}
