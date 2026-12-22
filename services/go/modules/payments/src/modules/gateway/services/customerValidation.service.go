package services

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/constants"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/connectedaccountjob"
	"nantty/modules/payments/src/generated/ent/customervalidation"
	"nantty/modules/payments/src/generated/ent/payoutonboarding"
	"nantty/modules/payments/src/generated/ent/predicate"
	"nantty/modules/payments/src/interfaces"
	"nantty/platform/httpserver"
)

var (
	ErrBachsBvnBindingUnverifiable = httpserver.NewApiError(http.StatusUnprocessableEntity, "BACHS_BVN_BINDING_UNVERIFIABLE", "Bachs cannot confirm the submitted BVN belongs to the verified person. Payout verification is unavailable until this is supported.")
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

func (gateway *PaymentGateway) currentValidationMatches(ctx context.Context, executor verificationLevelExecutor, validation *ent.CustomerValidation) (bool, error) {
	if validation.Provider != gateway.Container.Settings.DefaultProvider {
		return false, nil
	}
	// Existing Bachs approvals cannot prove which BVN was verified.
	if bachsBvnBindingUnverifiable(validation.Provider) {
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

// Bachs exposes bvn_provided and a general verification status. Neither
// attests that the verified person used the BVN in our sealed binding.
func bachsBvnBindingUnverifiable(provider string) bool {
	return provider == constants.ProviderBachs
}
