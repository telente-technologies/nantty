package configs

import (
	"strings"
	"time"

	"nantty/modules/ledger/src/loaders"
	platformconfig "nantty/platform/config"
)

type WalletSettings struct {
	AliasEmailDomain             string
	PsaCountries                 []string
	DepositFeeBps                int64
	DepositFeeCaps               map[string]int64
	DepositHold                  time.Duration
	FirstDepositHold             time.Duration
	CardBuyerWalletAtCheckout    bool
	ReconciliationDriftTolerance int64
	MovementStuckAfter           time.Duration
	MovementWorkerInterval       time.Duration
	SettlementPollInterval       time.Duration
}

func ReadWalletSettings(reader *platformconfig.EnvironmentReader) WalletSettings {
	return WalletSettings{
		AliasEmailDomain:             reader.ReadStringOrDefault("WALLET_ALIAS_EMAIL_DOMAIN", "wallets.nantty.com"),
		PsaCountries:                 reader.ReadCommaSeparatedListOrDefault("WALLET_PSA_COUNTRIES", []string{"NG"}),
		DepositFeeBps:                int64(reader.ReadIntegerOrDefault("WALLET_DEPOSIT_FEE_BPS", 50)),
		DepositFeeCaps:               loaders.ParseCurrencyAmountMap(reader.ReadStringOrDefault("WALLET_DEPOSIT_FEE_CAPS", "NGN:100000")),
		DepositHold:                  reader.ReadDurationOrDefault("DEPOSIT_WITHDRAWAL_COOLDOWN", 24*time.Hour),
		FirstDepositHold:             reader.ReadDurationOrDefault("FIRST_DEPOSIT_WITHDRAWAL_COOLDOWN", 72*time.Hour),
		CardBuyerWalletAtCheckout:    reader.ReadStringOrDefault("WALLET_CARD_BUYER_PSA_AT_CHECKOUT", "true") == "true",
		ReconciliationDriftTolerance: int64(reader.ReadIntegerOrDefault("WALLET_RECONCILIATION_DRIFT_TOLERANCE_MINOR", 0)),
		MovementStuckAfter:           reader.ReadDurationOrDefault("WALLET_MOVEMENT_STUCK_AFTER", time.Hour),
		MovementWorkerInterval:       reader.ReadDurationOrDefault("WALLET_MOVEMENT_WORKER_INTERVAL", 30*time.Second),
		SettlementPollInterval:       reader.ReadDurationOrDefault("PAYMENTS_SETTLEMENT_POLL_INTERVAL", time.Hour),
	}
}

func (settings WalletSettings) UsesProviderWallets(country string) bool {
	for _, supported := range settings.PsaCountries {
		if strings.EqualFold(supported, country) {
			return true
		}
	}
	return false
}

func (settings WalletSettings) DepositFee(currency string, grossMinor int64) int64 {
	if settings.DepositFeeBps <= 0 || grossMinor <= 0 {
		return 0
	}
	fee := (grossMinor*settings.DepositFeeBps + 9_999) / 10_000
	if cap, capped := settings.DepositFeeCaps[currency]; capped && fee > cap {
		fee = cap
	}
	return min(fee, grossMinor)
}

func depositFeeProblems(settings PaymentsSettings) []string {
	var problems []string
	if settings.Wallets.DepositFeeBps < 0 || settings.Wallets.DepositFeeBps >= 10_000 {
		problems = append(problems, "WALLET_DEPOSIT_FEE_BPS_BETWEEN_0_AND_9999")
	}
	return problems
}
