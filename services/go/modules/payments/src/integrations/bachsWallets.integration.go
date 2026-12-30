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

const bachsWalletCurrency = "NGN"

type bachsVirtualAccountBody struct {
	ID            string `json:"id"`
	Currency      string `json:"currency"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
	BankName      string `json:"bank_name"`
	BankCode      string `json:"bank_code"`
	Status        string `json:"status"`
}

func (account bachsVirtualAccountBody) toWallet(accountRef string) interfaces.ProviderWallet {
	return interfaces.ProviderWallet{
		AccountRef: accountRef, BarterId: accountRef, Nuban: account.AccountNumber, BankCode: account.BankCode, BankName: account.BankName,
		Currency: account.Currency, Status: strings.ToUpper(firstNonEmptyString(account.Status, "active")),
	}
}

func (provider *BachsProvider) CreateWallet(ctx context.Context, owner interfaces.WalletOwner) (interfaces.ProviderWallet, error) {
	if owner.AccountName == "" || owner.AliasEmail == "" || owner.UserId == "" {
		return interfaces.ProviderWallet{}, errors.New("bachs: a wallet needs the user, the verified name and the verified contact email")
	}
	if !strings.EqualFold(strings.TrimSpace(owner.Country), "NG") {
		return interfaces.ProviderWallet{}, fmt.Errorf("%w: bachs NGN virtual accounts require a Nigerian account", interfaces.ErrCapabilityNotSupported)
	}
	first, last := splitBachsName(owner.AccountName)
	accountId, err := provider.ensureConnectedAccount(ctx, bachsAccountOwner{
		UserId: owner.UserId, AccountId: owner.ProviderAccountId, Email: owner.AliasEmail, FirstName: first, LastName: last, Country: owner.Country,
	})
	if err != nil {
		return interfaces.ProviderWallet{}, err
	}
	var account bachsVirtualAccountBody
	err = provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: "/v1/virtual-accounts", body: map[string]any{"currency": bachsWalletCurrency}, idempotencyKey: "virtual-account:" + accountId, accountId: accountId}, &account)
	if err != nil {
		return interfaces.ProviderWallet{}, err
	}
	if account.AccountNumber == "" || account.Currency != bachsWalletCurrency {
		return interfaces.ProviderWallet{}, fmt.Errorf("%w: bachs returned an unusable virtual account", interfaces.ErrProviderUnavailable)
	}
	return account.toWallet(accountId), nil
}

func splitBachsName(name string) (string, string) {
	parts := strings.Fields(name)
	switch len(parts) {
	case 0:
		return "", ""
	case 1:
		return parts[0], parts[0]
	}
	return parts[0], parts[len(parts)-1]
}

func (provider *BachsProvider) readVirtualAccount(ctx context.Context, accountRef, currency string) (bachsVirtualAccountBody, error) {
	if !validBachsId(accountRef) {
		return bachsVirtualAccountBody{}, errors.New("bachs: invalid wallet reference")
	}
	var account bachsVirtualAccountBody
	err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: "/v1/virtual-accounts", query: url.Values{"currency": {currency}}, accountId: accountRef}, &account)
	return account, err
}

func (provider *BachsProvider) FetchWallet(ctx context.Context, accountRef string) (interfaces.ProviderWallet, error) {
	account, err := provider.readVirtualAccount(ctx, accountRef, bachsWalletCurrency)
	if err != nil {
		return interfaces.ProviderWallet{}, err
	}
	return account.toWallet(accountRef), nil
}

func (provider *BachsProvider) FindWalletByAccountNumber(context.Context, string) (interfaces.ProviderWallet, bool, error) {
	return interfaces.ProviderWallet{}, false, interfaces.ErrCapabilityNotSupported
}

func (provider *BachsProvider) ListFundingAccounts(ctx context.Context, accountRef, currency string) ([]interfaces.FundingAccount, error) {
	if !strings.EqualFold(currency, bachsWalletCurrency) {
		return nil, interfaces.ErrCurrencyNotSupported
	}
	account, err := provider.readVirtualAccount(ctx, accountRef, bachsWalletCurrency)
	if isBachsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if account.AccountNumber == "" || !strings.EqualFold(account.Status, "active") {
		return nil, nil
	}
	return []interfaces.FundingAccount{{AccountNumber: account.AccountNumber, BankCode: account.BankCode, BankName: account.BankName, Currency: bachsWalletCurrency}}, nil
}

func (provider *BachsProvider) readBalance(ctx context.Context, accountId, currency string) (interfaces.ProviderBalance, error) {
	var body struct {
		AccountId string `json:"account_id"`
		Balances  []struct {
			Currency  string `json:"currency"`
			Available string `json:"available_balance"`
		} `json:"balances"`
	}
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: "/v1/balances", accountId: accountId}, &body); err != nil {
		return interfaces.ProviderBalance{}, err
	}
	if accountId != "" && body.AccountId != "" && body.AccountId != accountId {
		return interfaces.ProviderBalance{}, fmt.Errorf("%w: bachs returned the balance of another account", interfaces.ErrProviderUnavailable)
	}
	for _, row := range body.Balances {
		if row.Currency != currency {
			continue
		}
		amount, err := bachsAmount(row.Available, currency)
		if err != nil {
			return interfaces.ProviderBalance{}, fmt.Errorf("%w: bachs returned an invalid balance", interfaces.ErrProviderUnavailable)
		}
		return interfaces.ProviderBalance{Currency: currency, AvailableMinor: amount}, nil
	}
	return interfaces.ProviderBalance{Currency: currency}, nil
}

func (provider *BachsProvider) ReadWalletBalance(ctx context.Context, accountRef, currency string) (interfaces.ProviderBalance, error) {
	if !validBachsId(accountRef) {
		return interfaces.ProviderBalance{}, errors.New("bachs: invalid wallet reference")
	}
	if !provider.SupportsCurrency(currency) {
		return interfaces.ProviderBalance{}, interfaces.ErrCurrencyNotSupported
	}
	return provider.readBalance(ctx, accountRef, strings.ToUpper(currency))
}

func (provider *BachsProvider) ListWalletTransactions(ctx context.Context, accountRef string, from, to time.Time) ([]interfaces.WalletLine, error) {
	if !validBachsId(accountRef) {
		return nil, errors.New("bachs: invalid wallet reference")
	}
	var lines []interfaces.WalletLine
	for offset, pages := 0, 0; ; offset, pages = offset+100, pages+1 {
		if pages == 20 {
			return nil, errors.Join(interfaces.ErrProviderUnavailable, errors.New("bachs wallet payment history exceeded the pagination limit"))
		}
		var page struct {
			Items []struct {
				ID          string  `json:"id"`
				Status      string  `json:"status"`
				AmountPaid  *string `json:"amount_paid"`
				Currency    string  `json:"currency"`
				Fee         *string `json:"fee"`
				Transaction *string `json:"transaction_date"`
			} `json:"items"`
			Pagination struct {
				HasMore bool `json:"has_more"`
			} `json:"pagination"`
		}
		query := url.Values{"limit": {"100"}, "offset": {strconv.Itoa(offset)}, "status_filter": {"succeeded"}}
		if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: "/v1/payments", query: query, accountId: accountRef}, &page); err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			occurred := bachsTime(item.Transaction)
			if item.AmountPaid == nil || !validBachsId(item.ID) || (occurred != nil && (occurred.Before(from) || occurred.After(to))) {
				continue
			}
			amount, err := bachsAmount(*item.AmountPaid, item.Currency)
			if err != nil {
				return nil, fmt.Errorf("%w: bachs returned an invalid payment amount", interfaces.ErrProviderUnavailable)
			}
			line := interfaces.WalletLine{Reference: item.ID, Direction: "credit", AmountMinor: amount, Currency: item.Currency, Narration: "deposit"}
			if occurred != nil {
				line.OccurredAt = *occurred
			}
			lines = append(lines, line)
			if item.Fee != nil {
				if fee, err := bachsAmount(*item.Fee, item.Currency); err == nil && fee > 0 {
					lines = append(lines, interfaces.WalletLine{Reference: item.ID + "_FEE", Direction: "debit", AmountMinor: fee, Currency: item.Currency, Narration: "FEE", OccurredAt: line.OccurredAt})
				}
			}
		}
		if !page.Pagination.HasMore || len(page.Items) == 0 {
			break
		}
	}
	transfers, err := provider.listTransfers(ctx, accountRef, from)
	if err != nil {
		return nil, err
	}
	for _, transfer := range transfers {
		occurred := bachsTime(transfer.CreatedAt)
		if occurred != nil && occurred.After(to) {
			continue
		}
		amount, err := bachsAmount(transfer.Amount, transfer.Currency)
		if err != nil {
			return nil, fmt.Errorf("%w: bachs returned an invalid transfer amount", interfaces.ErrProviderUnavailable)
		}
		direction := "credit"
		if transfer.Source == accountRef {
			direction = "debit"
		} else if transfer.Destination != accountRef {
			continue
		}
		line := interfaces.WalletLine{Reference: bachsTransferReference(transfer), Direction: direction, AmountMinor: amount, Currency: transfer.Currency, Narration: "transfer"}
		if occurred != nil {
			line.OccurredAt = *occurred
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func (provider *BachsProvider) ReverseFunding(context.Context, string, string) (interfaces.RefundResult, error) {
	return interfaces.RefundResult{}, fmt.Errorf("%w: bachs deposits into a virtual account cannot be sent back by the platform", interfaces.ErrCapabilityNotSupported)
}

func (provider *BachsProvider) ListFundingReversals(context.Context, time.Time, time.Time) ([]interfaces.FundingReversal, error) {
	return nil, interfaces.ErrCapabilityNotSupported
}

func (provider *BachsProvider) CloseWallet(ctx context.Context, accountRef string) error {
	if !validBachsId(accountRef) {
		return errors.New("bachs: invalid wallet reference")
	}
	var check struct {
		CanClose bool `json:"can_close"`
		Blockers []struct {
			Detail string `json:"detail"`
		} `json:"blockers"`
	}
	if err := provider.reader.get(ctx, bachsPath("accounts", accountRef, "closure-check"), &check); err != nil {
		return err
	}
	if !check.CanClose {
		reason := "the account still has obligations"
		if len(check.Blockers) > 0 {
			reason = check.Blockers[0].Detail
		}
		return bachsRefusal("ACCOUNT_NOT_CLOSABLE", truncate(reason, 200))
	}
	return provider.reader.send(ctx, bachsCall{method: http.MethodDelete, path: bachsPath("accounts", accountRef), body: map[string]any{"reason": "Nantty wallet closed"}}, nil)
}
