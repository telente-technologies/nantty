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

func (provider *BachsProvider) findTransferLeg(ctx context.Context, accountRef, reference, leg string) (bachsTransferBody, bool, error) {
	// Scan incrementally so older accounts do not hit a fixed lifetime page limit.
	// Bound the request duration and fail closed if the provider cannot finish.
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var match bachsTransferBody
	found := false
	lastPageEnd := ""
	for offset := 0; ; offset += 100 {
		query := url.Values{"limit": {"100"}, "offset": {strconv.Itoa(offset)}}
		if accountRef != "" {
			query.Set("connected_account_id", accountRef)
		}
		var page struct {
			Items []bachsTransferBody `json:"items"`
			Pagination struct {
				HasMore bool `json:"has_more"`
			} `json:"pagination"`
		}
		if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: "/v1/transfers", query: query}, &page); err != nil {
			return bachsTransferBody{}, false, err
		}
		for _, transfer := range page.Items {
			if bachsTransferReference(transfer) == reference && transfer.Metadata["leg"] == leg {
				if found {
					return bachsTransferBody{}, false, fmt.Errorf("%w: multiple bachs transfer legs share a reference", interfaces.ErrProviderUnavailable)
				}
				match, found = transfer, true
			}
		}
		if !page.Pagination.HasMore {
			return match, found, nil
		}
		if len(page.Items) == 0 || page.Items[len(page.Items)-1].ID == "" || page.Items[len(page.Items)-1].ID == lastPageEnd {
			return bachsTransferBody{}, false, fmt.Errorf("%w: bachs transfer pagination did not advance", interfaces.ErrProviderUnavailable)
		}
		lastPageEnd = page.Items[len(page.Items)-1].ID
	}
}

// listTransfers serves the bounded recent transfer-group reconciliation path.
func (provider *BachsProvider) listTransfers(ctx context.Context, accountRef string, since time.Time) ([]bachsTransferBody, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var transfers []bachsTransferBody
	lastPageEnd := ""
	for offset := 0; ; offset += 100 {
		query := url.Values{"limit": {"100"}, "offset": {strconv.Itoa(offset)}}
		if accountRef != "" {
			query.Set("connected_account_id", accountRef)
		}
		var page struct {
			Items []bachsTransferBody `json:"items"`
			Pagination struct {
				HasMore bool `json:"has_more"`
			} `json:"pagination"`
		}
		if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: "/v1/transfers", query: query}, &page); err != nil {
			return nil, err
		}
		for _, transfer := range page.Items {
			created := bachsTime(transfer.CreatedAt)
			if created == nil || !created.Before(since) {
				transfers = append(transfers, transfer)
			}
		}
		if !page.Pagination.HasMore {
			return transfers, nil
		}
		if len(page.Items) == 0 || page.Items[len(page.Items)-1].ID == "" || page.Items[len(page.Items)-1].ID == lastPageEnd {
			return nil, fmt.Errorf("%w: bachs transfer pagination did not advance", interfaces.ErrProviderUnavailable)
		}
		lastPageEnd = page.Items[len(page.Items)-1].ID
	}
}
