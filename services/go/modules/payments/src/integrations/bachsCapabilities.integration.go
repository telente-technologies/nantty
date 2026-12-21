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
			} `json:"relationship"`
			Verification struct {
				Status string `json:"status"`
			} `json:"verification"`
		} `json:"items"`
	}
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: bachsPath("accounts", accountID, "persons"), accountId: accountID}, &people); err != nil {
		return false, err
	}

	for _, person := range people.Items {
		if validBachsId(person.ID) && person.Relationship.Representative && person.Verification.Status == "verified" {
			return true, nil
		}
	}
	return false, nil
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
	if account.ID != accountID || (account.IsActive != nil && !*account.IsActive) || account.Capabilities[capability].Status != "active" {
		return fmt.Errorf("%w: bachs connected account %s capability is not confirmed active", interfaces.ErrProviderUnavailable, capability)
	}
	return nil
}
