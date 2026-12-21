package integrations

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"nantty/modules/payments/src/interfaces"
)

func (provider *BachsProvider) RequestPayoutIdentityCheck(ctx context.Context, request interfaces.PayoutIdentityRequest) (string, error) {
	if request.Bvn == "" {
		return "", errors.New("bachs: a payout identity check needs a BVN")
	}
	accountId, err := provider.ensureConnectedAccount(ctx, bachsAccountOwner{
		UserId: request.UserId, AccountId: request.SubjectId, Email: request.Email, FirstName: request.FirstName, LastName: request.LastName, Country: request.Country,
	})
	if err != nil {
		return "", err
	}
	var persons struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Total int `json:"total"`
	}
	if err := provider.reader.get(ctx, bachsPath("accounts", accountId, "persons"), &persons); err != nil {
		return "", err
	}
	if persons.Items == nil {
		return "", fmt.Errorf("%w: bachs returned no person list", interfaces.ErrProviderUnavailable)
	}
	if (len(persons.Items) > 0 || persons.Total > 0) && !request.RetryExisting {
		return "", fmt.Errorf("%w: bachs cannot confirm or reverify an existing person's BVN", interfaces.ErrCapabilityNotSupported)
	}
	person := map[string]any{
		"first_name": request.FirstName, "last_name": request.LastName, "bvn": request.Bvn, "nationality": firstNonEmptyString(strings.ToUpper(request.Country), "NG"),
		"relationship": map[string]any{"representative": true, "owner": true},
	}
	if request.Email != "" {
		person["email"] = request.Email
	}
	idempotencyKey := request.IdempotencyKey
	if idempotencyKey == "" {
		idempotencyKey = "person:" + accountId
	}
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: bachsPath("accounts", accountId, "persons"), body: person, idempotencyKey: idempotencyKey}, nil); err != nil {
		return "", err
	}
	return accountId, nil
}
