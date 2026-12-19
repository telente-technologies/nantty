package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/constants"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/connectedaccountjob"
	"nantty/modules/payments/src/generated/ent/customervalidation"
	"nantty/modules/payments/src/generated/ent/payoutonboarding"
	"nantty/modules/payments/src/generated/ent/predicate"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/modules/gateway/models"
	"nantty/platform/httpserver"
)

const customerValidationRetryAfter = 10 * time.Minute

var (
	ErrBvnRequired                    = httpserver.NewApiError(http.StatusUnprocessableEntity, "BVN_REQUIRED", "Add your BVN in payout setup so we can verify your bank account.")
	ErrBankAccountRequired            = httpserver.NewApiError(http.StatusConflict, "BANK_ACCOUNT_REQUIRED", "Add the bank account you want to be paid into first.")
	ErrBankValidationUnavailable      = httpserver.NewApiError(http.StatusServiceUnavailable, "BANK_VALIDATION_UNAVAILABLE", "We couldn't start bank verification. Try again in a moment.")
	ErrBankValidationNotSupported     = httpserver.NewApiError(http.StatusUnprocessableEntity, "BANK_VALIDATION_NOT_SUPPORTED", "Bank account verification is not available with the current payment provider.")
	ErrBankReverificationNotSupported = httpserver.NewApiError(http.StatusUnprocessableEntity, "BANK_REVERIFICATION_NOT_SUPPORTED", "We cannot reverify changed or previously submitted payout details with this provider. Contact support.")
)

type sealedOnboardingIdentity struct {
	DateOfBirth  string `json:"dateOfBirth"`
	AddressLine1 string `json:"addressLine1"`
	City         string `json:"city"`
	State        string `json:"state"`
	IdType       string `json:"idType"`
	IdNumber     string `json:"idNumber"`
}

type validationBinding struct {
	LegalName          string
	Role               string
	RegisteredBusiness bool
	Country            string
	ProfileID          string
	CountryRevision    int64
	Identity           sealedOnboardingIdentity
	BankCode           string
	AccountNumber      string
}

type customerValidationIntent struct {
	request interfaces.PayoutIdentityRequest
	id      string
	version int64
}

func (gateway *PaymentGateway) StartBankAccountValidation(ctx context.Context, userId string) (string, error) {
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
		requestTime := now
		if existing != nil && sameBinding && existing.Status == customervalidation.StatusPending && existing.ProviderCustomerID == "" {
			intentID, intentVersion, requestTime, retryExisting = existing.ID.String(), existing.Version, existing.RequestedAt, true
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
		request := interfaces.PayoutIdentityRequest{
			UserId: userId, Email: gateway.aliasEmailFor(userId), FirstName: firstName, LastName: lastName, Country: binding.Country, Bvn: binding.Identity.IdNumber,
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
		bindingCurrent := false
		onboarding, err := client.PayoutOnboarding.Query().Where(payoutonboarding.UserID(userId)).ForUpdate().Only(ctx)
		if err != nil {
			return err
		}
		binding, err := gateway.currentValidationBinding(ctx, transaction, onboarding)
		if err != nil {
			return err
		}
		bindingCurrent, err = gateway.validationBindingMatches(validation, binding)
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

func (gateway *PaymentGateway) currentValidationMatches(ctx context.Context, executor verificationLevelExecutor, validation *ent.CustomerValidation) (bool, error) {
	if validation.Provider != gateway.Container.Settings.DefaultProvider {
		return false, nil
	}
	onboarding, err := gateway.Container.Client(executor).PayoutOnboarding.Query().Where(payoutonboarding.UserID(validation.UserID)).Only(ctx)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	binding, err := gateway.currentValidationBinding(ctx, executor, onboarding)
	if errors.Is(err, ErrBvnRequired) || errors.Is(err, ErrBankAccountRequired) || errors.Is(err, ErrVerificationRequired) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return gateway.validationBindingMatches(validation, binding)
}

func (gateway *PaymentGateway) invalidateChangedValidation(ctx context.Context, transaction *sql.Tx, userId string) error {
	client := gateway.Container.Client(transaction)
	validation, err := client.CustomerValidation.Query().Where(customervalidation.UserID(userId)).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	matches, err := gateway.currentValidationMatches(ctx, transaction, validation)
	if err != nil {
		return err
	}
	if !matches && validation.Status != customervalidation.StatusFailed {
		if err := validation.Update().SetStatus(customervalidation.StatusFailed).SetFailureReason("").SetDecidedAt(gateway.Container.Now().UTC()).AddVersion(1).Exec(ctx); err != nil {
			return err
		}
		return gateway.refreshVerificationLevelInTransaction(ctx, transaction, userId)
	}
	return nil
}

func (gateway *PaymentGateway) currentValidationBinding(ctx context.Context, executor verificationLevelExecutor, onboarding *ent.PayoutOnboarding) (validationBinding, error) {
	var binding validationBinding
	binding.LegalName, binding.Role, binding.RegisteredBusiness = onboarding.LegalName, onboarding.Role, onboarding.RegisteredBusiness
	if onboarding.SealedIdentity != nil {
		if err := gateway.openSensitivePayload(*onboarding.SealedIdentity, &binding.Identity); err != nil {
			return binding, err
		}
	}
	if binding.Identity.IdType != "bvn" || len(binding.Identity.IdNumber) != 11 {
		return binding, ErrBvnRequired
	}
	_, transactional := executor.(*sql.Tx)
	country, err := gateway.readProfileCountry(ctx, executor, onboarding.UserID, transactional)
	if err != nil {
		return binding, err
	}
	binding.Country, binding.ProfileID, binding.CountryRevision = country.Country, country.ProfileID, country.Revision
	if len(binding.Country) != 2 || binding.Country[0] < 'A' || binding.Country[0] > 'Z' || binding.Country[1] < 'A' || binding.Country[1] > 'Z' {
		return binding, ErrVerificationRequired
	}
	bank, err := gateway.latestPayeeBankAccountWhereExecutor(ctx, executor, onboarding.UserID)
	if err != nil {
		return binding, err
	}
	binding.BankCode, binding.AccountNumber = bank.BankCode, bank.AccountNumber
	return binding, nil
}

func (gateway *PaymentGateway) validationBindingMatches(validation *ent.CustomerValidation, binding validationBinding) (bool, error) {
	if validation.SealedBinding == nil {
		return false, nil
	}
	var stored validationBinding
	if err := gateway.openSensitivePayload(*validation.SealedBinding, &stored); err != nil {
		return false, err
	}
	return stored == binding, nil
}

func (gateway *PaymentGateway) latestPayeeBankAccount(ctx context.Context, userId string) (interfaces.PayeeBankAccount, error) {
	return gateway.latestPayeeBankAccountWhere(ctx, userId)
}

func (gateway *PaymentGateway) latestConfirmedPayeeBankAccount(ctx context.Context, userId string) (interfaces.PayeeBankAccount, error) {
	return gateway.latestPayeeBankAccountWhere(ctx, userId, connectedaccountjob.StatusEQ(connectedaccountjob.StatusSucceeded))
}

func (gateway *PaymentGateway) latestPayeeBankAccountWhere(ctx context.Context, userId string, extra ...predicate.ConnectedAccountJob) (interfaces.PayeeBankAccount, error) {
	return gateway.latestPayeeBankAccountWhereExecutor(ctx, gateway.Container.Resources.Database, userId, extra...)
}

func (gateway *PaymentGateway) latestPayeeBankAccountWhereExecutor(ctx context.Context, executor databases.ExecutorQuerier, userId string, extra ...predicate.ConnectedAccountJob) (interfaces.PayeeBankAccount, error) {
	latest, err := gateway.Container.Client(executor).ConnectedAccountJob.Query().
		Where(append([]predicate.ConnectedAccountJob{connectedaccountjob.UserID(userId), connectedaccountjob.StepEQ(connectedaccountjob.StepCreateRecipient)}, extra...)...).
		Order(ent.Desc(connectedaccountjob.FieldVersion)).First(ctx)
	if ent.IsNotFound(err) || (err == nil && latest.SealedPayload == nil) {
		return interfaces.PayeeBankAccount{}, ErrBankAccountRequired
	}
	if err != nil {
		return interfaces.PayeeBankAccount{}, err
	}
	var bank interfaces.PayeeBankAccount
	if err := gateway.openSensitivePayload(*latest.SealedPayload, &bank); err != nil {
		return interfaces.PayeeBankAccount{}, err
	}
	if bank.AccountNumber == "" || bank.BankCode == "" {
		return interfaces.PayeeBankAccount{}, ErrBankAccountRequired
	}
	return bank, nil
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
