package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/constants"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/customervalidation"
	"nantty/modules/payments/src/generated/ent/payoutonboarding"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/modules/gateway/models"
)

const customerValidationRetryAfter = 10 * time.Minute

type customerValidationIntent struct {
	request interfaces.PayoutIdentityRequest
	id      string
	version int64
}

func (gateway *PaymentGateway) StartBankAccountValidation(ctx context.Context, userId string) (string, error) {
	if bachsBvnBindingUnverifiable(gateway.Container.Settings.DefaultProvider) {
		return "", ErrBachsBvnBindingUnverifiable
	}
	if gateway.customerValidationMode() == models.CustomerValidationOff {
		return "not_required", nil
	}
	verifier, err := gateway.Container.DefaultIdentity()
	if err != nil {
		return "", ErrBankValidationNotSupported
	}
	existingSubject, err := gateway.findUserProviderAccount(ctx, userId)
	if err != nil {
		return "", err
	}
	var status string
	var intent *customerValidationIntent
	err = databases.RunInMoneyTransaction(ctx, gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		client, now := gateway.Container.Client(transaction), gateway.Container.Now().UTC()
		onboarding, err := client.PayoutOnboarding.Query().Where(payoutonboarding.UserID(userId)).ForUpdate().Only(ctx)
		if ent.IsNotFound(err) || (err == nil && onboarding.LegalName == "") {
			return ErrOnboardingStepOrder
		}
		if err != nil {
			return err
		}
		binding, err := gateway.currentValidationBinding(ctx, transaction, onboarding)
		if err != nil {
			return err
		}
		if binding.Identity.IdType != "bvn" || len(binding.Identity.IdNumber) != 11 {
			return ErrBvnRequired
		}
		existing, err := client.CustomerValidation.Query().Where(customervalidation.UserID(userId)).ForUpdate().Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return err
		}
		sameBinding := false
		if existing != nil {
			matches, err := gateway.validationBindingMatches(existing, binding)
			if err != nil {
				return err
			}
			sameBinding = matches && existing.Provider == gateway.Container.Settings.DefaultProvider
			if sameBinding && existing.Status == customervalidation.StatusVerified {
				status = string(existing.Status)
				return nil
			}
			if sameBinding && existing.Status == customervalidation.StatusPending &&
				(existing.ProviderCustomerID != "" || now.Sub(existing.RequestedAt) < customerValidationRetryAfter) {
				status = string(existing.Status)
				return nil
			}
			if gateway.Container.Settings.DefaultProvider == constants.ProviderBachs {
				if !sameBinding || existing.Status != customervalidation.StatusPending || existing.ProviderCustomerID != "" {
					return ErrBankReverificationNotSupported
				}
			}
		}
		sealed, err := gateway.sealSensitivePayload(binding)
		if err != nil {
			return err
		}
		firstName, lastName := splitLegalName(binding.LegalName)
		var intentID string
		var intentVersion int64
		retryExisting := false
		if existing != nil && sameBinding && existing.Status == customervalidation.StatusPending && existing.ProviderCustomerID == "" {
			intentID, intentVersion, retryExisting = existing.ID.String(), existing.Version, true
		} else if existing != nil {
			intentID, intentVersion = existing.ID.String(), existing.Version+1
			if err := existing.Update().SetProvider(gateway.Container.Settings.DefaultProvider).SetProviderCustomerID("").SetStatus(customervalidation.StatusPending).
				SetBankCode(binding.BankCode).SetAccountLast4(lastFour(binding.AccountNumber)).SetSealedBinding(sealed).SetFailureReason("").SetRequestedAt(now).ClearDecidedAt().AddVersion(1).Exec(ctx); err != nil {
				return err
			}
		} else {
			created, err := client.CustomerValidation.Create().SetUserID(userId).SetProvider(gateway.Container.Settings.DefaultProvider).
				SetStatus(customervalidation.StatusPending).SetRequestedAt(now).SetBankCode(binding.BankCode).
				SetAccountLast4(lastFour(binding.AccountNumber)).SetSealedBinding(sealed).Save(ctx)
			if err != nil {
				return err
			}
			intentID, intentVersion = created.ID.String(), created.Version
		}
		contactEmail, err := gateway.verifiedPayoutContactEmail(ctx, transaction, userId)
		if err != nil {
			return err
		}
		request := interfaces.PayoutIdentityRequest{
			UserId: userId, Email: contactEmail, FirstName: firstName, LastName: lastName, Country: binding.Country, Bvn: binding.Identity.IdNumber,
			BankCode: binding.BankCode, AccountNumber: binding.AccountNumber, SubjectId: existingSubject,
			IdempotencyKey: fmt.Sprintf("payout-identity:%s:%d", intentID, intentVersion), RetryExisting: retryExisting,
		}
		intent = &customerValidationIntent{request: request, id: intentID, version: intentVersion}
		status = string(customervalidation.StatusPending)
		return gateway.refreshVerificationLevelInTransaction(ctx, transaction, userId)
	})
	if err != nil || intent == nil {
		return status, err
	}
	customerID, requestErr := verifier.RequestPayoutIdentityCheck(ctx, intent.request)
	if errors.Is(requestErr, interfaces.ErrCapabilityNotSupported) {
		if persistErr := gateway.finishCustomerValidationIntent(ctx, userId, *intent, "", false); persistErr != nil {
			return "", persistErr
		}
		return "", ErrBankReverificationNotSupported
	}
	if requestErr != nil || customerID == "" {
		gateway.Container.Resources.Logger.WarnContext(ctx, "payout identity check request failed", "userId", userId, "error", requestErr)
		return "", ErrBankValidationUnavailable
	}
	if err := gateway.finishCustomerValidationIntent(ctx, userId, *intent, customerID, true); err != nil {
		return "", err
	}
	return status, nil
}

func (gateway *PaymentGateway) finishCustomerValidationIntent(ctx context.Context, userId string, intent customerValidationIntent, customerID string, providerAccepted bool) error {
	stale := false
	err := databases.RunInMoneyTransaction(ctx, gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		client := gateway.Container.Client(transaction)
		validation, err := client.CustomerValidation.Query().Where(customervalidation.UserID(userId)).ForUpdate().Only(ctx)
		if err != nil {
			return err
		}
		if validation.ID.String() != intent.id || validation.Version != intent.version || validation.Status != customervalidation.StatusPending {
			stale = true
			return nil
		}
		onboarding, err := client.PayoutOnboarding.Query().Where(payoutonboarding.UserID(userId)).ForUpdate().Only(ctx)
		if err != nil {
			return err
		}
		binding, err := gateway.currentValidationBinding(ctx, transaction, onboarding)
		if err != nil {
			return err
		}
		bindingCurrent, err := gateway.validationBindingMatches(validation, binding)
		if err != nil {
			return err
		}
		update := validation.Update().SetProviderCustomerID(customerID).AddVersion(1)
		if !providerAccepted || !bindingCurrent {
			stale = !bindingCurrent
			update.SetStatus(customervalidation.StatusFailed).SetFailureReason("").SetDecidedAt(gateway.Container.Now().UTC())
		} else {
			update.SetStatus(customervalidation.StatusPending).SetFailureReason("").ClearDecidedAt()
		}
		if err := update.Exec(ctx); err != nil {
			return err
		}
		return gateway.refreshVerificationLevelInTransaction(ctx, transaction, userId)
	})
	if err != nil {
		return err
	}
	if stale {
		return ErrBankValidationUnavailable
	}
	return nil
}

func splitLegalName(legalName string) (string, string) {
	parts := strings.Fields(legalName)
	switch len(parts) {
	case 0:
		return "", ""
	case 1:
		return parts[0], parts[0]
	}
	return parts[0], parts[len(parts)-1]
}
