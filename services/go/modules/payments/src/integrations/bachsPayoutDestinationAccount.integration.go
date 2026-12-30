package integrations

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"nantty/modules/payments/src/interfaces"
)

type BachsPayoutAccountOwner struct {
	UserID         string
	AccountID      string
	IdempotencyKey string
	Email          string
	FirstName      string
	LastName       string
	DateOfBirth    string
	Country        string
	AddressLine1   string
	City           string
	State          string
}

func (provider *BachsProvider) EnsurePayoutDestinationAccount(ctx context.Context, owner BachsPayoutAccountOwner) (string, error) {
	if owner.UserID == "" || owner.IdempotencyKey == "" || owner.Email == "" || owner.FirstName == "" || owner.LastName == "" ||
		owner.DateOfBirth == "" || owner.Country == "" || owner.AddressLine1 == "" || owner.City == "" || owner.State == "" {
		return "", errors.New("bachs: connected payout account owner details are incomplete")
	}
	country := strings.ToUpper(strings.TrimSpace(owner.Country))
	if !countryCodePattern.MatchString(country) {
		return "", errors.New("bachs: connected payout account needs a valid country")
	}
	accountID := owner.AccountID
	if accountID == "" {
		body := map[string]any{
			"contact_email": owner.Email, "country": country, "entity_type": "individual", "dashboard": "none",
			"first_name": truncate(owner.FirstName, 100), "last_name": truncate(owner.LastName, 100),
			"capabilities":     map[string]any{"payouts": map[string]any{"requested": true, "international": true}, "platform_transfers": map[string]any{"requested": true}},
			"responsibilities": map[string]any{"fees": map[string]string{"collector": "platform"}, "losses": map[string]string{"collector": "platform"}},
		}
		var account bachsAccountBody
		if err := provider.reader.send(ctx, bachsCall{
			method: http.MethodPost, path: "/v1/accounts", body: body, idempotencyKey: owner.IdempotencyKey,
		}, &account); err != nil {
			return "", err
		}
		accountID = account.ID
		if !validBachsId(accountID) {
			return "", fmt.Errorf("%w: bachs returned a connected payout account without an id", interfaces.ErrProviderUnavailable)
		}
	} else {
		if !validBachsId(accountID) {
			return "", errors.New("bachs: invalid connected payout account id")
		}
		body := map[string]any{"capabilities": map[string]any{"payouts": map[string]any{"requested": true, "international": true}, "platform_transfers": map[string]any{"requested": true}}}
		var updated bachsAccountBody
		if err := provider.reader.send(ctx, bachsCall{
			method: http.MethodPost, path: bachsPath("accounts", accountID), body: body,
			idempotencyKey: "payout-international:" + accountID,
		}, &updated); err != nil {
			return "", err
		}
		if updated.ID != accountID {
			return "", fmt.Errorf("%w: bachs returned a different connected payout account", interfaces.ErrProviderUnavailable)
		}
	}
	if err := provider.ensurePayoutAccountOwner(ctx, accountID, owner, country); err != nil {
		return "", err
	}
	var account struct {
		ID           string `json:"id"`
		Country      string `json:"country"`
		Capabilities struct {
			Payouts struct {
				International bool `json:"international"`
			} `json:"payouts"`
		} `json:"capabilities"`
	}
	if err := provider.reader.get(ctx, bachsPath("accounts", accountID), &account); err != nil {
		return "", err
	}
	if account.ID != accountID || !strings.EqualFold(account.Country, country) || !account.Capabilities.Payouts.International {
		return "", fmt.Errorf("%w: bachs connected payout account does not match the saved owner or currency capability", interfaces.ErrProviderUnavailable)
	}
	verification, err := provider.ReadAccountVerification(ctx, accountID)
	if err != nil {
		return "", err
	}
	if verification.Status != interfaces.AccountVerificationVerified || !verification.PayoutsEnabled {
		return "", fmt.Errorf("%w: bachs connected payout account is not verified for payouts", interfaces.ErrProviderUnavailable)
	}
	return accountID, nil
}

func (provider *BachsProvider) ensurePayoutAccountOwner(ctx context.Context, accountID string, owner BachsPayoutAccountOwner, country string) error {
	var people struct {
		Items []struct {
			ID          string `json:"id"`
			FirstName   string `json:"first_name"`
			LastName    string `json:"last_name"`
			DateOfBirth string `json:"dob"`
		} `json:"items"`
	}
	if err := provider.reader.send(ctx, bachsCall{
		method: http.MethodGet, path: bachsPath("accounts", accountID, "persons"), accountId: accountID,
	}, &people); err != nil {
		return err
	}
	body := map[string]any{
		"first_name": truncate(owner.FirstName, 100), "last_name": truncate(owner.LastName, 100), "email": owner.Email, "nationality": country,
		"dob":          owner.DateOfBirth,
		"address":      map[string]string{"line1": truncate(owner.AddressLine1, 200), "city": truncate(owner.City, 80), "state": truncate(owner.State, 80), "country": country},
		"relationship": map[string]bool{"representative": true, "owner": true},
	}
	if len(people.Items) == 0 {
		return provider.reader.send(ctx, bachsCall{
			method: http.MethodPost, path: bachsPath("accounts", accountID, "persons"), body: body, accountId: accountID,
			idempotencyKey: "payout-destination-person:" + accountID,
		}, nil)
	}
	person := people.Items[0]
	if len(people.Items) != 1 || person.ID == "" ||
		!strings.EqualFold(strings.TrimSpace(person.FirstName+" "+person.LastName), strings.TrimSpace(owner.FirstName+" "+owner.LastName)) ||
		(person.DateOfBirth != "" && person.DateOfBirth != owner.DateOfBirth) {
		return fmt.Errorf("%w: bachs connected payout account owner does not match the verified seller", interfaces.ErrProviderUnavailable)
	}
	return provider.reader.send(ctx, bachsCall{
		method: http.MethodPost, path: bachsPath("accounts", accountID, "persons", person.ID), body: body, accountId: accountID,
		idempotencyKey: "payout-destination-person-update:" + person.ID,
	}, nil)
}
