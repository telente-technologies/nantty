package wallet_test

import (
	"testing"

	services "nantty/modules/wallet/src/modules/coins/services"

	"nantty/modules/payments/src/constants"
	paymentmodels "nantty/modules/payments/src/modules/gateway/models"
	"nantty/modules/wallet/src/generated/ent"
)

func TestMatchesStoreRefundPurchase(t *testing.T) {
	purchase := &ent.CoinPurchase{UserID: "user", Provider: "apple_iap", Reference: "apple_iap:tx", AmountMinor: 999, Currency: "USD"}
	valid := paymentmodels.RefundedStorePurchase{Purpose: constants.PurposeCoinPurchase, UserId: "user", Store: "apple_iap", StoreTransactionId: "tx", PriceMinor: 999, Currency: "USD"}
	if !services.MatchesStoreRefundPurchase(purchase, valid) {
		t.Fatal("matching refund rejected")
	}
	cases := []struct {
		name   string
		change func(*paymentmodels.RefundedStorePurchase)
	}{
		{"owner", func(r *paymentmodels.RefundedStorePurchase) { r.UserId = "other" }},
		{"transaction", func(r *paymentmodels.RefundedStorePurchase) { r.StoreTransactionId = "other" }},
		{"store", func(r *paymentmodels.RefundedStorePurchase) { r.Store = "google_play" }},
		{"purpose", func(r *paymentmodels.RefundedStorePurchase) { r.Purpose = "other" }},
		{"amount", func(r *paymentmodels.RefundedStorePurchase) { r.PriceMinor++ }},
		{"currency", func(r *paymentmodels.RefundedStorePurchase) { r.Currency = "EUR" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			notice := valid
			tc.change(&notice)
			if services.MatchesStoreRefundPurchase(purchase, notice) {
				t.Fatal("mismatched refund accepted")
			}
		})
	}
}
