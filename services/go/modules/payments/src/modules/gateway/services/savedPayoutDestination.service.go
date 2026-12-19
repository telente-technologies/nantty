package services

import (
	"context"
	"crypto/hmac"
	"database/sql"
	"errors"
	"strings"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/providerpayoutdestination"
)

func (gateway *PaymentGateway) SavedPayoutDestination(ctx context.Context, executor databases.ExecutorQuerier, userID, currency string) (*ent.ProviderPayoutDestination, *ent.ConnectedAccount, error) {
	return gateway.findSavedPayoutDestination(ctx, executor, userID, currency)
}

func (gateway *PaymentGateway) findSavedPayoutDestination(ctx context.Context, executor databases.ExecutorQuerier, userID, currency string) (*ent.ProviderPayoutDestination, *ent.ConnectedAccount, error) {
	account, err := gateway.FindConnectedAccountRowForUser(ctx, executor, userID)
	if errors.Is(err, ErrConnectedAccountMissing) {
		return nil, nil, ErrPayoutDestinationRequired
	}
	if err != nil {
		return nil, nil, err
	}
	if !ConnectedAccountReadyForPayouts(account) || account.ProviderAccountID == "" || account.ProviderAccountID == account.RecipientCode {
		return nil, nil, ErrPayoutDestinationRequired
	}
	destination, err := gateway.Container.Client(executor).ProviderPayoutDestination.Query().Where(
		providerpayoutdestination.ConnectedAccountID(account.ID), providerpayoutdestination.Currency(strings.ToUpper(currency)),
	).Order(ent.Desc(providerpayoutdestination.FieldCreatedAt)).First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil, ErrPayoutDestinationRequired
	}
	if err != nil {
		return nil, nil, err
	}
	profileExecutor, ok := executor.(verificationLevelExecutor)
	if !ok {
		return nil, nil, ErrPayoutDestinationUnavailable
	}
	_, transactional := executor.(*sql.Tx)
	profile, err := gateway.readProfileCountry(ctx, profileExecutor, userID, transactional)
	if err != nil {
		return nil, nil, err
	}
	expected := gateway.payoutDestinationFingerprint(account.ProviderAccountID, destination.ProviderDestinationID, profile)
	if !hmac.Equal([]byte(destination.AccountFingerprint), []byte(expected)) {
		return nil, nil, ErrVerificationRequired
	}
	return destination, account, nil
}
