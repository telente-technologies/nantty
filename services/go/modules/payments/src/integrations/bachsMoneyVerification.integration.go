package integrations

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"nantty/modules/payments/src/interfaces"
)

func (provider *BachsProvider) verifyMoneyLeg(ctx context.Context, account, source, destination, reference, leg, currency string, final bool, amountMinor int64, providerID string) (bachsTransferBody, bool, error) {
	if providerID == "" {
		listed, found, err := provider.findTransferLeg(ctx, account, reference, leg)
		if err != nil || !found {
			return bachsTransferBody{}, false, err
		}
		providerID = listed.ID
	}
	if !validBachsId(providerID) {
		return bachsTransferBody{}, false, fmt.Errorf("%w: invalid bachs transfer id", interfaces.ErrProviderUnavailable)
	}
	var transfer bachsTransferBody
	if err := provider.reader.get(ctx, bachsPath("transfers", providerID), &transfer); err != nil {
		return bachsTransferBody{}, false, err
	}
	amount, err := bachsAmount(transfer.Amount, currency)
	if err != nil || transfer.ID != providerID || transfer.Source != source || transfer.Destination != destination ||
		transfer.Currency != currency || amount != amountMinor || transfer.TransferGroup == nil || *transfer.TransferGroup != reference ||
		transfer.Metadata["reference"] != reference || transfer.Metadata["leg"] != leg || transfer.Metadata["final"] != strconv.FormatBool(final) {
		return bachsTransferBody{}, false, fmt.Errorf("%w: bachs transfer does not match the saved movement", interfaces.ErrProviderUnavailable)
	}
	return transfer, strings.EqualFold(transfer.Status, "paid"), nil
}

func (provider *BachsProvider) VerifyBachsMovement(ctx context.Context, move interfaces.WalletMove) (interfaces.TransferResult, error) {
	pending := interfaces.TransferResult{Outcome: interfaces.OutcomePending}
	platform, err := provider.bachsPlatformAccount(ctx)
	if err != nil {
		return pending, err
	}
	operationType := move.OperationType
	if operationType == "" {
		operationType = "movement"
	}
	currency := strings.ToUpper(move.Currency)
	if !move.FromPlatformBalance {
		intent := interfaces.ProviderMoneyLeg{
			OperationType: operationType, OperationReference: move.Reference, Provider: BachsProviderName, Leg: "collect",
			IdempotencyKey: move.Reference + ":collect", SourceRef: move.FromAccountRef, DestinationRef: "platform",
			AmountMinor: move.AmountMinor, Currency: currency,
		}
		providerID, err := bachsSavedMoneyLegID(ctx, move.LegObserver, intent)
		if err != nil {
			return pending, err
		}
		collection, paid, err := provider.verifyMoneyLeg(ctx, move.FromAccountRef, move.FromAccountRef, platform, move.Reference, "collect", currency, move.ToPlatformBalance, move.AmountMinor, providerID)
		if err != nil {
			return pending, err
		}
		if collection.ID != "" && move.LegObserver != nil {
			if err := move.LegObserver.AfterMoneyLeg(ctx, intent, collection.ID, collection.Status, ""); err != nil {
				return pending, err
			}
		}
		if !paid {
			if strings.EqualFold(collection.Status, "failed") || strings.EqualFold(collection.Status, "rejected") {
				return interfaces.TransferResult{ProviderTransferId: collection.ID, Outcome: interfaces.OutcomeFailed, FailureReason: "collection failed"}, nil
			}
			return interfaces.TransferResult{ProviderTransferId: collection.ID, Outcome: interfaces.OutcomePending}, nil
		}
		if move.ToPlatformBalance {
			return interfaces.TransferResult{ProviderTransferId: collection.ID, Outcome: interfaces.OutcomeSucceeded}, nil
		}
	}
	leg := move.Leg
	if leg == "" {
		leg = "deliver"
	}
	destination := move.ToBarterId
	if leg == "compensate" {
		destination = move.FromAccountRef
	}
	intent := interfaces.ProviderMoneyLeg{
		OperationType: operationType, OperationReference: move.Reference, Provider: BachsProviderName, Leg: leg,
		IdempotencyKey: move.Reference + ":" + leg, SourceRef: "platform", DestinationRef: destination,
		AmountMinor: move.AmountMinor, FeeMinor: move.FeeMinor, Currency: currency,
	}
	providerID, err := bachsSavedMoneyLegID(ctx, move.LegObserver, intent)
	if err != nil {
		return pending, err
	}
	delivery, paid, err := provider.verifyMoneyLeg(ctx, destination, platform, destination, move.Reference, leg, currency, true, move.AmountMinor, providerID)
	if err != nil {
		return pending, err
	}
	if delivery.ID != "" && move.LegObserver != nil {
		if err := move.LegObserver.AfterMoneyLeg(ctx, intent, delivery.ID, delivery.Status, ""); err != nil {
			return pending, err
		}
	}
	if !paid {
		if strings.EqualFold(delivery.Status, "failed") || strings.EqualFold(delivery.Status, "rejected") {
			return interfaces.TransferResult{ProviderTransferId: delivery.ID, Outcome: interfaces.OutcomeFailed, FailureReason: "transfer failed"}, nil
		}
		return interfaces.TransferResult{ProviderTransferId: delivery.ID, Outcome: interfaces.OutcomePending}, nil
	}
	return interfaces.TransferResult{ProviderTransferId: delivery.ID, Outcome: interfaces.OutcomeSucceeded}, nil
}

func (provider *BachsProvider) VerifyBachsPayout(ctx context.Context, request interfaces.TransferRequest) (interfaces.TransferResult, error) {
	pending := interfaces.TransferResult{Outcome: interfaces.OutcomePending}
	currency := strings.ToUpper(request.Currency)
	if request.AmountMinor <= 0 || request.FeeMinor < 0 || request.AmountMinor > math.MaxInt64-request.FeeMinor || request.BranchCode != "" {
		return pending, fmt.Errorf("%w: invalid saved payout context", interfaces.ErrProviderUnavailable)
	}
	if request.SourceWalletRef != "" {
		platform, err := provider.bachsPlatformAccount(ctx)
		if err != nil {
			return pending, err
		}
		intent := interfaces.ProviderMoneyLeg{
			OperationType: "payout", OperationReference: request.Reference, Provider: BachsProviderName, Leg: "collect",
			IdempotencyKey: request.Reference + ":collect", SourceRef: request.SourceWalletRef, DestinationRef: "platform",
			AmountMinor: request.AmountMinor + request.FeeMinor, Currency: currency,
		}
		providerID, err := bachsSavedMoneyLegID(ctx, request.LegObserver, intent)
		if err != nil {
			return pending, err
		}
		collection, paid, err := provider.verifyMoneyLeg(ctx, request.SourceWalletRef, request.SourceWalletRef, platform, request.Reference, "collect", currency, false, request.AmountMinor+request.FeeMinor, providerID)
		if err != nil {
			return pending, err
		}
		if collection.ID != "" && request.LegObserver != nil {
			if err := request.LegObserver.AfterMoneyLeg(ctx, intent, collection.ID, collection.Status, ""); err != nil {
				return pending, err
			}
		}
		if !paid {
			if strings.EqualFold(collection.Status, "failed") || strings.EqualFold(collection.Status, "rejected") {
				return interfaces.TransferResult{ProviderTransferId: collection.ID, Outcome: interfaces.OutcomeFailed, FailureReason: "collection failed"}, nil
			}
			return pending, nil
		}
	}
	source := "platform"
	if request.ConnectedAccountID != "" {
		source = request.ConnectedAccountID
	}
	intent := interfaces.ProviderMoneyLeg{
		OperationType: "payout", OperationReference: request.Reference, Provider: BachsProviderName, Leg: "payout",
		IdempotencyKey: request.Reference, SourceRef: source, DestinationRef: request.RecipientCode,
		AmountMinor: request.AmountMinor, FeeMinor: request.FeeMinor, Currency: currency,
	}
	payoutID, err := bachsSavedMoneyLegID(ctx, request.LegObserver, intent)
	if err != nil {
		return pending, err
	}
	if payoutID == "" {
		var page struct {
			Items []bachsPayoutBody `json:"items"`
		}
		if err := provider.reader.send(ctx, bachsCall{
			method: http.MethodGet, path: "/v1/payouts", query: url.Values{"reference": {request.Reference}, "limit": {"10"}},
			accountId: request.ConnectedAccountID,
		}, &page); err != nil {
			return pending, err
		}
		for index := range page.Items {
			item := &page.Items[index]
			if item.Reference != nil && *item.Reference == request.Reference {
				if payoutID != "" {
					return pending, fmt.Errorf("%w: multiple bachs payouts share a reference", interfaces.ErrProviderUnavailable)
				}
				payoutID = item.ID
			}
		}
	}
	if payoutID == "" {
		return pending, nil
	}
	if !validBachsId(payoutID) {
		return pending, fmt.Errorf("%w: invalid bachs payout id", interfaces.ErrProviderUnavailable)
	}
	var authoritative bachsPayoutBody
	if err := provider.reader.send(ctx, bachsCall{
		method: http.MethodGet, path: bachsPath("payouts", payoutID), accountId: request.ConnectedAccountID,
	}, &authoritative); err != nil {
		return pending, err
	}
	if authoritative.ID != payoutID {
		return pending, fmt.Errorf("%w: bachs payout id mismatch", interfaces.ErrProviderUnavailable)
	}
	payout := &authoritative
	result, err := provider.bachsPayoutResult(*payout, request.Reference, currency, request.AmountMinor)
	if err != nil {
		return pending, err
	}
	if !validBachsId(payout.Destination) || payout.Fee == nil || payout.SourceCurrency == nil || *payout.SourceCurrency != currency || result.FeeMinor != request.FeeMinor {
		return pending, fmt.Errorf("%w: bachs payout fee or destination does not match the saved payout", interfaces.ErrProviderUnavailable)
	}
	if request.ConnectedAccountID != "" {
		destination, err := provider.ReadPayoutDestination(ctx, request.ConnectedAccountID, payout.Destination)
		if err != nil {
			return pending, err
		}
		if destination.ID != request.RecipientCode || destination.Currency != currency {
			return pending, fmt.Errorf("%w: bachs payout destination mismatch", interfaces.ErrProviderUnavailable)
		}
	} else if validBachsId(request.RecipientCode) {
		if payout.Destination != request.RecipientCode {
			return pending, fmt.Errorf("%w: bachs payout destination mismatch", interfaces.ErrProviderUnavailable)
		}
	} else {
		var destination bachsDestinationBody
		if err := provider.reader.get(ctx, bachsPath("payouts", "destinations", payout.Destination), &destination); err != nil {
			return pending, err
		}
		if destination.ID != payout.Destination || destination.Currency != currency || destination.BankCode == nil ||
			*destination.BankCode != request.BankCode || destination.AccountNumber == nil || *destination.AccountNumber != request.AccountNumber {
			return pending, fmt.Errorf("%w: bachs payout destination mismatch", interfaces.ErrProviderUnavailable)
		}
	}
	if request.LegObserver != nil {
		if err := request.LegObserver.AfterMoneyLeg(ctx, intent, payout.ID, payout.Status, result.FailureReason); err != nil {
			return pending, err
		}
	}
	return result, nil
}
