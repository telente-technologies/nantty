package integrations

import (
	"context"

	"nantty/modules/payments/src/interfaces"
)

func bachsSavedMoneyLegID(ctx context.Context, observer interfaces.MoneyLegObserver, intent interfaces.ProviderMoneyLeg) (string, error) {
	reader, ok := observer.(interface {
		MoneyLegProviderID(context.Context, interfaces.ProviderMoneyLeg) (string, error)
	})
	if !ok {
		return "", nil
	}
	return reader.MoneyLegProviderID(ctx, intent)
}
