package wallet_test

import (
	coinmodels "nantty/modules/wallet/src/modules/coins/models"
	"testing"
)

func TestStoreRefundFeeUsesRoundedRefundAmount(t *testing.T) {
	var previousAmount, previousFee int64
	for quantity := int64(1); quantity <= 10; quantity++ {
		amount, err := coinmodels.ProportionalCoinChargeback(quantity, 3, 10)
		if err != nil {
			t.Fatal(err)
		}
		fee, err := coinmodels.ProportionalStoreRefundFee(amount, 2, 3)
		if err != nil {
			t.Fatal(err)
		}
		if fee < previousFee || fee-previousFee > amount-previousAmount {
			t.Fatalf("quantity %d: amount %d fee %d, previous %d/%d", quantity, amount, fee, previousAmount, previousFee)
		}
		previousAmount, previousFee = amount, fee
	}
	if previousAmount != 3 || previousFee != 2 {
		t.Fatal("full refund did not reconcile")
	}
	if fee, err := coinmodels.ProportionalStoreRefundFee(2, 0, 3); err != nil || fee != 0 {
		t.Fatalf("zero fee: %d, %v", fee, err)
	}
	for _, tc := range [][3]int64{{1, -1, 3}, {1, 4, 3}, {4, 1, 3}, {0, 0, 0}} {
		if _, err := coinmodels.ProportionalStoreRefundFee(tc[0], tc[1], tc[2]); err == nil {
			t.Fatalf("accepted %v", tc)
		}
	}
}
