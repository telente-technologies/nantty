package integrations

import (
	"context"
	"net/http"
)

type bachsAccountPerson struct {
	ID           string `json:"id"`
	Relationship struct {
		Representative bool `json:"representative"`
		Owner          bool `json:"owner"`
	} `json:"relationship"`
	Verification struct {
		Status string `json:"status"`
	} `json:"verification"`
}

func (provider *BachsProvider) accountOwner(ctx context.Context, accountID string) (bachsAccountPerson, bool, error) {
	var people struct {
		Items      []bachsAccountPerson `json:"items"`
		Total      int                  `json:"total"`
		Pagination struct {
			HasMore bool `json:"has_more"`
		} `json:"pagination"`
	}
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: bachsPath("accounts", accountID, "persons"), accountId: accountID}, &people); err != nil {
		return bachsAccountPerson{}, false, err
	}
	if len(people.Items) != 1 || people.Total > 1 || people.Pagination.HasMore {
		return bachsAccountPerson{}, false, nil
	}
	person := people.Items[0]
	return person, validBachsId(person.ID) && person.Relationship.Owner && person.Relationship.Representative, nil
}

func (provider *BachsProvider) hasVerifiedAccountOwner(ctx context.Context, accountID string) (bool, error) {
	person, found, err := provider.accountOwner(ctx, accountID)
	return found && person.Verification.Status == "verified", err
}
