package paymentstesting

import (
	"net/http"
	"strings"
	"time"
)

func (fake *FakeBachs) SetTransferHistoryHidden(hidden bool) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.HideTransferHistory = hidden
}

func (fake *FakeBachs) routeMoney(request fakeBachsRequest) (int, any) {
	segments := request.segments
	switch {
	case segments[0] == "balances" && request.method == http.MethodGet:
		return fake.balancesJson(request.accountId)
	case segments[0] == "payouts" && len(segments) == 1 && request.method == http.MethodPost:
		return fake.createPayout(request)
	case segments[0] == "payouts" && len(segments) == 1 && request.method == http.MethodGet:
		items := []map[string]any{}
		for _, transfer := range fake.Transfers {
			if transfer.Kind == "payout" && transfer.Reference == request.query["reference"] {
				items = append(items, fake.payoutJson(transfer))
			}
		}
		return http.StatusOK, map[string]any{"total": len(items), "items": items}
	case segments[0] == "payouts" && len(segments) == 2 && segments[1] != "destinations" && request.method == http.MethodGet:
		for _, payout := range fake.Transfers {
			if payout.Kind == "payout" && payout.Id == segments[1] && payout.Source == firstNonEmptyText(request.accountId, FakeBachsPlatformId) {
				return http.StatusOK, fake.payoutJson(payout)
			}
		}
		return http.StatusNotFound, "NOT_FOUND: Payout not found"
	case segments[0] == "payouts" && len(segments) == 2 && segments[1] == "destinations" && request.method == http.MethodGet:
		items := []map[string]any{}
		for _, destination := range fake.Destinations {
			if destination.AccountId == request.accountId && (request.query["currency"] == "" || destination.Currency == request.query["currency"]) {
				items = append(items, fake.destinationJson(destination))
			}
		}
		return http.StatusOK, map[string]any{"destinations": items, "total": len(items), "limit": 100, "offset": 0}
	case segments[0] == "payouts" && len(segments) == 2 && segments[1] == "destinations" && request.method == http.MethodPost:
		return fake.createDestination(request)
	case segments[0] == "payouts" && len(segments) == 3 && segments[1] == "destinations" && request.method == http.MethodGet:
		if destination := fake.Destinations[segments[2]]; destination != nil && destination.AccountId == request.accountId {
			return http.StatusOK, fake.destinationJson(destination)
		}
		return http.StatusNotFound, "NOT_FOUND: Destination not found"
	case segments[0] == "transfers" && len(segments) == 1 && request.method == http.MethodPost:
		return fake.createTransfer(request)
	case segments[0] == "transfers" && len(segments) == 2 && request.method == http.MethodGet:
		for _, transfer := range fake.Transfers {
			if transfer.Kind == "transfer" && transfer.Id == segments[1] {
				return http.StatusOK, fake.transferJson(transfer)
			}
		}
		return http.StatusNotFound, "NOT_FOUND: Transfer not found"
	case segments[0] == "transfers" && len(segments) == 1 && request.method == http.MethodGet:
		items := []map[string]any{}
		for index := len(fake.Transfers) - 1; index >= 0; index-- {
			transfer := fake.Transfers[index]
			account := request.query["connected_account_id"]
			if !fake.HideTransferHistory && transfer.Kind == "transfer" && (account == "" || transfer.Source == account || transfer.Destination == account) {
				items = append(items, fake.transferJson(transfer))
			}
		}
		return http.StatusOK, map[string]any{"items": items, "pagination": map[string]any{"has_more": false, "total": len(items)}}
	}
	return http.StatusNotFound, "NOT_FOUND: Route not found"
}

func (fake *FakeBachs) balancesJson(accountId string) (int, any) {
	if account := fake.Accounts[accountId]; accountId != "" && (account == nil || account.Deleted) {
		return http.StatusNotFound, "NOT_FOUND: Account not found"
	}
	balances := []map[string]any{}
	for _, currency := range []string{"NGN", "USD"} {
		balances = append(balances, map[string]any{"currency": currency, "available_balance": fakeMajor(fake.balanceOf(accountId, currency), currency), "pending_balance": "0.00"})
	}
	return http.StatusOK, map[string]any{"account_id": firstNonEmptyText(accountId, FakeBachsPlatformId), "balances": balances, "total_balance_usd": "0.00"}
}

func firstNonEmptyText(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func (fake *FakeBachs) destinationJson(destination *FakeBachsDestination) map[string]any {
	return map[string]any{
		"id": destination.Id, "account_id": destination.AccountId, "name": destination.AccountName, "type": "bank_account",
		"currency": destination.Currency, "status": destination.Status, "is_default": destination.Default,
		"is_usable": destination.Status == "approved", "account_number": destination.AccountNumber, "bank_code": destination.BankCode, "account_name": destination.AccountName,
	}
}

func (fake *FakeBachs) createDestination(request fakeBachsRequest) (int, any) {
	body := request.body
	if text(body["account_number"]) == "" || text(body["bank_code"]) == "" || text(body["currency"]) == "" {
		return http.StatusBadRequest, "VALIDATION_ERROR: account_number, bank_code and currency are required"
	}
	destination := &FakeBachsDestination{
		Id: fake.newId("dst_"), Currency: text(body["currency"]), BankCode: text(body["bank_code"]), AccountNumber: text(body["account_number"]),
		AccountName: text(body["account_name"]), Status: "approved", AccountId: request.accountId,
	}
	if fake.DestinationsNeedReview {
		destination.Status = "pending_review"
	}
	fake.Destinations[destination.Id] = destination
	return http.StatusCreated, fake.destinationJson(destination)
}

func (fake *FakeBachs) ApproveDestinations() {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for _, destination := range fake.Destinations {
		destination.Status = "approved"
	}
}

func (fake *FakeBachs) createPayout(request fakeBachsRequest) (int, any) {
	destination := fake.Destinations[text(request.body["destination"])]
	reference := text(request.body["reference"])
	if destination == nil || destination.AccountId != request.accountId || destination.Status != "approved" {
		return http.StatusBadRequest, "DESTINATION_NOT_USABLE: The destination cannot receive payouts"
	}
	amount, valid := fakeMinor(request.body["amount"], destination.Currency)
	if !valid || reference == "" {
		return http.StatusBadRequest, "VALIDATION_ERROR: amount and reference are required"
	}
	for _, existing := range fake.Transfers {
		if existing.Kind == "payout" && existing.Reference == reference {
			return http.StatusConflict, "CONFLICT: Payout with this reference already exists"
		}
	}
	fee := fake.payoutFee(destination.Currency, amount)
	if fake.balanceOf(request.accountId, destination.Currency) < amount+fee {
		return http.StatusBadRequest, "INSUFFICIENT_BALANCE: Insufficient balance"
	}
	fake.adjustBalance(request.accountId, destination.Currency, -(amount + fee))
	payout := &FakeBachsTransfer{
		Id: fake.newId("po_"), Reference: reference, Kind: "payout", Status: "processing", Currency: destination.Currency, Source: firstNonEmptyText(request.accountId, FakeBachsPlatformId),
		Destination: destination.AccountNumber, DestinationId: destination.Id, Narration: text(request.body["narration"]), AmountMinor: amount, FeeMinor: fee, CreatedAt: time.Now().UTC(),
	}
	fake.Transfers = append(fake.Transfers, payout)
	return http.StatusOK, fake.payoutJson(payout)
}

func (fake *FakeBachs) payoutFee(currency string, amount int64) int64 {
	if currency == "USD" {
		fee := amount / 100
		if amount%100 != 0 {
			fee++
		}
		return min(max(fee, 100), 1_500)
	}
	return fake.BankTransferFeeMinor
}

func (fake *FakeBachs) payoutJson(payout *FakeBachsTransfer) map[string]any {
	data := map[string]any{
		"id": payout.Id, "status": payout.Status, "amount": fakeMajor(payout.AmountMinor, payout.Currency), "currency": payout.Currency, "source_currency": payout.Currency,
		"fee": fakeMajor(payout.FeeMinor, payout.Currency), "total_debited": fakeMajor(payout.AmountMinor+payout.FeeMinor, payout.Currency), "destination": payout.DestinationId,
		"reference": payout.Reference, "narration": payout.Narration, "created_at": payout.CreatedAt.Format(time.RFC3339),
	}
	if payout.Status == "failed" {
		data["failure_reason"] = payout.FailureReason
	}
	return data
}

func (fake *FakeBachs) createTransfer(request fakeBachsRequest) (int, any) {
	currency, destination := text(request.body["currency"]), text(request.body["destination"])
	amount, valid := fakeMinor(request.body["amount"], currency)
	if !valid || destination == "" {
		return http.StatusBadRequest, "VALIDATION_ERROR: destination, amount and currency are required"
	}
	source := firstNonEmptyText(request.accountId, FakeBachsPlatformId)
	if destination == "self" {
		destination = FakeBachsPlatformId
	}
	if destination != FakeBachsPlatformId {
		if account := fake.Accounts[destination]; account == nil || account.Deleted {
			return http.StatusBadRequest, "INVALID_DESTINATION_ACCOUNT: The destination is not an active connected account"
		}
	}
	if source != FakeBachsPlatformId {
		if account := fake.Accounts[source]; account == nil || account.Deleted {
			return http.StatusNotFound, "NOT_FOUND: Account not found"
		}
	}
	if fake.balanceOf(source, currency) < amount {
		return http.StatusBadRequest, "INSUFFICIENT_BALANCE: Insufficient available balance"
	}
	status := fake.NextTransferStatus
	if status == "" {
		status = "paid"
	}
	fake.NextTransferStatus = ""
	if status == "paid" {
		fake.adjustBalance(source, currency, -amount)
		fake.adjustBalance(destination, currency, amount)
	}
	metadata, _ := request.body["metadata"].(map[string]any)
	transfer := &FakeBachsTransfer{
		Id: fake.newId("tr_"), Reference: text(request.body["transfer_group"]), Kind: "transfer", Status: status, Currency: currency, Source: source, Destination: destination,
		Leg: text(metadata["leg"]), Final: text(metadata["final"]) == "true", AmountMinor: amount, CreatedAt: time.Now().UTC(),
	}
	fake.Transfers = append(fake.Transfers, transfer)
	return http.StatusCreated, fake.transferJson(transfer)
}

func (fake *FakeBachs) transferJson(transfer *FakeBachsTransfer) map[string]any {
	return map[string]any{
		"id": transfer.Id, "source": transfer.Source, "destination": transfer.Destination, "amount": fakeMajor(transfer.AmountMinor, transfer.Currency),
		"currency": transfer.Currency, "status": transfer.Status, "transfer_group": transfer.Reference, "kind": "manual", "created_at": transfer.CreatedAt.Format(time.RFC3339),
		"metadata": map[string]any{"reference": transfer.Reference, "leg": transfer.Leg, "final": strings.ToLower(boolText(transfer.Final))},
	}
}

func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
