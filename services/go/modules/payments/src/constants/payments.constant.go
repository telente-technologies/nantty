package constants

const (
	PurposeOrderCheckout       = "order_checkout"
	PurposeCoinPurchase        = "coin_purchase"
	PurposeWalletTopUp         = "wallet_top_up"
	PurposeCreatorSubscription = "creator_subscription"
	PurposeWithdrawal          = "withdrawal"
	PurposeCreatorEarnings     = "creator_earnings"
	PurposeAdBalanceTopUp      = "ad_balance_top_up"
	PurposeRefundBankPayout    = "refund_bank_payout"
	PurposeSubscription        = "subscription"
	PurposeCardVerification    = "card_verification"
	PurposeSubscriptionRenewal = "subscription_renewal"

	ProviderFlutterwave = "flutterwave"
	ProviderBachs       = "bachs"
	StoreAppleIap       = "apple_iap"
	StoreGooglePlay     = "google_play"

	ConnectedAccountRoleSeller  = "seller"
	ConnectedAccountRoleCreator = "creator"

	AppPaymentReturnUrl = "nantty://payments/return"
)

var ReferencePrefixByPurpose = map[string]string{
	PurposeOrderCheckout:       "chk-",
	PurposeCoinPurchase:        "coin-",
	PurposeWalletTopUp:         "top-",
	PurposeCreatorSubscription: "csub-",
	PurposeAdBalanceTopUp:      "ads-",
	PurposeCardVerification:    "card-",
	PurposeSubscriptionRenewal: "ren-",
}

var providerTraits = map[string]struct {
	collectsIntoPendingBalance bool
	withholdsDisputedFunds     bool
	holdsEscrowInBuyerWallets  bool
}{
	ProviderFlutterwave: {collectsIntoPendingBalance: true, withholdsDisputedFunds: true, holdsEscrowInBuyerWallets: true},
	ProviderBachs:       {withholdsDisputedFunds: true},
}

func IsKnownProvider(provider string) bool {
	_, known := providerTraits[provider]
	return known
}

func ProviderCollectsIntoPendingBalance(provider string) bool {
	return providerTraits[provider].collectsIntoPendingBalance
}

func ProviderWithholdsDisputedFunds(provider string) bool {
	return providerTraits[provider].withholdsDisputedFunds
}

func ProviderHoldsEscrowInBuyerWallets(provider string) bool {
	return providerTraits[provider].holdsEscrowInBuyerWallets
}

func ProviderCollectsDirectSharesOnPlatform(provider string) bool {
	return IsKnownProvider(provider)
}

func ProvidersHoldingEscrowInBuyerWallets() []string {
	var providers []string
	for _, provider := range []string{ProviderFlutterwave, ProviderBachs} {
		if ProviderHoldsEscrowInBuyerWallets(provider) {
			providers = append(providers, provider)
		}
	}
	return providers
}
