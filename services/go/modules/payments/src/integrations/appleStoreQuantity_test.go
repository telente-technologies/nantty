package integrations

import "testing"

func TestAppleTransactionPreservesSignedQuantity(t *testing.T) {
	for _, quantity := range []int64{0, 1, 2, -1} {
		verified := convertAppleTransaction(appleTransactionPayload{Quantity: quantity})
		if verified.Quantity != quantity {
			t.Errorf("quantity %d became %d", quantity, verified.Quantity)
		}
	}
}
