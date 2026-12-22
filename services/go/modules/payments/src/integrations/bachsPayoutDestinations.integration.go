package integrations

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"nantty/modules/payments/src/interfaces"
)

type BachsPayoutDestination struct {
	ID            string
	AccountID     string
	Type          string
	Currency      string
	Status        string
	AccountNumber string
	BankCode      string
	IsUsable      bool
	IsDefault     bool
}

func (provider *BachsProvider) CreatePayoutDestinationLink(ctx context.Context, accountID, returnURL, refreshURL string) (interfaces.OnboardingLink, error) {
	if !validBachsId(accountID) || returnURL == "" || refreshURL == "" {
		return interfaces.OnboardingLink{}, errors.New("bachs: a payout destination link needs the account and both return urls")
	}
	var link struct {
		Account   string  `json:"account"`
		Url       string  `json:"url"`
		ExpiresAt *string `json:"expires_at"`
	}
	body := map[string]any{"type": "payout_destination", "return_url": returnURL, "refresh_url": refreshURL}
	if err := provider.reader.send(ctx, bachsCall{
		method: http.MethodPost, path: bachsPath("accounts", accountID, "account-links"), body: body, accountId: accountID,
	}, &link); err != nil {
		return interfaces.OnboardingLink{}, err
	}
	parsed, err := url.Parse(link.Url)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil ||
		!(parsed.Hostname() == "bachs.io" || strings.HasSuffix(parsed.Hostname(), ".bachs.io")) ||
		(link.Account != "" && link.Account != accountID) {
		return interfaces.OnboardingLink{}, fmt.Errorf("%w: bachs returned an unexpected payout destination link", interfaces.ErrProviderUnavailable)
	}
	return interfaces.OnboardingLink{Url: link.Url, ExpiresAt: bachsTime(link.ExpiresAt)}, nil
}

func (provider *BachsProvider) ListPayoutDestinations(ctx context.Context, accountID, currency string) ([]BachsPayoutDestination, error) {
	if !validBachsId(accountID) || !provider.SupportsCurrency(strings.ToUpper(currency)) {
		return nil, errors.New("bachs: invalid payout destination account or currency")
	}
	destinations := []BachsPayoutDestination{}
	for offset, pageNumber := 0, 0; ; pageNumber++ {
		if pageNumber == 20 {
			return nil, fmt.Errorf("%w: bachs payout destination history exceeded the pagination limit", interfaces.ErrProviderUnavailable)
		}
		var response struct {
			Destinations []bachsDestinationBody `json:"destinations"`
			Items        []bachsDestinationBody `json:"items"`
			Total        int                    `json:"total"`
		}
		query := url.Values{"currency": {strings.ToUpper(currency)}, "limit": {"100"}, "offset": {strconv.Itoa(offset)}}
		if err := provider.reader.send(ctx, bachsCall{
			method: http.MethodGet, path: "/v1/payouts/destinations", query: query, accountId: accountID,
		}, &response); err != nil {
			return nil, err
		}
		items := response.Destinations
		if items == nil {
			items = response.Items
		}
		for _, item := range items {
			if item.AccountID != "" && item.AccountID != accountID {
				return nil, fmt.Errorf("%w: bachs returned a payout destination for another account", interfaces.ErrProviderUnavailable)
			}
			destinations = append(destinations, convertBachsPayoutDestination(item))
		}
		if response.Total > 0 && len(destinations) >= response.Total {
			return destinations, nil
		}
		if len(items) < 100 {
			if response.Total > len(destinations) {
				return nil, fmt.Errorf("%w: bachs payout destination response was incomplete", interfaces.ErrProviderUnavailable)
			}
			return destinations, nil
		}
		offset += len(items)
	}
}

func (provider *BachsProvider) ReadPayoutDestination(ctx context.Context, accountID, destinationID string) (BachsPayoutDestination, error) {
	if !validBachsId(accountID) || !validBachsId(destinationID) {
		return BachsPayoutDestination{}, errors.New("bachs: invalid payout destination account or id")
	}
	var item bachsDestinationBody
	if err := provider.reader.send(ctx, bachsCall{
		method: http.MethodGet, path: bachsPath("payouts", "destinations", destinationID), accountId: accountID,
	}, &item); err != nil {
		return BachsPayoutDestination{}, err
	}
	if item.ID != destinationID || (item.AccountID != "" && item.AccountID != accountID) {
		return BachsPayoutDestination{}, fmt.Errorf("%w: bachs returned a payout destination for another account", interfaces.ErrProviderUnavailable)
	}
	return convertBachsPayoutDestination(item), nil
}

func convertBachsPayoutDestination(item bachsDestinationBody) BachsPayoutDestination {
	destination := BachsPayoutDestination{
		ID: item.ID, AccountID: item.AccountID, Type: item.Type, Currency: item.Currency, Status: item.Status,
		IsUsable: item.IsUsable, IsDefault: item.IsDefault,
	}
	if item.AccountNumber != nil {
		destination.AccountNumber = *item.AccountNumber
	}
	if item.BankCode != nil {
		destination.BankCode = *item.BankCode
	}
	return destination
}
