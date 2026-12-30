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

func bachsMoneyLegWasSubmitted(ctx context.Context, observer interfaces.MoneyLegObserver, intent interfaces.ProviderMoneyLeg) (bool, error) {
	reader, ok := observer.(interface {
		MoneyLegSubmitted(context.Context, interfaces.ProviderMoneyLeg) (bool, error)
	})
	if !ok {
		return false, nil
	}
	return reader.MoneyLegSubmitted(ctx, intent)
}
