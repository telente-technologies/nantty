package integrations

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"nantty/modules/payments/src/interfaces"
	"nantty/platform/money"
)

type bachsPayoutBody struct {
	ID             string  `json:"id"`
	Status         string  `json:"status"`
	Amount         string  `json:"amount"`
	Currency       string  `json:"currency"`
	SourceCurrency *string `json:"source_currency"`
	Fee            *string `json:"fee"`
	Reference      *string `json:"reference"`
	FailureReason  *string `json:"failure_reason"`
}

type bachsDestinationBody struct {
	ID            string  `json:"id"`
	Type          string  `json:"type"`
	Currency      string  `json:"currency"`
	Status        string  `json:"status"`
	IsUsable      bool    `json:"is_usable"`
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
	if request.Reference == "" || len(request.Reference) > 128 || request.AmountMinor <= 0 {
		return interfaces.TransferResult{}, bachsRefusal("INVALID_PAYOUT", "a payout needs a reference of at most 128 characters and a positive amount")
	}
	currency := strings.ToUpper(strings.TrimSpace(request.Currency))
	if !provider.SupportsCurrency(currency) {
		return interfaces.TransferResult{}, interfaces.ErrCurrencyNotSupported
	}
	if request.SourceWalletRef != "" {
		return interfaces.TransferResult{}, bachsRefusal("UNSUPPORTED_SOURCE", "bachs payouts are sent from the platform balance only")
	}
	destinationId := request.RecipientCode
	if !validBachsId(destinationId) {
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
	var destination bachsDestinationBody
	if err := provider.reader.get(ctx, bachsPath("payouts", "destinations", destinationId), &destination); err != nil {
		return interfaces.TransferResult{}, err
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
	amount, err := bachsDecimal(request.AmountMinor, currency)
	if err != nil {
		return interfaces.TransferResult{}, bachsRefusal("INVALID_PAYOUT", err.Error())
	}
	body := map[string]any{"destination": destinationId, "amount": amount, "reference": request.Reference, "narration": truncate(firstNonEmptyString(request.Reason, "Nantty payout"), 100)}
	var payout bachsPayoutBody
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: "/v1/payouts", body: body, idempotencyKey: request.Reference}, &payout); err != nil {
		return interfaces.TransferResult{}, err
	}
	result, err := provider.bachsPayoutResult(payout, request.Reference, currency, request.AmountMinor)
	if err != nil {
		return interfaces.TransferResult{}, err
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
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: "/v1/payouts", query: url.Values{"reference": {reference}, "limit": {"10"}}}, &page); err != nil {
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
		return interfaces.TransferResult{}, &ProviderRequestError{Provider: BachsProviderName, StatusCode: http.StatusNotFound, Message: "no payout with this reference"}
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

func (provider *BachsProvider) ListSettlements(context.Context, string, time.Time, time.Time) ([]interfaces.ProviderSettlement, error) {
	return nil, interfaces.ErrCapabilityNotSupported
}

func (provider *BachsProvider) ListSettlementChargeReferences(context.Context, string) ([]string, error) {
	return nil, interfaces.ErrCapabilityNotSupported
}

func (provider *BachsProvider) QuotePayoutFee(currency string, amountMinor int64) (int64, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if amountMinor <= 0 {
		return 0, errors.New("bachs: payout fee quote needs a positive amount")
	}
	if !provider.SupportsCurrency(currency) {
		return 0, interfaces.ErrCurrencyNotSupported
	}
	switch currency {
	case "NGN":
		return 5_000, nil
	case "USD":
		return min(max((amountMinor+99)/100, 100), 1_500), nil
	}
	return (amountMinor*3 + 999) / 1_000, nil
}

func bachsDestinationKey(account interfaces.PayeeBankAccount, currency string) string {
	digest := sha256.Sum256([]byte(currency + ":" + account.BankCode + ":" + account.AccountNumber))
	return "destination:" + hex.EncodeToString(digest[:16])
}

func (provider *BachsProvider) FindTransferRecipient(ctx context.Context, account interfaces.PayeeBankAccount) (string, bool, error) {
	if account.BankCode == "" || account.AccountNumber == "" {
		return "", false, nil
	}
	currency := strings.ToUpper(firstNonEmptyString(strings.TrimSpace(account.Currency), "NGN"))
	for offset := 0; offset < 2_000; offset += 100 {
		var page struct {
			Destinations []bachsDestinationBody `json:"destinations"`
			Total        int                    `json:"total"`
		}
		query := url.Values{"currency": {currency}, "limit": {"100"}, "offset": {strconv.Itoa(offset)}}
		if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: "/v1/payouts/destinations", query: query}, &page); err != nil {
			return "", false, err
		}
		for _, destination := range page.Destinations {
			if destination.Status != "rejected" && destination.Type == "bank_account" && destination.Currency == currency && validBachsId(destination.ID) &&
				destination.BankCode != nil && *destination.BankCode == account.BankCode && destination.AccountNumber != nil && *destination.AccountNumber == account.AccountNumber {
				return destination.ID, true, nil
			}
		}
		if len(page.Destinations) < 100 || offset+len(page.Destinations) >= page.Total {
			return "", false, nil
		}
	}
	return "", false, fmt.Errorf("%w: bachs payout destinations exceed the lookup limit", interfaces.ErrProviderUnavailable)
}

func (provider *BachsProvider) CreateTransferRecipient(ctx context.Context, account interfaces.PayeeBankAccount) (string, error) {
	if account.BankCode == "" || account.AccountNumber == "" {
		return "", interfaces.ErrBankAccountNotFound
	}
	currency := strings.ToUpper(firstNonEmptyString(strings.TrimSpace(account.Currency), "NGN"))
	body := map[string]any{
		"name": truncate(firstNonEmptyString(account.AccountName, "Nantty payee"), 100), "currency": currency, "type": "bank_account",
		"account_number": account.AccountNumber, "bank_code": account.BankCode,
	}
	if account.AccountName != "" {
		body["account_name"] = account.AccountName
	}
	if account.UserId != "" {
		body["metadata"] = map[string]string{"userId": account.UserId}
	}
	var destination bachsDestinationBody
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: "/v1/payouts/destinations", body: body, idempotencyKey: bachsDestinationKey(account, currency)}, &destination); err != nil {
		return "", err
	}
	if !validBachsId(destination.ID) || destination.Currency != currency {
		return "", fmt.Errorf("%w: bachs returned an unexpected payout destination", interfaces.ErrProviderUnavailable)
	}
	return destination.ID, nil
}

func (provider *BachsProvider) FindSettlementSubaccount(_ context.Context, request interfaces.SettlementSubaccountRequest) (string, bool, error) {
	if request.BankCode == "" || request.AccountNumber == "" {
		return "", false, nil
	}
	digest := sha256.Sum256([]byte(request.BankCode + ":" + request.AccountNumber))
	return "bachsplatform:" + request.BankCode + ":" + hex.EncodeToString(digest[:8]), true, nil
}

func (provider *BachsProvider) CreateSettlementSubaccount(ctx context.Context, request interfaces.SettlementSubaccountRequest) (string, error) {
	code, _, err := provider.FindSettlementSubaccount(ctx, request)
	if code == "" && err == nil {
		err = interfaces.ErrBankAccountNotFound
	}
	return code, err
}

func (provider *BachsProvider) ResolveBankAccountName(ctx context.Context, bankCode, accountNumber string) (string, error) {
	return provider.ResolveBankAccountNameInCountry(ctx, "NG", bankCode, accountNumber)
}

func (provider *BachsProvider) ResolveBankAccountNameInCountry(ctx context.Context, country, bankCode, accountNumber string) (string, error) {
	country = strings.ToUpper(strings.TrimSpace(country))
	bankCode, accountNumber = strings.TrimSpace(bankCode), strings.TrimSpace(accountNumber)
	if !countryCodePattern.MatchString(country) {
		return "", interfaces.ErrCurrencyNotSupported
	}
	if bankCode == "" || accountNumber == "" {
		return "", errors.New("bachs: account resolution needs a bank code and account number")
	}
	var response struct {
		Resolved        bool    `json:"resolved"`
		LookupSupported *bool   `json:"lookup_supported"`
		AccountName     *string `json:"account_name"`
	}
	err := provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: "/v1/misc/bank-accounts/resolve", body: map[string]any{"account_number": accountNumber, "bank_code": bankCode, "country": country}}, &response)
	var requestError *ProviderRequestError
	if errors.As(err, &requestError) && requestError.IsDefinitiveRejection() {
		return "", interfaces.ErrBankAccountNotFound
	}
	if err != nil {
		return "", err
	}
	if response.LookupSupported != nil && !*response.LookupSupported {
		return "", interfaces.ErrCapabilityNotSupported
	}
	if !response.Resolved || response.AccountName == nil || strings.TrimSpace(*response.AccountName) == "" {
		return "", interfaces.ErrBankAccountNotFound
	}
	return strings.TrimSpace(*response.AccountName), nil
}

func (provider *BachsProvider) ListBanks(ctx context.Context, countryCode string) ([]interfaces.Bank, error) {
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	if !countryCodePattern.MatchString(countryCode) {
		return nil, interfaces.ErrCurrencyNotSupported
	}
	var response struct {
		Banks []struct {
			Name string `json:"name"`
			Code string `json:"code"`
		} `json:"banks"`
	}
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: "/v1/reference/banks", query: url.Values{"country": {countryCode}}}, &response); err != nil {
		return nil, err
	}
	banks := make([]interfaces.Bank, 0, len(response.Banks))
	for _, bank := range response.Banks {
		if bank.Code == "" || bank.Name == "" {
			continue
		}
		banks = append(banks, interfaces.Bank{Code: bank.Code, Name: bank.Name, CountryCode: countryCode})
	}
	return banks, nil
}

func (provider *BachsProvider) RequestPayoutIdentityCheck(context.Context, interfaces.PayoutIdentityRequest) (string, error) {
	return "", interfaces.ErrCapabilityNotSupported
}
