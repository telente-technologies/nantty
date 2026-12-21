package services

import (
	"context"
	"database/sql"
	"errors"
	"nantty/modules/payments/src/generated/ent/providerpayoutdestination"
	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/interfaces"
)

func (gateway *PaymentGateway) invalidatePayoutDestinationBinding(ctx context.Context, transaction *sql.Tx, userID string) error {
	account, err := gateway.FindConnectedAccountRowForUser(ctx, transaction, userID)
	if errors.Is(err, ErrConnectedAccountMissing) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := gateway.Container.Client(transaction).ProviderPayoutDestination.Delete().Where(
		providerpayoutdestination.ConnectedAccountID(account.ID), providerpayoutdestination.Currency("USD"),
	).Exec(ctx); err != nil {
		return err
	}
	return account.Update().SetProviderAccountID("").AddVersion(1).Exec(ctx)
}

func (gateway *PaymentGateway) invalidateIdentityBindings(ctx context.Context, transaction *sql.Tx, userID string) error {
	if err := gateway.invalidatePayoutDestinationBinding(ctx, transaction, userID); err != nil {
		return err
	}
	return gateway.invalidateChangedValidation(ctx, transaction, userID)
}

func (gateway *PaymentGateway) bachsPayoutDestinationProvider() (*integrations.BachsProvider, error) {
	provider, err := gateway.Container.Payouts(gateway.Container.Settings.DefaultProvider)
	if err != nil {
		return nil, err
	}
	bachs, ok := provider.(*integrations.BachsProvider)
	if !ok {
		return nil, interfaces.ErrCapabilityNotSupported
	}
	return bachs, nil
}
