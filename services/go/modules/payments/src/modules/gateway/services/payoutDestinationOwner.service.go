package services

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"strings"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/payoutonboarding"
	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/modules/gateway/models"
)

func (gateway *PaymentGateway) ensurePayoutDestinationOwner(ctx context.Context, userID string) (payoutDestinationOwner, error) {
	if err := gateway.RequireVerificationLevel(ctx, userID, models.VerificationLevelPayout); err != nil {
		return payoutDestinationOwner{}, err
	}
	account, err := gateway.FindConnectedAccountForUser(ctx, gateway.Container.Resources.Database, userID)
	if errors.Is(err, ErrConnectedAccountMissing) {
		return payoutDestinationOwner{}, ErrPayoutAccountNotVerified
	}
	if err != nil {
		return payoutDestinationOwner{}, err
	}
	if !ConnectedAccountReadyForPayouts(account) {
		return payoutDestinationOwner{}, ErrPayoutAccountNotVerified
	}
	if !slices.Contains(account.Roles, "seller") {
		return payoutDestinationOwner{}, ErrPayoutAccountNotVerified
	}
	contact, err := gateway.requireVerifiedContact(ctx, userID)
	if err != nil {
		return payoutDestinationOwner{}, err
	}
	onboarding, err := gateway.Container.Client(gateway.Container.Resources.Database).PayoutOnboarding.Query().
		Where(payoutonboarding.UserID(userID)).Only(ctx)
	if ent.IsNotFound(err) || (err == nil && (onboarding.LegalName == "" || onboarding.SealedIdentity == nil)) {
		return payoutDestinationOwner{}, ErrOnboardingStepOrder
	}
	if err != nil {
		return payoutDestinationOwner{}, err
	}
	var identity sealedOnboardingIdentity
	if err := gateway.openSensitivePayload(*onboarding.SealedIdentity, &identity); err != nil {
		return payoutDestinationOwner{}, err
	}
	var country profileCountry
	err = databases.RunInMoneyTransaction(ctx, gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		if _, err := gateway.Container.Client(transaction).PayoutOnboarding.Query().Where(payoutonboarding.UserID(userID)).ForUpdate().Only(ctx); err != nil {
			return err
		}
		var err error
		country, err = gateway.readProfileCountry(ctx, transaction, userID, true)
		if err != nil {
			return err
		}
		if err := gateway.requireCurrentPayoutDestinationBinding(ctx, transaction, account, country); err != nil {
			return err
		}
		view, err := gateway.ReadVerificationLevelInTransaction(ctx, transaction, userID)
		if err != nil {
			return err
		}
		if view.Level < models.VerificationLevelPayout || !view.IdentityVerified || country.Country == "" || country.Country != view.Country {
			return ErrVerificationRequired
		}
		return nil
	})
	if err != nil {
		return payoutDestinationOwner{}, err
	}
	firstName, lastName := splitLegalName(onboarding.LegalName)
	if firstName == "" || identity.AddressLine1 == "" || identity.City == "" || identity.State == "" {
		return payoutDestinationOwner{}, ErrOnboardingStepOrder
	}
	binding := strings.Join([]string{
		country.ProfileID, strconv.FormatInt(country.Revision, 10), country.Country, onboarding.LegalName, identity.DateOfBirth, identity.IdType, identity.IdNumber,
		identity.AddressLine1, identity.City, identity.State,
	}, "\x00")
	fingerprint := gateway.settlementAccountFingerprint("bachs-payout-owner", binding)
	idempotencyKey := "payout-destination-account:" + userID + ":" + fingerprint[:24]
	providerAccount := account.ProviderAccountID
	if providerAccount == account.RecipientCode {
		providerAccount = ""
	}
	provider, err := gateway.bachsPayoutDestinationProvider()
	if err != nil {
		return payoutDestinationOwner{}, err
	}
	providerAccount, err = provider.EnsurePayoutDestinationAccount(ctx, integrations.BachsPayoutAccountOwner{
		UserID: userID, AccountID: providerAccount, IdempotencyKey: idempotencyKey, Email: contact.Email,
		FirstName: firstName, LastName: lastName, DateOfBirth: identity.DateOfBirth, Country: country.Country,
		AddressLine1: identity.AddressLine1, City: identity.City, State: identity.State,
	})
	if err != nil {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs connected payout account could not be prepared", "userId", userID, "error", err)
		return payoutDestinationOwner{}, convertProviderError(err)
	}
	owner := payoutDestinationOwner{
		Account: account, ProviderAccount: providerAccount, Country: country.Country, LegalName: onboarding.LegalName,
		AddressLine1: identity.AddressLine1, City: identity.City, State: identity.State, Email: contact.Email,
		FirstName: firstName, LastName: lastName, IdempotencyKey: idempotencyKey, IdentityBinding: binding, ProfileCountry: country,
	}
	if err := gateway.bindPayoutDestinationAccount(ctx, owner, userID, providerAccount); err != nil {
		return payoutDestinationOwner{}, err
	}
	return owner, nil
}

func (gateway *PaymentGateway) bindPayoutDestinationAccount(ctx context.Context, owner payoutDestinationOwner, userID, providerAccount string) error {
	return databases.RunInMoneyTransaction(ctx, gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		onboarding, err := gateway.Container.Client(transaction).PayoutOnboarding.Query().
			Where(payoutonboarding.UserID(userID)).ForUpdate().Only(ctx)
		if ent.IsNotFound(err) {
			return ErrPayoutDestinationRequired
		}
		if err != nil {
			return err
		}
		country, err := gateway.readProfileCountry(ctx, transaction, userID, true)
		if err != nil {
			return err
		}
		if country != owner.ProfileCountry {
			return ErrVerificationRequired
		}
		if err := gateway.requireCurrentPayoutDestinationBinding(ctx, transaction, owner.Account, country); err != nil {
			return err
		}
		view, err := gateway.ReadVerificationLevelInTransaction(ctx, transaction, userID)
		if err != nil {
			return err
		}
		if view.Level < models.VerificationLevelPayout || !view.IdentityVerified || !strings.EqualFold(view.Country, owner.Country) {
			return ErrVerificationRequired
		}
		if onboarding.LegalName != owner.LegalName {
			return ErrPayoutDestinationRequired
		}
		var identity sealedOnboardingIdentity
		if onboarding.SealedIdentity == nil {
			return ErrPayoutDestinationRequired
		}
		if err := gateway.openSensitivePayload(*onboarding.SealedIdentity, &identity); err != nil {
			return err
		}
		binding := strings.Join([]string{
			country.ProfileID, strconv.FormatInt(country.Revision, 10), view.Country, onboarding.LegalName, identity.DateOfBirth, identity.IdType, identity.IdNumber,
			identity.AddressLine1, identity.City, identity.State,
		}, "\x00")
		if binding != owner.IdentityBinding {
			return ErrPayoutDestinationRequired
		}
		account, err := gateway.FindConnectedAccountRowForUser(ctx, transaction, userID)
		if errors.Is(err, ErrConnectedAccountMissing) {
			return ErrPayoutAccountNotVerified
		}
		if err != nil {
			return err
		}
		if account.ID != owner.Account.ID || !ConnectedAccountReadyForPayouts(account) {
			return ErrPayoutAccountNotVerified
		}
		if account.ProviderAccountID != "" && account.ProviderAccountID != account.RecipientCode && account.ProviderAccountID != providerAccount {
			return ErrPayoutDestinationRequired
		}
		return account.Update().SetProviderAccountID(providerAccount).AddVersion(1).Exec(ctx)
	})
}
