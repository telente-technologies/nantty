package wallet_test

import (
	services "nantty/modules/wallet/src/modules/coins/services"
	"testing"

	paymentconstants "nantty/modules/payments/src/constants"
	"nantty/modules/wallet/src/generated/ent/coinpackage"
)

func TestStoreCoinPlatformRequiresSingleUnit(t *testing.T) {
	for _, tc := range []struct {
		store    string
		quantity int64
		platform coinpackage.ClientPlatform
		valid    bool
	}{
		{paymentconstants.StoreAppleIap, 1, coinpackage.ClientPlatformIos, true},
		{paymentconstants.StoreGooglePlay, 1, coinpackage.ClientPlatformAndroid, true},
		{paymentconstants.StoreAppleIap, 0, "", false},
		{paymentconstants.StoreGooglePlay, -1, "", false},
		{paymentconstants.StoreGooglePlay, 2, "", false},
		{"unknown", 1, "", false},
	} {
		platform, err := services.StoreCoinPlatform(tc.store, tc.quantity)
		if (err == nil) != tc.valid || platform != tc.platform {
			t.Errorf("store %q quantity %d: got %q, %v", tc.store, tc.quantity, platform, err)
		}
	}
}
