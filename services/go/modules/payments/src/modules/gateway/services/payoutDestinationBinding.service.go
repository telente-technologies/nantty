package services

import (
	"context"
	"crypto/hmac"
	"strconv"
	"strings"

	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/providerpayoutdestination"
	"nantty/modules/payments/src/integrations"
)

func (gateway *PaymentGateway) payoutDestinationFingerprint(providerAccount, destinationID string, profile profileCountry) string {
	binding := strings.Join([]string{providerAccount, destinationID, profile.ProfileID, strconv.FormatInt(profile.Revision, 10), profile.Country}, "\x00")
	return gateway.settlementAccountFingerprint("bachs-payout-destination:v2", binding)
}

func (gateway *PaymentGateway) requireCurrentDirectPayoutDestination(ctx context.Context, transfer *ent.PayoutTransfer) error {
	if transfer.Provider != integrations.BachsProviderName || transfer.ConnectedAccountID == "" || !strings.EqualFold(transfer.Currency, "USD") {
		return nil
	}
	destination, account, err := gateway.findSavedPayoutDestination(ctx, gateway.Container.Resources.Database, transfer.BeneficiaryUserID, transfer.Currency)
	if err != nil {
		return err
	}
	if account.ProviderAccountID != transfer.ConnectedAccountID || destination.ProviderDestinationID != transfer.ProviderDestinationID {
		return ErrPayoutDestinationRequired
	}
	return nil
}

func (gateway *PaymentGateway) requireCurrentPayoutDestinationBinding(ctx context.Context, executor verificationLevelExecutor, account *ent.ConnectedAccount, profile profileCountry) error {
	destination, err := gateway.Container.Client(executor).ProviderPayoutDestination.Query().Where(
		providerpayoutdestination.ConnectedAccountID(account.ID), providerpayoutdestination.Currency("USD"),
	).Order(ent.Desc(providerpayoutdestination.FieldCreatedAt)).First(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	expected := gateway.payoutDestinationFingerprint(account.ProviderAccountID, destination.ProviderDestinationID, profile)
	if !hmac.Equal([]byte(destination.AccountFingerprint), []byte(expected)) {
		return ErrVerificationRequired
	}
	return nil
}
