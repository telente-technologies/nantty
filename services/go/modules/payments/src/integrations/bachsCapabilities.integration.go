package integrations

import (
	"context"
	"fmt"
	"net/http"

	"nantty/modules/payments/src/interfaces"
)

type bachsCapability struct {
	Status string `json:"status"`
}

func (provider *BachsProvider) hasVerifiedAccountPerson(ctx context.Context, accountID string) (bool, error) {
	var people struct {
		Items []struct {
			ID           string `json:"id"`
			Relationship struct {
				Representative bool `json:"representative"`
				Owner          bool `json:"owner"`
			} `json:"relationship"`
			Verification struct {
				Status string `json:"status"`
			} `json:"verification"`
		} `json:"items"`
		Total int `json:"total"`
	}
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: bachsPath("accounts", accountID, "persons"), accountId: accountID}, &people); err != nil {
		return false, err
	}

	// Individual payout accounts must have one verified owner representative.
	// Multiple people make the identity being verified ambiguous.
	if len(people.Items) != 1 || people.Total > 1 {
		return false, nil
	}
	person := people.Items[0]
	return validBachsId(person.ID) && person.Relationship.Representative &&
		person.Relationship.Owner && person.Verification.Status == "verified", nil
}

func (provider *BachsProvider) requireTransferCapability(ctx context.Context, source, destination string) error {
	if source != "" {
		return provider.requireAccountCapability(ctx, source, "platform_transfers")
	}
	return provider.requireAccountCapability(ctx, destination, "platform_transfers")
}

func (provider *BachsProvider) requireAccountCapability(ctx context.Context, accountID, capability string) error {
	if !validBachsId(accountID) {
		return fmt.Errorf("%w: invalid bachs connected account", interfaces.ErrProviderUnavailable)
	}
	var account bachsAccountBody
	if err := provider.reader.get(ctx, bachsPath("accounts", accountID), &account); err != nil {
		return fmt.Errorf("%w: cannot confirm bachs account capability: %v", interfaces.ErrProviderUnavailable, err)
	}
	if account.ID != accountID || (account.IsActive != nil && !*account.IsActive) {
		return fmt.Errorf("%w: bachs connected account is inactive or mismatched", interfaces.ErrProviderUnavailable)
	}
	current, currentCapabilityFound := account.Capabilities[capability]
	if capability == "platform_transfers" && !currentCapabilityFound {
		current, currentCapabilityFound = account.Capabilities["transfers"]
	}
	if !currentCapabilityFound || current.Status != "active" {
		return fmt.Errorf("%w: bachs connected account %s is not active in account state", interfaces.ErrProviderUnavailable, capability)
	}
	// The capabilities endpoint still returns legacy names during the Connect migration.
	var capabilities struct {
		Items []struct {
			Name   string `json:"name"`
			Status string `json:"status"`
		} `json:"items"`
	}
	if err := provider.reader.get(ctx, bachsPath("accounts", accountID, "capabilities"), &capabilities); err != nil {
		return fmt.Errorf("%w: cannot confirm bachs account capability: %v", interfaces.ErrProviderUnavailable, err)
	}
	found := false
	for _, item := range capabilities.Items {
		if item.Name != capability && !(capability == "platform_transfers" && item.Name == "transfers") {
			continue
		}
		if found || item.Status != "active" {
			return fmt.Errorf("%w: bachs connected account %s capability is not confirmed active", interfaces.ErrProviderUnavailable, capability)
		}
		found = true
	}
	if !found {
		return fmt.Errorf("%w: bachs connected account %s capability is missing", interfaces.ErrProviderUnavailable, capability)
	}
	return nil
}
