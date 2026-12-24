package integrations

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"

	"nantty/modules/payments/src/interfaces"
	"nantty/platform/money"
)

type bachsPayoutBody struct {
	ID             string  `json:"id"`
	Status         string  `json:"status"`
	Amount         string  `json:"amount"`
	Currency       string  `json:"currency"`
	Destination    string  `json:"destination"`
	SourceCurrency *string `json:"source_currency"`
	Fee            *string `json:"fee"`
	Reference      *string `json:"reference"`
	FailureReason  *string `json:"failure_reason"`
}

type bachsDestinationBody struct {
	ID            string  `json:"id"`
	AccountID     string  `json:"account_id"`
	Type          string  `json:"type"`
	Currency      string  `json:"currency"`
	Status        string  `json:"status"`
	IsUsable      bool    `json:"is_usable"`
	IsDefault     bool    `json:"is_default"`
	AccountNumber *string `json:"account_number"`
	BankCode      *string `json:"bank_code"`
	StatusReason  *string `json:"status_reason"`
}

func (provider *BachsProvider) bachsPayoutResult(body bachsPayoutBody, reference, currency string, expectedMinor int64) (interfaces.TransferResult, error) {
	if !validBachsId(body.ID) || body.Reference == nil || *body.Reference != reference || body.Currency != currency {
		return interfaces.TransferResult{}, fmt.Errorf("%w: bachs returned a payout that does not match the request", interfaces.ErrProviderUnavailable)
	}
	amount, err := bachsAmount(body.Amount, currency)
	if err != nil || (expectedMinor > 0 && amount != expectedMinor) {
		return interfaces.TransferResult{}, fmt.Errorf("%w: bachs payout amount does not match the request", interfaces.ErrProviderUnavailable)
	}
	result := interfaces.TransferResult{ProviderTransferId: body.ID, Outcome: interfaces.OutcomePending}
	if body.Fee != nil && (body.SourceCurrency == nil || *body.SourceCurrency == currency) {
		if fee, err := bachsAmount(*body.Fee, currency); err == nil {
			result.FeeMinor = fee
		}
	}
	switch strings.ToLower(body.Status) {
	case "completed":
		result.Outcome = interfaces.OutcomeSucceeded
	case "failed", "rejected":
		result.Outcome = interfaces.OutcomeFailed
		reason := "payout failed"
		if body.FailureReason != nil && *body.FailureReason != "" {
			reason = *body.FailureReason
		}
		result.FailureReason = truncate("payout failed: "+reason, 200)
	}
	return result, nil
}

func bachsRefusal(code, message string) error {
	return &ProviderRequestError{Provider: BachsProviderName, StatusCode: http.StatusUnprocessableEntity, Code: code, Message: message}
}

func (provider *BachsProvider) CreateTransfer(ctx context.Context, request interfaces.TransferRequest) (interfaces.TransferResult, error) {
	if request.BranchCode != "" {
		return interfaces.TransferResult{}, bachsRefusal("UNSUPPORTED_BRANCH", "bachs payout destinations do not support branch details through this integration")
	}
	if request.Reference == "" || len(request.Reference) > 128 || request.AmountMinor <= 0 || request.FeeMinor < 0 || request.AmountMinor > math.MaxInt64-request.FeeMinor {
		return interfaces.TransferResult{}, bachsRefusal("INVALID_PAYOUT", "a payout needs a reference of at most 128 characters and a positive amount")
	}
	currency := strings.ToUpper(strings.TrimSpace(request.Currency))
	if !provider.SupportsCurrency(currency) {
		return interfaces.TransferResult{}, interfaces.ErrCurrencyNotSupported
	}
	if request.SourceWalletRef != "" && !validBachsId(request.SourceWalletRef) {
		return interfaces.TransferResult{}, bachsRefusal("INVALID_SOURCE", "the wallet reference is not a bachs account")
	}
	destinationId := request.RecipientCode
	if !validBachsId(destinationId) {
		if currency != "NGN" {
			return interfaces.TransferResult{}, bachsRefusal("UNSUPPORTED_DESTINATION", "bank details for this currency require a pre-existing payout destination")
		}
		if request.BankCode == "" || request.AccountNumber == "" {
			return interfaces.TransferResult{}, bachsRefusal("MISSING_DESTINATION", "a payout needs an approved destination or bank details")
		}
		account := interfaces.PayeeBankAccount{BankCode: request.BankCode, AccountNumber: request.AccountNumber, AccountName: request.BeneficiaryName, Currency: currency}
		found, exists, err := provider.FindTransferRecipient(ctx, account)
		if err != nil {
			return interfaces.TransferResult{}, err
		}
		if !exists {
			if found, err = provider.CreateTransferRecipient(ctx, account); err != nil {
				return interfaces.TransferResult{}, err
			}
		}
		destinationId = found
	}
	var destination BachsPayoutDestination
	if request.ConnectedAccountID != "" {
		if request.SourceWalletRef != "" {
			return interfaces.TransferResult{}, bachsRefusal("INVALID_SOURCE", "a connected account payout cannot collect from a second wallet")
		}
		var err error
		destination, err = provider.ReadPayoutDestination(ctx, request.ConnectedAccountID, destinationId)
		if err != nil {
			return interfaces.TransferResult{}, err
		}
	} else {
		var body bachsDestinationBody
		if err := provider.reader.get(ctx, bachsPath("payouts", "destinations", destinationId), &body); err != nil {
			return interfaces.TransferResult{}, err
		}
		destination = convertBachsPayoutDestination(body)
	}
	if destination.ID != destinationId || destination.Currency != currency {
		return interfaces.TransferResult{}, bachsRefusal("DESTINATION_MISMATCH", "the payout destination does not accept this currency")
	}
	if !destination.IsUsable {
		if destination.Status == "rejected" {
			return interfaces.TransferResult{}, bachsRefusal("DESTINATION_REJECTED", "the payout destination was rejected by bachs")
		}
		return interfaces.TransferResult{}, fmt.Errorf("%w: the bachs payout destination is still awaiting review", interfaces.ErrProviderUnavailable)
	}
	if request.BankCode != "" && destination.BankCode != request.BankCode ||
		request.AccountNumber != "" && destination.AccountNumber != request.AccountNumber {
		return interfaces.TransferResult{}, bachsRefusal("DESTINATION_MISMATCH", "the payout destination does not match the verified bank details")
	}

	amount, err := bachsDecimal(request.AmountMinor, currency)
	if err != nil {
		return interfaces.TransferResult{}, bachsRefusal("INVALID_PAYOUT", err.Error())
	}
	if request.SourceWalletRef != "" {
		fee, err := provider.QuotePayoutFee(currency, request.AmountMinor)
		if err != nil {
			return interfaces.TransferResult{}, err
		}
		if fee > math.MaxInt64-request.AmountMinor {
			return interfaces.TransferResult{}, bachsRefusal("INVALID_PAYOUT", "payout amount plus fee exceeds the supported range")
		}
		collected, err := provider.collectFromAccount(ctx, request.SourceWalletRef, request.Reference, "payout", false, currency, request.AmountMinor+fee, request.LegObserver)
		if err != nil {
			return interfaces.TransferResult{}, err
		}
		if !strings.EqualFold(collected.Status, "paid") {
			if strings.EqualFold(collected.Status, "failed") || strings.EqualFold(collected.Status, "rejected") {
				return interfaces.TransferResult{ProviderTransferId: collected.ID, Outcome: interfaces.OutcomeFailed, FailureReason: "collection failed"}, nil
			}
			return interfaces.TransferResult{Outcome: interfaces.OutcomePending}, nil
		}
	}
	body := map[string]any{"destination": destinationId, "amount": amount, "reference": request.Reference, "narration": truncate(firstNonEmptyString(request.Reason, "Nantty payout"), 100)}
	source := "platform"
	if request.ConnectedAccountID != "" {
		source = request.ConnectedAccountID
	}
	intent := interfaces.ProviderMoneyLeg{
		OperationType: "payout", OperationReference: request.Reference, Provider: BachsProviderName, Leg: "payout",
		IdempotencyKey: request.Reference, SourceRef: source, DestinationRef: request.RecipientCode,
		AmountMinor: request.AmountMinor, FeeMinor: request.FeeMinor, Currency: currency,
	}
	if request.ConnectedAccountID != "" {
		if err := provider.requireAccountCapability(ctx, request.ConnectedAccountID, "payouts"); err != nil {
			return interfaces.TransferResult{}, err
		}
	}
	if request.LegObserver != nil {
		attempt, err := request.LegObserver.BeforeMoneyLeg(ctx, intent)
		if err != nil {
			return interfaces.TransferResult{}, err
		}
		if err := request.LegObserver.BeginMoneyLegSubmission(ctx, intent, attempt); err != nil {
			return interfaces.TransferResult{}, err
		}
	}
	var payout bachsPayoutBody
	if err := provider.reader.send(ctx, bachsCall{
		method: http.MethodPost, path: "/v1/payouts", body: body, idempotencyKey: request.Reference, accountId: request.ConnectedAccountID,
	}, &payout); err != nil {
		if request.LegObserver != nil && isDefinitiveBachsRejection(err) {
			_ = request.LegObserver.AfterMoneyLeg(ctx, intent, "", "failed", err.Error())
		}
		return interfaces.TransferResult{}, err
	}
	if payout.Destination != destinationId {
		return interfaces.TransferResult{}, fmt.Errorf("%w: bachs payout destination does not match the request", interfaces.ErrProviderUnavailable)
	}
	result, err := provider.bachsPayoutResult(payout, request.Reference, currency, request.AmountMinor)
	if err != nil {
		return interfaces.TransferResult{}, err
	}
	if request.LegObserver != nil {
		status := payout.Status
		if err := request.LegObserver.AfterMoneyLeg(ctx, intent, payout.ID, status, result.FailureReason); err != nil {
			return interfaces.TransferResult{}, err
		}
	}
	if result.Outcome == interfaces.OutcomeSucceeded {
		result.Outcome = interfaces.OutcomePending
	}
	return result, nil
}

func (provider *BachsProvider) VerifyTransfer(ctx context.Context, reference string) (interfaces.TransferResult, error) {
	if reference == "" {
		return interfaces.TransferResult{}, errors.New("bachs: payout verification needs the reference")
	}
	var page struct {
		Items []bachsPayoutBody `json:"items"`
	}
	if err := provider.reader.send(ctx, bachsCall{
		method: http.MethodGet, path: "/v1/payouts", query: url.Values{"reference": {reference}, "limit": {"10"}},
	}, &page); err != nil {
		return interfaces.TransferResult{}, err
	}
	var matches []bachsPayoutBody
	for _, item := range page.Items {
		if item.Reference != nil && *item.Reference == reference {
			matches = append(matches, item)
		}
	}
	switch len(matches) {
	case 0:
		moved, found, err := provider.verifyTransferGroup(ctx, reference)
		if err != nil {
			return interfaces.TransferResult{}, err
		}
		if found {
			return moved, nil
		}
		return interfaces.TransferResult{}, &ProviderRequestError{Provider: BachsProviderName, StatusCode: http.StatusNotFound, Message: "no payout or transfer with this reference"}
	case 1:
		return provider.bachsPayoutResult(matches[0], reference, matches[0].Currency, 0)
	}
	return interfaces.TransferResult{}, fmt.Errorf("%w: bachs returned several payouts for one reference", interfaces.ErrProviderUnavailable)
}

func (provider *BachsProvider) ReadPlatformBalances(ctx context.Context) ([]interfaces.ProviderBalance, error) {
	var body struct {
		Balances []struct {
			Currency  string `json:"currency"`
			Available string `json:"available_balance"`
		} `json:"balances"`
	}
	if err := provider.reader.get(ctx, "/v1/balances", &body); err != nil {
		return nil, err
	}
	balances := make([]interfaces.ProviderBalance, 0, len(body.Balances))
	for _, row := range body.Balances {
		if _, err := money.ParseCurrencyCode(row.Currency); err != nil {
			continue
		}
		amount, err := bachsAmount(row.Available, row.Currency)
		if err != nil {
			return nil, fmt.Errorf("%w: bachs returned an invalid %s balance", interfaces.ErrProviderUnavailable, row.Currency)
		}
		balances = append(balances, interfaces.ProviderBalance{Currency: row.Currency, AvailableMinor: amount})
	}
	return balances, nil
}

func (provider *BachsProvider) QuotePayoutFee(currency string, amountMinor int64) (int64, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if amountMinor <= 0 {
		return 0, errors.New("bachs: payout fee quote needs a positive amount")
	}
	if !provider.SupportsCurrency(currency) {
		return 0, interfaces.ErrCurrencyNotSupported
	}
	return bachsPayoutFeeMinor(currency, amountMinor), nil
}

func bachsPayoutFeeMinor(currency string, amountMinor int64) int64 {
	switch currency {
	case "NGN":
		return 5_000
	case "USD":
		fee := amountMinor / 100
		if amountMinor%100 != 0 {
			fee++
		}
		return min(max(fee, 100), 1_500)
	}
	return (amountMinor/1_000)*3 + ((amountMinor%1_000)*3+999)/1_000
}
