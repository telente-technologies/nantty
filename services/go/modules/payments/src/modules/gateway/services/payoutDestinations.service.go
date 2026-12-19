package services

import (
	"context"
	"crypto/hmac"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"nantty/modules/ledger/src/databases"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/providerpayoutdestination"
	"nantty/modules/payments/src/integrations"
	providerhttp "nantty/modules/payments/src/integrations/providerHttp"
	"nantty/modules/payments/src/interfaces"
	"nantty/platform/httpserver"
)

var (
	ErrPayoutDestinationRequired    = httpserver.NewApiError(http.StatusConflict, "PAYOUT_DESTINATION_REQUIRED", "Add and approve a USD payout destination in payout setup before accepting this order.")
	ErrPayoutDestinationUnavailable = httpserver.NewApiError(http.StatusServiceUnavailable, "PAYOUT_DESTINATION_UNAVAILABLE", "We couldn't confirm your payout destination. Try again shortly.")
)

type PayoutDestinationLink struct {
	Url       string
	ReturnUrl string
	ExpiresAt time.Time
}

type PayoutDestinationRefresh struct {
	Currency string `json:"currency"`
	Status   string `json:"status"`
	Last4    string `json:"accountLast4,omitempty"`
}

type payoutDestinationOwner struct {
	Account         *ent.ConnectedAccount
	ProviderAccount string
	Country         string
	LegalName       string
	AddressLine1    string
	City            string
	State           string
	Email           string
	FirstName       string
	LastName        string
	IdempotencyKey  string
	IdentityBinding string
	ProfileCountry  profileCountry
}

func (gateway *PaymentGateway) CreatePayoutDestinationLink(ctx context.Context, userID string) (PayoutDestinationLink, error) {
	owner, err := gateway.ensurePayoutDestinationOwner(ctx, userID)
	if err != nil {
		return PayoutDestinationLink{}, err
	}
	provider, err := gateway.bachsPayoutDestinationProvider()
	if err != nil {
		return PayoutDestinationLink{}, err
	}
	verification, err := provider.ReadAccountVerification(ctx, owner.ProviderAccount)
	if err != nil {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout account verification unavailable", "userId", userID, "error", providerhttp.RedactSecrets(err.Error()))
		return PayoutDestinationLink{}, ErrPayoutDestinationUnavailable
	}
	if verification.Status != interfaces.AccountVerificationVerified || !verification.PayoutsEnabled {
		return PayoutDestinationLink{}, ErrPayoutAccountNotVerified
	}
	link, err := provider.CreatePayoutDestinationLink(ctx, owner.ProviderAccount, gateway.Container.Settings.OnboardingReturnUrl, gateway.Container.Settings.OnboardingRefreshUrl)
	if err != nil {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout destination link could not be created", "userId", userID, "error", err)
		return PayoutDestinationLink{}, convertProviderError(err)
	}
	if link.ExpiresAt == nil || !link.ExpiresAt.After(gateway.Container.Now()) {
		return PayoutDestinationLink{}, ErrPayoutDestinationUnavailable
	}
	return PayoutDestinationLink{Url: link.Url, ReturnUrl: gateway.Container.Settings.OnboardingReturnUrl, ExpiresAt: link.ExpiresAt.UTC()}, nil
}

func (gateway *PaymentGateway) RefreshPayoutDestinations(ctx context.Context, userID string) (PayoutDestinationRefresh, error) {
	owner, err := gateway.ensurePayoutDestinationOwner(ctx, userID)
	if err != nil {
		return PayoutDestinationRefresh{}, err
	}
	provider, err := gateway.bachsPayoutDestinationProvider()
	if err != nil {
		return PayoutDestinationRefresh{}, err
	}
	destinations, err := provider.ListPayoutDestinations(ctx, owner.ProviderAccount, "USD")
	if err != nil {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout destinations could not be refreshed", "userId", userID, "error", err)
		return PayoutDestinationRefresh{}, ErrPayoutDestinationUnavailable
	}
	verification, err := provider.ReadAccountVerification(ctx, owner.ProviderAccount)
	if err != nil {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout account verification unavailable", "userId", userID, "error", providerhttp.RedactSecrets(err.Error()))
		return PayoutDestinationRefresh{}, ErrPayoutDestinationUnavailable
	}
	if verification.Status != interfaces.AccountVerificationVerified || !verification.PayoutsEnabled {
		return PayoutDestinationRefresh{}, ErrPayoutAccountNotVerified
	}
	var selected *integrations.BachsPayoutDestination
	approved := []*integrations.BachsPayoutDestination{}
	status := "not_added"
	for index := range destinations {
		destination := &destinations[index]
		if !strings.EqualFold(destination.Currency, "USD") || destination.Type != "bank_account" {
			continue
		}
		if destination.Status == "pending_review" {
			status = "pending_review"
		}
		if destination.Status != "approved" || !destination.IsUsable {
			continue
		}
		approved = append(approved, destination)
	}
	if len(approved) == 1 {
		selected = approved[0]
	} else if len(approved) > 1 {
		for _, destination := range approved {
			if destination.IsDefault {
				if selected != nil {
					selected = nil
					break
				}
				selected = destination
			}
		}
		if selected == nil {
			status = "ambiguous"
		}
	}
	if selected != nil {
		status = "approved"
		authoritative, err := provider.ReadPayoutDestination(ctx, owner.ProviderAccount, selected.ID)
		if err != nil {
			gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout destination could not be verified", "userId", userID, "error", err)
			return PayoutDestinationRefresh{}, ErrPayoutDestinationUnavailable
		}
		if authoritative.ID != selected.ID || authoritative.Currency != "USD" || authoritative.Type != "bank_account" ||
			authoritative.Status != "approved" || !authoritative.IsUsable {
			selected = nil
			status = "pending_review"
		} else {
			selected = &authoritative
		}
	}
	last4 := ""
	if selected != nil {
		last4 = lastFour(selected.AccountNumber)
	}
	if err := gateway.storeRefreshedPayoutDestination(ctx, owner, selected); err != nil {
		return PayoutDestinationRefresh{}, err
	}
	return PayoutDestinationRefresh{Currency: "USD", Status: status, Last4: last4}, nil
}

func (gateway *PaymentGateway) RequireApprovedPayoutDestination(ctx context.Context, userID, currency string) error {
	if strings.EqualFold(currency, walletCurrency) {
		return nil
	}
	if !strings.EqualFold(currency, "USD") {
		return ErrCurrencyNotSupported
	}
	record, account, err := gateway.findSavedPayoutDestination(ctx, gateway.Container.Resources.Database, userID, currency)
	if err != nil {
		return err
	}
	provider, err := gateway.bachsPayoutDestinationProvider()
	if err != nil {
		return err
	}
	verification, err := provider.ReadAccountVerification(ctx, account.ProviderAccountID)
	if err != nil {
		gateway.Container.Resources.Logger.WarnContext(ctx, "bachs payout account verification unavailable", "userId", userID, "error", providerhttp.RedactSecrets(err.Error()))
		return ErrPayoutDestinationUnavailable
	}
	if verification.Status != interfaces.AccountVerificationVerified || !verification.PayoutsEnabled {
		return ErrPayoutDestinationRequired
	}
	destination, err := provider.ReadPayoutDestination(ctx, account.ProviderAccountID, record.ProviderDestinationID)
	if err != nil {
		var requestErr *integrations.ProviderRequestError
		if errors.As(err, &requestErr) && requestErr.StatusCode == http.StatusNotFound {
			return ErrPayoutDestinationRequired
		}
		gateway.Container.Resources.Logger.WarnContext(ctx, "saved bachs payout destination verification unavailable", "userId", userID, "currency", currency, "error", providerhttp.RedactSecrets(err.Error()))
		return ErrPayoutDestinationUnavailable
	}
	if destination.ID != record.ProviderDestinationID || !strings.EqualFold(destination.Currency, currency) ||
		destination.Type != "bank_account" || destination.Status != "approved" || !destination.IsUsable {
		gateway.Container.Resources.Logger.WarnContext(ctx, "saved bachs payout destination is no longer usable", "userId", userID, "currency", currency)
		return ErrPayoutDestinationRequired
	}
	current, currentAccount, err := gateway.findSavedPayoutDestination(ctx, gateway.Container.Resources.Database, userID, currency)
	if err != nil {
		return err
	}
	if current.AccountFingerprint != record.AccountFingerprint || currentAccount.ProviderAccountID != account.ProviderAccountID {
		return ErrPayoutDestinationRequired
	}
	return nil
}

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

func (gateway *PaymentGateway) storeRefreshedPayoutDestination(ctx context.Context, owner payoutDestinationOwner, destination *integrations.BachsPayoutDestination) error {
	return databases.RunInMoneyTransaction(ctx, gateway.Container.Resources.Database, func(ctx context.Context, transaction *sql.Tx) error {
		country, err := gateway.readProfileCountry(ctx, transaction, owner.Account.UserID, true)
		if err != nil {
			return err
		}
		if country != owner.ProfileCountry {
			return ErrVerificationRequired
		}
		account, err := gateway.FindConnectedAccountRowForUser(ctx, transaction, owner.Account.UserID)
		if errors.Is(err, ErrConnectedAccountMissing) {
			return ErrPayoutDestinationRequired
		}
		if err != nil {
			return err
		}
		if account.ID != owner.Account.ID || account.ProviderAccountID != owner.ProviderAccount || !ConnectedAccountReadyForPayouts(account) {
			return ErrPayoutDestinationRequired
		}
		if err := gateway.requireCurrentPayoutDestinationBinding(ctx, transaction, account, country); err != nil {
			return err
		}
		client := gateway.Container.Client(transaction)
		if _, err := client.ProviderPayoutDestination.Delete().Where(
			providerpayoutdestination.ConnectedAccountID(account.ID), providerpayoutdestination.Currency("USD"),
		).Exec(ctx); err != nil {
			return err
		}
		if destination == nil {
			return nil
		}
		fingerprint := gateway.payoutDestinationFingerprint(owner.ProviderAccount, destination.ID, country)
		return client.ProviderPayoutDestination.Create().SetConnectedAccountID(account.ID).SetAccountFingerprint(fingerprint).
			SetCurrency("USD").SetBankCode("bachs").SetAccountLast4(lastFour(destination.AccountNumber)).
			SetProviderDestinationID(destination.ID).SetCreatedAt(gateway.Container.Now()).Exec(ctx)
	})
}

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
