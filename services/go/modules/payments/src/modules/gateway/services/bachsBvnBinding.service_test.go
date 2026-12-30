package services

import (
	"testing"

	"nantty/modules/payments/src/constants"
	"nantty/modules/payments/src/modules/gateway/models"
)

func TestBachsBvnBindingRequiresProviderAttestation(t *testing.T) {
	for _, tc := range []struct {
		provider string
		blocked bool
	}{
		{constants.ProviderBachs, true},
		{"other", false},
		{"", false},
	} {
		if got := bachsBvnBindingUnverifiable(tc.provider); got != tc.blocked {
			t.Errorf("provider %q: blocked = %v, want %v", tc.provider, got, tc.blocked)
		}
	}
}

func TestBachsPayoutRequiresBindingEvenWhenValidationDisabled(t *testing.T) {
	for _, mode := range []string{models.CustomerValidationOff, models.CustomerValidationOptional, models.CustomerValidationRequired} {
		if got := payoutValidationMode(constants.ProviderBachs, mode); got != models.CustomerValidationRequired {
			t.Errorf("Bachs mode %q: got %q", mode, got)
		}
		if got := payoutValidationMode("other", mode); got != mode {
			t.Errorf("other provider mode %q: got %q", mode, got)
		}
		view := models.BuildVerificationLevel(models.VerificationInputs{
			Country: "NG", PayoutAccountReady: true, ValidationMode: payoutValidationMode(constants.ProviderBachs, mode),
		})
		if view.PayoutVerified || view.Unlocks.Withdrawals {
			t.Errorf("unattested BVN unlocked payouts in mode %q", mode)
		}
	}
}
