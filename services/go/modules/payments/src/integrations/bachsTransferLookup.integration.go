package integrations

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"nantty/modules/payments/src/interfaces"
)

type bachsTransferBody struct {
	ID            string            `json:"id"`
	Source        string            `json:"source"`
	Destination   string            `json:"destination"`
	Amount        string            `json:"amount"`
	Currency      string            `json:"currency"`
	Status        string            `json:"status"`
	TransferGroup *string           `json:"transfer_group"`
	Metadata      map[string]string `json:"metadata"`
	CreatedAt     *string           `json:"created_at"`
}

func bachsTransferReference(transfer bachsTransferBody) string {
	if transfer.TransferGroup != nil && *transfer.TransferGroup != "" {
		return *transfer.TransferGroup
	}
	return firstNonEmptyString(transfer.Metadata["reference"], transfer.ID)
}

func (provider *BachsProvider) listTransfers(ctx context.Context, accountRef string, since time.Time) ([]bachsTransferBody, error) {
	var transfers []bachsTransferBody
	for offset, pages := 0, 0; ; offset, pages = offset+100, pages+1 {
		if pages == 20 {
			return nil, errors.Join(interfaces.ErrProviderUnavailable, errors.New("bachs transfer history exceeded the pagination limit"))
		}
		query := url.Values{"limit": {"100"}, "offset": {strconv.Itoa(offset)}}
		if accountRef != "" {
			query.Set("connected_account_id", accountRef)
		}
		var page struct {
			Items      []bachsTransferBody `json:"items"`
			Pagination struct {
				HasMore bool `json:"has_more"`
			} `json:"pagination"`
		}
		if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: "/v1/transfers", query: query}, &page); err != nil {
			return nil, err
		}
		reachedStart := false
		for _, transfer := range page.Items {
			if created := bachsTime(transfer.CreatedAt); created != nil && created.Before(since) {
				reachedStart = true
				continue
			}
			transfers = append(transfers, transfer)
		}
		if reachedStart || !page.Pagination.HasMore || len(page.Items) == 0 {
			return transfers, nil
		}
	}
}

func (provider *BachsProvider) findTransferLeg(ctx context.Context, accountRef, reference, leg string) (bachsTransferBody, bool, error) {
	transfers, err := provider.listTransfers(ctx, accountRef, time.Time{})
	if err != nil {
		return bachsTransferBody{}, false, err
	}
	var match bachsTransferBody
	found := false
	for _, transfer := range transfers {
		if bachsTransferReference(transfer) == reference && transfer.Metadata["leg"] == leg {
			if found {
				return bachsTransferBody{}, false, fmt.Errorf("%w: multiple bachs transfer legs share a reference", interfaces.ErrProviderUnavailable)
			}
			match, found = transfer, true
		}
	}
	return match, found, nil
}
