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

	"nantty/modules/payments/src/interfaces"
)

func bachsDestinationKey(account interfaces.PayeeBankAccount, currency string) string {
	digest := sha256.Sum256([]byte(currency + ":" + account.BankCode + ":" + account.AccountNumber))
	return "destination:" + hex.EncodeToString(digest[:16])
}

func (provider *BachsProvider) FindTransferRecipient(ctx context.Context, account interfaces.PayeeBankAccount) (string, bool, error) {
	if account.BankCode == "" || account.AccountNumber == "" {
		return "", false, nil
	}
	currency := strings.ToUpper(firstNonEmptyString(strings.TrimSpace(account.Currency), "NGN"))
	if currency != "NGN" {
		return "", false, bachsRefusal("UNSUPPORTED_DESTINATION", "bank details for this currency require a pre-existing payout destination")
	}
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
	if currency != "NGN" {
		return "", bachsRefusal("UNSUPPORTED_DESTINATION", "bank details for this currency require a pre-existing payout destination")
	}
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
