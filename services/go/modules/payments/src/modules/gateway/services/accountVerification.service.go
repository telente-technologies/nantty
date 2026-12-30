package services

import (
	"context"
	"database/sql"
	"errors"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/customervalidation"
	"nantty/modules/payments/src/generated/ent/payoutonboarding"
	"nantty/modules/payments/src/generated/ent/providerwallet"
	"nantty/modules/payments/src/interfaces"
)

type BankValidationStart struct {
	Status          string   `json:"status"`
	VerificationUrl string   `json:"verificationUrl,omitempty"`
	Reference       string   `json:"reference,omitempty"`
	Requirements    []string `json:"requirements,omitempty"`
}

func (gateway *PaymentGateway) accountVerifier() (interfaces.AccountVerificationProvider, bool) {
	provider, err := gateway.Container.DefaultProvider()
	if err != nil {
		return nil, false
	}
	verifier, supported := provider.(interfaces.AccountVerificationProvider)
	return verifier, supported
}

func (gateway *PaymentGateway) findUserProviderAccount(ctx context.Context, userId string) (string, error) {
	client := gateway.Container.Client(gateway.Container.Resources.Database)
	wallet, err := client.ProviderWallet.Query().Where(providerwallet.UserID(userId), providerwallet.Provider(gateway.walletProviderName()), providerwallet.AccountRefNEQ("")).First(ctx)
	if err == nil {
		return wallet.AccountRef, nil
	}
	if !ent.IsNotFound(err) {
		return "", err
	}
	validation, err := client.CustomerValidation.Query().Where(customervalidation.UserID(userId), customervalidation.Provider(gateway.Container.Settings.DefaultProvider)).Only(ctx)
	if ent.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return validation.ProviderCustomerID, nil
}

func (gateway *PaymentGateway) StartPayoutIdentityValidation(ctx context.Context, userId, returnTo string) (BankValidationStart, error) {
	status, err := gateway.StartBankAccountValidation(ctx, userId)
	if err != nil || status != string(customervalidation.StatusPending) {
		return BankValidationStart{Status: status}, err
	}
	verifier, supported := gateway.accountVerifier()
	if !supported {
		return BankValidationStart{Status: status}, nil
	}
	validation, err := gateway.Container.Client(gateway.Container.Resources.Database).CustomerValidation.Query().Where(customervalidation.UserID(userId)).Only(ctx)
	if err != nil {
		return BankValidationStart{}, err
	}
	if returnTo == "" || !gateway.IsAllowedReturnUrl(returnTo) {
		returnTo = gateway.Container.Settings.OnboardingReturnUrl
	}
	link, err := verifier.CreateOnboardingLink(ctx, validation.ProviderCustomerID, returnTo, gateway.Container.Settings.OnboardingRefreshUrl)
	if err != nil {
		gateway.Container.Resources.Logger.WarnContext(ctx, "payout verification link could not be created", "userId", userId, "error", err)
		return BankValidationStart{}, ErrBankValidationUnavailable
	}
	return BankValidationStart{Status: status, VerificationUrl: link.Url, Reference: validation.ProviderCustomerID}, nil
}

func (gateway *PaymentGateway) RefreshPayoutIdentityValidation(ctx context.Context, userId string) (BankValidationStart, error) {
	validation, err := gateway.Container.Client(gateway.Container.Resources.Database).CustomerValidation.Query().Where(customervalidation.UserID(userId)).Only(ctx)
	if ent.IsNotFound(err) {
		return BankValidationStart{Status: "not_started"}, nil
	}
	if err != nil {
		return BankValidationStart{}, err
	}
	matches, err := gateway.currentValidationMatches(ctx, gateway.Container.Resources.Database, validation)
	if err != nil {
		return BankValidationStart{}, err
	}
	if !matches {
		if err := databases.RunInMoneyTransaction(ctx, gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
			return gateway.invalidateChangedValidation(ctx, transaction, userId)
		}); err != nil {
			return BankValidationStart{}, err
		}
		return BankValidationStart{Status: string(customervalidation.StatusFailed)}, nil
	}
	if validation.Status != customervalidation.StatusPending || validation.ProviderCustomerID == "" {
		return BankValidationStart{Status: string(validation.Status)}, nil
	}
	status, requirements, err := gateway.decideAccountVerification(ctx, validation.ProviderCustomerID)
	return BankValidationStart{Status: status, Requirements: requirements}, err
}

func (gateway *PaymentGateway) HandleAccountVerificationNotification(ctx context.Context, accountId string) error {
	if accountId == "" {
		return nil
	}
	_, _, err := gateway.decideAccountVerification(ctx, accountId)
	return err
}

func (gateway *PaymentGateway) decideAccountVerification(ctx context.Context, accountId string) (string, []string, error) {
	verifier, supported := gateway.accountVerifier()
	if !supported {
		return "", nil, ErrBankValidationNotSupported
	}
	initial, err := gateway.Container.Client(gateway.Container.Resources.Database).CustomerValidation.Query().
		Where(customervalidation.Provider(gateway.Container.Settings.DefaultProvider), customervalidation.ProviderCustomerID(accountId)).Only(ctx)
	if ent.IsNotFound(err) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	if initial.Status == customervalidation.StatusFailed || initial.SealedBinding == nil {
		return string(initial.Status), nil, nil
	}
	verification, err := verifier.ReadAccountVerification(ctx, accountId)
	if err != nil {
		return "", nil, convertProviderError(err)
	}
	if verification.AccountId != accountId {
		return "", nil, errors.New("the provider described another account")
	}
	var userId string
	var decided customervalidation.Status
	err = databases.RunInMoneyTransaction(ctx, gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		client := gateway.Container.Client(transaction)
		_, err := client.PayoutOnboarding.Query().Where(payoutonboarding.UserID(initial.UserID)).ForUpdate().Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		validation, err := client.CustomerValidation.Query().Where(customervalidation.Provider(gateway.Container.Settings.DefaultProvider), customervalidation.ProviderCustomerID(accountId)).ForUpdate().Only(ctx)
		if ent.IsNotFound(err) {
			gateway.Container.Resources.Logger.WarnContext(ctx, "verification result for an unknown payment account")
			return nil
		}
		if err != nil {
			return err
		}
		userId, decided = validation.UserID, validation.Status
		if validation.ID != initial.ID || validation.Version != initial.Version || validation.Status != initial.Status {
			return nil
		}
		matches, err := gateway.currentValidationMatches(ctx, transaction, validation)
		if err != nil {
			return err
		}
		if !matches {
			if err := validation.Update().SetStatus(customervalidation.StatusFailed).SetFailureReason("").SetDecidedAt(gateway.Container.Now().UTC()).AddVersion(1).Exec(ctx); err != nil {
				return err
			}
			decided = customervalidation.StatusFailed
			return gateway.refreshVerificationLevelInTransaction(ctx, transaction, validation.UserID)
		}
		next := customervalidation.StatusPending
		reason := ""
		switch verification.Status {
		case interfaces.AccountVerificationVerified:
			next = customervalidation.StatusVerified
		case interfaces.AccountVerificationRejected:
			next, reason = customervalidation.StatusFailed, firstNonEmpty(verification.Reason, "The payment provider could not verify this account.")
		}
		if next == validation.Status || (validation.Status == customervalidation.StatusVerified && next == customervalidation.StatusPending) {
			return nil
		}
		update := validation.Update().SetStatus(next).SetFailureReason(truncate(reason, 300)).AddVersion(1)
		if next == customervalidation.StatusPending {
			update.ClearDecidedAt()
		} else {
			update.SetDecidedAt(gateway.Container.Now().UTC())
		}
		if err := update.Exec(ctx); err != nil {
			return err
		}
		decided = next
		return gateway.refreshVerificationLevelInTransaction(ctx, transaction, validation.UserID)
	})
	if err != nil || userId == "" {
		return string(decided), verification.Requirements, err
	}
	if decided == customervalidation.StatusVerified {
		if _, err := gateway.EnsureProviderWalletAtLevelOne(ctx, userId); err != nil && !errors.Is(err, ErrVerificationRequired) {
			gateway.Container.Resources.Logger.WarnContext(ctx, "wallet provisioning after verification failed; the worker retries", "userId", userId, "error", err)
		}
	}
	return string(decided), verification.Requirements, nil
}
