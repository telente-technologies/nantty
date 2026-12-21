package services

import (
	"testing"

	"nantty/modules/payments/src/constants"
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
