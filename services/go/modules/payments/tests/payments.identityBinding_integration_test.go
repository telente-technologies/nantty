package payments_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/modules/gateway/models"
	"nantty/modules/payments/src/modules/gateway/services"
	"nantty/platform/secretbox"
)

type blockingIdentityProvider struct {
	interfaces.PaymentProvider
	interfaces.AccountVerificationProvider
	started chan struct{}
	release chan struct{}
}

type retryIdentityProvider struct {
	interfaces.PaymentProvider
	interfaces.IdentityVerifier
	requests int
}

type blockingPayoutIdentityVerifier struct {
	interfaces.PaymentProvider
	interfaces.IdentityVerifier
	started chan struct{}
	release chan struct{}
}

func (provider *blockingPayoutIdentityVerifier) RequestPayoutIdentityCheck(ctx context.Context, request interfaces.PayoutIdentityRequest) (string, error) {
	close(provider.started)
	<-provider.release
	return "new_identity_reference", nil
}

func (provider *retryIdentityProvider) RequestPayoutIdentityCheck(ctx context.Context, request interfaces.PayoutIdentityRequest) (string, error) {
	provider.requests++
	return "new_identity_reference", nil
}

func (provider *blockingIdentityProvider) ReadAccountVerification(ctx context.Context, account string) (interfaces.AccountVerification, error) {
	result, err := provider.AccountVerificationProvider.ReadAccountVerification(ctx, account)
	close(provider.started)
	<-provider.release
	return result, err
}

func TestIdentityBindingRejectsChangedDetailsAndLegacyRows(t *testing.T) {
	for _, scenario := range []string{"bvn", "middle-name", "business", "bank-last-four", "onboarding-bank", "legacy", "legacy-revision", "country", "country-restore", "country-recreated", "missing-country", "same", "normalized-country", "theme"} {
		t.Run(scenario, func(t *testing.T) {
			harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
			container := harness.Payments.Application.Container
			container.Settings.CustomerValidationMode = "required"
			gateway := harness.Payments.Application.Gateway
			ctx := context.Background()
			user := uuid.NewString()
			harness.PreparePayoutOnboarding(user, false)
			harness.CompletePayoutVerification(user)
			table := pgx.Identifier{container.Settings.Money.DatabaseSchema, "customer_validations"}.Sanitize()
			var sealed []byte
			if err := harness.Database.QueryRow("SELECT sealed_binding FROM "+table+" WHERE user_id = $1", user).Scan(&sealed); err != nil {
				t.Fatal(err)
			}
			bank := paymentstesting.TestBankAccountNumberFor(user)
			if len(sealed) == 0 || bytes.Contains(sealed, []byte("22212345678")) || bytes.Contains(sealed, []byte(bank)) || bytes.Contains(sealed, []byte("Temitope")) {
				t.Fatal("binding must be encrypted")
			}
			identity := services.OnboardingIdentityInput{Role: "creator", LegalName: "Temitope Adeyemi", DateOfBirth: "1994-02-03", AddressLine1: "4 Allen Avenue", City: "Ikeja", State: "Lagos", IdType: "bvn", IdNumber: "22212345678"}
			switch scenario {
			case "legacy-revision":
				opened, err := secretbox.OpenWithAesGcm(container.Settings.DataEncryptionKey, sealed)
				if err != nil {
					t.Fatal(err)
				}
				var old map[string]any
				if err := json.Unmarshal(opened, &old); err != nil {
					t.Fatal(err)
				}
				delete(old, "ProfileID")
				delete(old, "CountryRevision")
				payload, err := json.Marshal(old)
				if err != nil {
					t.Fatal(err)
				}
				oldSealed, err := secretbox.SealWithAesGcm(container.Settings.DataEncryptionKey, payload)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := harness.Database.Exec("UPDATE "+table+" SET sealed_binding = $2 WHERE user_id = $1", user, oldSealed); err != nil {
					t.Fatal(err)
				}
			case "theme":
				if _, err := harness.Database.Exec("UPDATE "+pgx.Identifier{harness.UsersSchema, "profiles"}.Sanitize()+" SET theme = 'dark' WHERE account_id = $1::uuid", user); err != nil {
					t.Fatal(err)
				}
			case "country-recreated":
				profiles := pgx.Identifier{harness.UsersSchema, "profiles"}.Sanitize()
				if _, err := harness.Database.Exec("DELETE FROM "+profiles+" WHERE account_id = $1::uuid", user); err != nil {
					t.Fatal(err)
				}
				if _, err := harness.Database.Exec("INSERT INTO "+profiles+" (account_id, kind, country_code) VALUES ($1::uuid, 'personal', 'NG')", user); err != nil {
					t.Fatal(err)
				}
			case "country-restore":
				for _, country := range []string{"GH", "NG"} {
					if _, err := harness.Database.Exec("UPDATE "+pgx.Identifier{harness.UsersSchema, "profiles"}.Sanitize()+" SET country_code = $2 WHERE account_id = $1::uuid", user, country); err != nil {
						t.Fatal(err)
					}
				}
			case "country", "missing-country", "normalized-country":
				country := map[string]string{"country": "GH", "missing-country": "", "normalized-country": " ng "}[scenario]
				if _, err := harness.Database.Exec("UPDATE "+pgx.Identifier{harness.UsersSchema, "profiles"}.Sanitize()+" SET country_code = $2 WHERE account_id = $1::uuid", user, country); err != nil {
					t.Fatal(err)
				}
			case "bvn":
				identity.IdNumber = "33312345678"
			case "middle-name":
				identity.LegalName = "Temitope Other Adeyemi"
			case "business":
				identity.RegisteredBusiness = true
			case "bank-last-four", "onboarding-bank":
				other := "1" + bank[1:]
				if other == bank {
					other = "2" + bank[1:]
				}
				if scenario == "onboarding-bank" {
					if err := gateway.SavePayoutOnboardingBank(ctx, user, services.OnboardingBankInput{BankCode: "058", BankName: "GTBank", AccountNumber: other}); err != nil {
						t.Fatal(err)
					}
				} else {
					if _, err := gateway.EnqueueConnectedAccountStep(ctx, user, models.JobStepCreateRecipient, interfaces.PayeeBankAccount{UserId: user, BankCode: "058", AccountNumber: other, AccountName: "TEMITOPE ADEYEMI", Currency: "NGN"}); err != nil {
						t.Fatal(err)
					}
				}
			case "legacy":
				if _, err := harness.Database.Exec("UPDATE "+table+" SET sealed_binding = NULL WHERE user_id = $1", user); err != nil {
					t.Fatal(err)
				}
			}
			if scenario == "bvn" || scenario == "middle-name" || scenario == "business" || scenario == "same" {
				if err := gateway.SavePayoutOnboardingIdentity(ctx, user, identity); err != nil {
					t.Fatal(err)
				}
			}
			level, err := gateway.ReadVerificationLevel(ctx, user)
			if err != nil {
				t.Fatal(err)
			}
			if scenario == "same" || scenario == "normalized-country" || scenario == "theme" {
				if level.Level != 1 {
					t.Fatalf("unchanged identity lost verification: %+v", level)
				}
				return
			}
			if level.Level != 0 {
				t.Fatalf("changed or unbound identity remained verified: %+v", level)
			}
			if scenario == "country" || scenario == "missing-country" {
				refreshed, err := gateway.RefreshPayoutIdentityValidation(ctx, user)
				if err != nil || refreshed.Status != "failed" {
					t.Fatalf("country change did not invalidate verification: %+v %v", refreshed, err)
				}
				var status string
				if err := harness.Database.QueryRow("SELECT status FROM "+table+" WHERE user_id = $1", user).Scan(&status); err != nil || status != "failed" {
					t.Fatalf("country invalidation was not persisted: status=%q err=%v", status, err)
				}
			}
			_, err = gateway.StartBankAccountValidation(ctx, user)
			if scenario == "missing-country" && errors.Is(err, services.ErrVerificationRequired) {
				return
			}
			if !errors.Is(err, services.ErrBankReverificationNotSupported) {
				t.Fatalf("unsupported reverification: %v", err)
			}
		})
	}
}

func TestStaleIdentityCallbackCannotVerifyChangedBank(t *testing.T) {
	for _, scenario := range []string{"bank", "identity", "country", "country-restore", "version"} {
		t.Run(scenario, func(t *testing.T) {
			testStaleIdentityCallback(t, scenario)
		})
	}
}

func testStaleIdentityCallback(t *testing.T, scenario string) {
	t.Helper()
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	container := harness.Payments.Application.Container
	container.Settings.CustomerValidationMode = "required"
	gateway := harness.Payments.Application.Gateway
	ctx := context.Background()
	user := uuid.NewString()
	harness.PreparePayoutOnboarding(user, false)
	validation := harness.Call("POST", "/api/v1/payments/payout-onboarding/me/bank-validation", harness.Tokens.UserAccessToken(user), "", nil)
	if validation.Status != 202 {
		t.Fatalf("start: %d %s", validation.Status, validation.Raw)
	}

	account := validation.Body["reference"].(string)
	original := container.Providers[container.Settings.DefaultProvider]
	blocking := &blockingIdentityProvider{PaymentProvider: original, AccountVerificationProvider: original.(interfaces.AccountVerificationProvider), started: make(chan struct{}), release: make(chan struct{})}
	container.Providers[container.Settings.DefaultProvider] = blocking
	done := make(chan error, 1)
	go func() { done <- gateway.HandleAccountVerificationNotification(ctx, account) }()
	<-blocking.started
	table := pgx.Identifier{container.Settings.Money.DatabaseSchema, "customer_validations"}.Sanitize()
	switch scenario {
	case "country-restore":
		for _, country := range []string{"GH", "NG"} {
			if _, err := harness.Database.Exec("UPDATE "+pgx.Identifier{harness.UsersSchema, "profiles"}.Sanitize()+" SET country_code = $2 WHERE account_id = $1::uuid", user, country); err != nil {
				t.Fatal(err)
			}
		}
	case "country":
		if _, err := harness.Database.Exec("UPDATE "+pgx.Identifier{harness.UsersSchema, "profiles"}.Sanitize()+" SET country_code = 'GH' WHERE account_id = $1::uuid", user); err != nil {
			t.Fatal(err)
		}
	case "bank":
		bank := paymentstesting.TestBankAccountNumberFor(user)
		other := "1" + bank[1:]
		if other == bank {
			other = "2" + bank[1:]
		}
		if _, err := gateway.EnqueueConnectedAccountStep(ctx, user, models.JobStepCreateRecipient, interfaces.PayeeBankAccount{UserId: user, BankCode: "058", AccountNumber: other, AccountName: "TEMITOPE ADEYEMI", Currency: "NGN"}); err != nil {
			t.Fatal(err)
		}
	case "identity":
		if err := gateway.SavePayoutOnboardingIdentity(ctx, user, services.OnboardingIdentityInput{Role: "creator", LegalName: "Temitope Adeyemi", DateOfBirth: "1994-02-03", AddressLine1: "4 Allen Avenue", City: "Ikeja", State: "Lagos", IdType: "bvn", IdNumber: "33312345678"}); err != nil {
			t.Fatal(err)
		}
	case "version":
		if _, err := harness.Database.Exec("UPDATE "+table+" SET version = version + 1 WHERE user_id = $1", user); err != nil {
			t.Fatal(err)
		}
	}
	close(blocking.release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	var status string
	expected := "failed"
	if scenario == "version" {
		expected = "pending"
	}
	if err := harness.Database.QueryRow("SELECT status FROM "+table+" WHERE user_id = $1", user).Scan(&status); err != nil || status != expected {
		t.Fatalf("stale callback changed validation: status=%q err=%v", status, err)
	}
}

func TestOtherProviderCanRetryChangedIdentityWithNewReference(t *testing.T) {
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	container := harness.Payments.Application.Container
	container.Settings.CustomerValidationMode = "required"
	gateway := harness.Payments.Application.Gateway
	ctx := context.Background()
	user := uuid.NewString()
	harness.PreparePayoutOnboarding(user, false)
	provider := container.Providers[container.Settings.DefaultProvider]
	retry := &retryIdentityProvider{PaymentProvider: provider, IdentityVerifier: provider.(interfaces.IdentityVerifier)}
	container.Providers["other"] = retry
	schema := container.Settings.Money.DatabaseSchema
	for _, table := range []string{"connected_accounts", "customer_validations"} {
		if _, err := harness.Database.Exec("UPDATE "+pgx.Identifier{schema, table}.Sanitize()+" SET provider = 'other' WHERE user_id = $1", user); err != nil {
			t.Fatal(err)
		}
	}
	container.Settings.DefaultProvider = "other"
	if err := gateway.SavePayoutOnboardingIdentity(ctx, user, services.OnboardingIdentityInput{Role: "creator", LegalName: "Temitope Adeyemi", DateOfBirth: "1994-02-03", AddressLine1: "4 Allen Avenue", City: "Ikeja", State: "Lagos", IdType: "bvn", IdNumber: "33312345678"}); err != nil {
		t.Fatal(err)
	}
	status, err := gateway.StartBankAccountValidation(ctx, user)
	if err != nil || status != "pending" || retry.requests != 1 {
		t.Fatalf("new provider reference should permit retry: status=%q requests=%d error=%v", status, retry.requests, err)
	}
}

func TestPayoutIdentityProviderRequestDoesNotHoldOnboardingLock(t *testing.T) {
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	container := harness.Payments.Application.Container
	container.Settings.CustomerValidationMode = "required"
	gateway := harness.Payments.Application.Gateway
	ctx := context.Background()
	user := uuid.NewString()
	harness.PreparePayoutOnboarding(user, false)
	original := container.Providers[container.Settings.DefaultProvider]
	blocking := &blockingPayoutIdentityVerifier{
		PaymentProvider:  original,
		IdentityVerifier: original.(interfaces.IdentityVerifier),
		started:          make(chan struct{}),
		release:          make(chan struct{}),
	}
	container.Providers[container.Settings.DefaultProvider] = blocking
	done := make(chan error, 1)
	go func() {
		_, err := gateway.StartBankAccountValidation(ctx, user)
		done <- err
	}()
	select {
	case <-blocking.started:
	case <-time.After(10 * time.Second):
		t.Fatal("identity provider request did not start")
	}
	changedIdentity := services.OnboardingIdentityInput{
		Role: "creator", LegalName: "Temitope Adeyemi", DateOfBirth: "1994-02-03", AddressLine1: "4 Allen Avenue",
		City: "Ikeja", State: "Lagos", IdType: "bvn", IdNumber: "33312345678",
	}
	if err := gateway.SavePayoutOnboardingIdentity(ctx, user, changedIdentity); err != nil {
		close(blocking.release)
		t.Fatalf("identity update was blocked by provider request: %v", err)
	}
	close(blocking.release)
	if err := <-done; !errors.Is(err, services.ErrBankValidationUnavailable) {
		t.Fatalf("stale provider response must not bind to changed identity: %v", err)
	}
}
