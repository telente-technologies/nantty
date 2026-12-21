package integrations

import (
	"context"
	"net/http"
)

func (provider *BachsProvider) hasVerifiedAccountOwner(ctx context.Context, accountID string) (bool, error) {
	var people struct {
		Items []struct {
			ID string `json:"id"`
			Relationship struct {
				Representative bool `json:"representative"`
				Owner bool `json:"owner"`
			} `json:"relationship"`
			Verification struct {
				Status string `json:"status"`
			} `json:"verification"`
		} `json:"items"`
		Total int `json:"total"`
		Pagination struct {
			HasMore bool `json:"has_more"`
		} `json:"pagination"`
	}
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: bachsPath("accounts", accountID, "persons"), accountId: accountID}, &people); err != nil {
		return false, err
	}
	if len(people.Items) != 1 || people.Total > 1 || people.Pagination.HasMore {
		return false, nil
	}
	person := people.Items[0]
	return validBachsId(person.ID) && person.Relationship.Owner && person.Relationship.Representative &&
		person.Verification.Status == "verified", nil
}
