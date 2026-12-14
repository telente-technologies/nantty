package integrations

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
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

func (provider *BachsProvider) postTransfer(ctx context.Context, sourceAccount, destination, reference, leg, operationType string, final bool, currency string, amountMinor, feeMinor int64, observer interfaces.MoneyLegObserver) (bachsTransferBody, error) {
	amount, err := bachsDecimal(amountMinor, currency)
	if err != nil {
		return bachsTransferBody{}, bachsRefusal("INVALID_TRANSFER", err.Error())
	}
	platform, err := provider.bachsPlatformAccount(ctx)
	if err != nil {
		return bachsTransferBody{}, err
	}
	expectedSource, expectedDestination := sourceAccount, destination
	if expectedSource == "" {
		expectedSource = platform
	}
	if expectedDestination == "self" {
		expectedDestination = platform
	}
	body := map[string]any{"destination": destination, "amount": amount, "currency": currency, "transfer_group": reference, "metadata": map[string]string{"reference": reference, "leg": leg, "final": strconv.FormatBool(final)}}
	intent := interfaces.ProviderMoneyLeg{
		OperationType: operationType, OperationReference: reference, Provider: BachsProviderName, Leg: leg,
		IdempotencyKey: reference + ":" + leg, SourceRef: expectedSource, DestinationRef: expectedDestination,
		AmountMinor: amountMinor, FeeMinor: feeMinor, Currency: currency,
	}
	if sourceAccount == "" {
		intent.SourceRef = "platform"
	}
	if destination == "self" {
		intent.DestinationRef = "platform"
	}
	if observer != nil {
		if err := observer.BeforeMoneyLeg(ctx, intent); err != nil {
			return bachsTransferBody{}, err
		}
	}
	var transfer bachsTransferBody
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: "/v1/transfers", body: body, idempotencyKey: reference + ":" + leg, accountId: sourceAccount}, &transfer); err != nil {
		if observer != nil && isDefinitiveBachsRejection(err) {
			_ = observer.AfterMoneyLeg(ctx, intent, "", "failed", err.Error())
		}
		return bachsTransferBody{}, err
	}
	actualAmount, err := bachsAmount(transfer.Amount, currency)
	if err != nil || !validBachsId(transfer.ID) || transfer.Source != expectedSource || transfer.Destination != expectedDestination ||
		transfer.Currency != currency || actualAmount != amountMinor || transfer.TransferGroup == nil || *transfer.TransferGroup != reference ||
		transfer.Metadata["reference"] != reference || transfer.Metadata["leg"] != leg || transfer.Metadata["final"] != strconv.FormatBool(final) {
		return bachsTransferBody{}, fmt.Errorf("%w: bachs returned a transfer that does not match the request", interfaces.ErrProviderUnavailable)
	}
	if observer != nil {
		if err := observer.AfterMoneyLeg(ctx, intent, transfer.ID, transfer.Status, ""); err != nil {
			return bachsTransferBody{}, err
		}
	}
	return transfer, nil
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

func (provider *BachsProvider) bachsPlatformAccount(ctx context.Context) (string, error) {
	var balance struct {
		AccountID string `json:"account_id"`
	}
	if err := provider.reader.get(ctx, "/v1/balances", &balance); err != nil {
		return "", err
	}
	if !validBachsId(balance.AccountID) {
		return "", fmt.Errorf("%w: invalid bachs platform account", interfaces.ErrProviderUnavailable)
	}
	return balance.AccountID, nil
}

func (provider *BachsProvider) collectFromAccount(ctx context.Context, accountRef, reference, operationType string, final bool, currency string, amountMinor int64, observer interfaces.MoneyLegObserver) (bachsTransferBody, error) {
	platform, err := provider.bachsPlatformAccount(ctx)
	if err != nil {
		return bachsTransferBody{}, err
	}
	if platform == accountRef {
		return bachsTransferBody{}, fmt.Errorf("%w: invalid bachs platform account", interfaces.ErrProviderUnavailable)
	}
	transfer, found, err := provider.findTransferLeg(ctx, accountRef, reference, "collect")
	if err != nil {
		return bachsTransferBody{}, err
	}
	if !found {
		transfer, err = provider.postTransfer(ctx, accountRef, "self", reference, "collect", operationType, final, currency, amountMinor, 0, observer)
		if err != nil {
			return bachsTransferBody{}, err
		}
	}
	if !validBachsId(transfer.ID) {
		return bachsTransferBody{}, fmt.Errorf("%w: invalid bachs collection id", interfaces.ErrProviderUnavailable)
	}
	transfer, err = provider.readCollection(ctx, transfer.ID, accountRef, platform, reference, final, currency, amountMinor)
	if err != nil {
		return bachsTransferBody{}, err
	}
	if found && observer != nil {
		intent := interfaces.ProviderMoneyLeg{
			OperationType: operationType, OperationReference: reference, Provider: BachsProviderName, Leg: "collect",
			IdempotencyKey: reference + ":collect", SourceRef: accountRef, DestinationRef: "platform",
			AmountMinor: amountMinor, Currency: currency,
		}
		if err := observer.AfterMoneyLeg(ctx, intent, transfer.ID, transfer.Status, ""); err != nil {
			return bachsTransferBody{}, err
		}
	}
	return transfer, nil
}

func (provider *BachsProvider) readCollection(ctx context.Context, id, accountRef, platform, reference string, final bool, currency string, amountMinor int64) (bachsTransferBody, error) {
	var transfer bachsTransferBody
	if err := provider.reader.get(ctx, bachsPath("transfers", id), &transfer); err != nil {
		return bachsTransferBody{}, err
	}
	amount, err := bachsAmount(transfer.Amount, currency)
	if err != nil || transfer.ID != id || transfer.Source != accountRef || transfer.Destination != platform ||
		transfer.Currency != currency || amount != amountMinor || transfer.TransferGroup == nil || *transfer.TransferGroup != reference ||
		transfer.Metadata["reference"] != reference || transfer.Metadata["leg"] != "collect" || transfer.Metadata["final"] != strconv.FormatBool(final) {
		return bachsTransferBody{}, fmt.Errorf("%w: bachs collection does not match the request", interfaces.ErrProviderUnavailable)
	}
	return transfer, nil
}

func (provider *BachsProvider) MoveBetweenWallets(ctx context.Context, move interfaces.WalletMove) (interfaces.TransferResult, error) {
	currency := strings.ToUpper(move.Currency)
	if move.Reference == "" || move.AmountMinor <= 0 || (move.FromAccountRef == "" && !move.FromPlatformBalance) || (move.FromPlatformBalance && move.ToPlatformBalance) ||
		(!move.ToPlatformBalance && !validBachsId(move.ToBarterId)) || (!move.FromPlatformBalance && !validBachsId(move.FromAccountRef)) {
		return interfaces.TransferResult{}, bachsRefusal("INVALID_TRANSFER", "a wallet move needs a source, a destination, a reference and a positive amount")
	}
	if !provider.SupportsCurrency(currency) {
		return interfaces.TransferResult{}, interfaces.ErrCurrencyNotSupported
	}
	operationType := move.OperationType
	if operationType == "" {
		operationType = "movement"
	}
	if !move.FromPlatformBalance {
		collected, err := provider.collectFromAccount(ctx, move.FromAccountRef, move.Reference, operationType, move.ToPlatformBalance, currency, move.AmountMinor, move.LegObserver)
		if err != nil {
			return interfaces.TransferResult{}, err
		}
		if !strings.EqualFold(collected.Status, "paid") {
			if strings.EqualFold(collected.Status, "failed") || strings.EqualFold(collected.Status, "rejected") {
				return interfaces.TransferResult{ProviderTransferId: collected.ID, Outcome: interfaces.OutcomeFailed, FailureReason: "collection failed"}, nil
			}
			return interfaces.TransferResult{Outcome: interfaces.OutcomePending}, nil
		}
		if move.ToPlatformBalance {
			return interfaces.TransferResult{ProviderTransferId: collected.ID, Outcome: interfaces.OutcomePending}, nil
		}
	}
	leg := move.Leg
	if leg == "" {
		leg = "deliver"
	}
	platform, err := provider.bachsPlatformAccount(ctx)
	if err != nil {
		return interfaces.TransferResult{}, err
	}
	destination := move.ToBarterId
	if destination == "self" {
		destination = platform
	}
	transfer, found, err := provider.findTransferLeg(ctx, "", move.Reference, leg)
	if err != nil {
		return interfaces.TransferResult{}, err
	}
	if found {
		transfer, _, err = provider.verifyMoneyLeg(ctx, "", platform, destination, move.Reference, leg, currency, true, move.AmountMinor)
		if err != nil {
			return interfaces.TransferResult{}, err
		}
		if move.LegObserver != nil {
			intent := interfaces.ProviderMoneyLeg{
				OperationType: operationType, OperationReference: move.Reference, Provider: BachsProviderName, Leg: leg,
				IdempotencyKey: move.Reference + ":" + leg, SourceRef: "platform", DestinationRef: destination,
				AmountMinor: move.AmountMinor, FeeMinor: move.FeeMinor, Currency: currency,
			}
			if err := move.LegObserver.AfterMoneyLeg(ctx, intent, transfer.ID, transfer.Status, ""); err != nil {
				return interfaces.TransferResult{}, err
			}
		}
	} else {
		transfer, err = provider.postTransfer(ctx, "", move.ToBarterId, move.Reference, leg, operationType, true, currency, move.AmountMinor, move.FeeMinor, move.LegObserver)
	}
	if err != nil {
		return interfaces.TransferResult{}, err
	}
	result := interfaces.TransferResult{ProviderTransferId: transfer.ID, Outcome: interfaces.OutcomePending}
	if strings.EqualFold(transfer.Status, "paid") {
		result.Outcome = interfaces.OutcomeSucceeded
	} else if strings.EqualFold(transfer.Status, "failed") || strings.EqualFold(transfer.Status, "rejected") {
		result.Outcome, result.FailureReason = interfaces.OutcomeFailed, "transfer failed"
	}
	return result, nil
}

func isDefinitiveBachsRejection(err error) bool {
	var requestError *ProviderRequestError
	return errors.As(err, &requestError) && requestError.IsDefinitiveRejection()
}

func (provider *BachsProvider) verifyTransferGroup(ctx context.Context, reference string) (interfaces.TransferResult, bool, error) {
	transfers, err := provider.listTransfers(ctx, "", provider.clock().Add(-30*24*time.Hour))
	if err != nil {
		return interfaces.TransferResult{}, false, err
	}
	var final *bachsTransferBody
	for index := range transfers {
		if bachsTransferReference(transfers[index]) == reference && transfers[index].Metadata["final"] == "true" {
			final = &transfers[index]
		}
	}
	if final == nil {
		return interfaces.TransferResult{}, false, nil
	}
	result := interfaces.TransferResult{ProviderTransferId: final.ID, Outcome: interfaces.OutcomePending}
	if strings.EqualFold(final.Status, "paid") {
		result.Outcome = interfaces.OutcomeSucceeded
	}
	return result, true, nil
}
