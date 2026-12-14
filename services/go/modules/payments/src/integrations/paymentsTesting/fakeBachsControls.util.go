package paymentstesting

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/interfaces"
)

var _ FakeWalletServer = (*FakeBachs)(nil)

func (fake *FakeBachs) ProviderName() string { return integrations.BachsProviderName }

func (fake *FakeBachs) Settings() integrations.BachsSettings {
	return integrations.BachsSettings{
		Environment: integrations.BachsSandbox, SecretKey: FakeBachsSecretKey, WebhookSecret: FakeBachsWebhookSecret, BaseUrl: fake.BaseUrl(),
		SupportedCurrencies: []string{"NGN", "USD"}, MaximumAttempts: 3, RetryBaseDelay: time.Millisecond,
	}
}

func (fake *FakeBachs) NewAdapter() interfaces.PaymentProvider {
	adapter, err := integrations.NewBachsProvider(fake.Settings())
	if err != nil {
		panic(err)
	}
	return adapter
}

func (fake *FakeBachs) SmokeStateJSON() []byte {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	state, _ := json.Marshal(map[string]any{"charges": len(fake.Charges), "transfers": fake.Transfers, "refunds": fake.Refunds, "mainBalance": fake.MainBalance, "requests": fake.Requests})
	return state
}

func (fake *FakeBachs) SettleCheckout(reference string, paidAmountMinor, feeMinor int64) bool {
	return fake.CompleteCheckout(reference, paidAmountMinor, feeMinor, "card") != nil
}

func (fake *FakeBachs) payoutByReference(reference string) *FakeBachsTransfer {
	for _, transfer := range fake.Transfers {
		if transfer.Kind == "payout" && transfer.Reference == reference {
			return transfer
		}
	}
	return nil
}

func (fake *FakeBachs) SetPayoutOutcome(reference string, outcome interfaces.ProviderOutcome) bool {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	payout := fake.payoutByReference(reference)
	if payout == nil {
		return fake.finalTransfer(reference) != nil
	}
	switch outcome {
	case interfaces.OutcomeSucceeded:
		payout.Status = "completed"
	case interfaces.OutcomeFailed:
		if payout.Status != "failed" {
			fake.adjustBalance(payout.Source, payout.Currency, payout.AmountMinor+payout.FeeMinor)
		}
		payout.Status, payout.FailureReason = "failed", "Account resolve failed"
	default:
		payout.Status = "processing"
	}
	return true
}

func (fake *FakeBachs) finalTransfer(reference string) *FakeBachsTransfer {
	for _, transfer := range fake.Transfers {
		if transfer.Kind == "transfer" && transfer.Reference == reference && transfer.Final {
			return transfer
		}
	}
	return nil
}

func (fake *FakeBachs) TransferWebhook(reference string) ([]byte, http.Header) {
	fake.mutex.Lock()
	payout, transfer := fake.payoutByReference(reference), fake.finalTransfer(reference)
	fake.mutex.Unlock()
	if payout != nil {
		event := map[string]string{"completed": "payout.paid", "failed": "payout.failed"}[payout.Status]
		if event == "" {
			event = "payout.created"
		}
		return SignedBachsWebhook(event, map[string]any{"withdrawal_id": payout.Id, "reference": reference, "status": payout.Status, "amount": fakeMajor(payout.AmountMinor, payout.Currency), "currency": payout.Currency})
	}
	data := map[string]any{"transfer_id": "tr_missing", "transfer_group": reference, "metadata": map[string]any{"reference": reference}}
	if transfer != nil {
		data["transfer_id"], data["amount"], data["currency"] = transfer.Id, fakeMajor(transfer.AmountMinor, transfer.Currency), transfer.Currency
	}
	return SignedBachsWebhook("transfer.created", data)
}

func (fake *FakeBachs) LoseNextWriteReply(kind FakeWriteKind) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	switch kind {
	case FakeWriteCharge:
		fake.LoseNextChargeReply = true
	case FakeWriteRefund:
		fake.LoseNextRefundReply = true
	case FakeWriteTransfer:
		fake.LoseNextTransferReply = true
	case FakeWritePayout:
		fake.LoseNextPayoutReply = true
	}
}

func (fake *FakeBachs) SignWebhook(event string, data map[string]any) ([]byte, http.Header) {
	return SignedBachsWebhook(event, data)
}

func (fake *FakeBachs) CallCount(pattern string) int { return fake.Calls(pattern) }

func (fake *FakeBachs) FundWallet(accountRef, currency string, amountMinor int64, fundingReference string) {
	fake.FundWalletAndSignWebhook(accountRef, amountMinor, fundingReference, 0)
}

func (fake *FakeBachs) FundWalletAndSignWebhook(accountRef string, amountMinor int64, fundingReference string, webhookAmountOverride int64) ([]byte, http.Header) {
	fake.mutex.Lock()
	account := fake.Accounts[accountRef]
	if account == nil {
		fake.mutex.Unlock()
		return nil, nil
	}
	if fundingReference == "" {
		fundingReference = fake.newId("dep_")
	}
	deposit := &FakeBachsCharge{
		Id: fundingReference, Status: "succeeded", AmountMinor: amountMinor, PaidMinor: amountMinor, AppFeeMinor: fake.FundingFeeMinor, Currency: "NGN",
		PaymentMethod: "NGN_BANK_TRANSFER", AccountId: accountRef, VirtualAccount: account.VirtualAccount, CreatedAt: time.Now().UTC(),
	}
	fake.Charges[deposit.Id] = deposit
	account.Balances["NGN"] += amountMinor - fake.FundingFeeMinor
	virtualAccount := account.VirtualAccount
	fake.mutex.Unlock()
	hinted := amountMinor
	if webhookAmountOverride > 0 {
		hinted = webhookAmountOverride
	}
	return SignedBachsWebhook("collection.succeeded", map[string]any{
		"charge_id": fundingReference, "reference": nil, "status": "SUCCEEDED", "amount": fakeMajor(hinted, "NGN"), "currency": "NGN",
		"payment_method_details": map[string]any{"type": "bank_transfer", "bank_transfer": map[string]any{"sender_name": "SENDER", "virtual_account": map[string]any{"account_number": virtualAccount, "type": "permanent"}}},
	})
}

func (fake *FakeBachs) WalletBalance(accountRef, currency string) int64 {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if currency == "" {
		currency = "NGN"
	}
	if account := fake.Accounts[accountRef]; account != nil {
		return account.Balances[currency]
	}
	return 0
}

func (fake *FakeBachs) DebitWalletOutsideLedger(accountRef, currency string, amountMinor int64) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if currency == "" {
		currency = "NGN"
	}
	if account := fake.Accounts[accountRef]; account != nil {
		account.Balances[currency] -= amountMinor
		fake.MainBalance[currency] += amountMinor
		fake.Transfers = append(fake.Transfers, &FakeBachsTransfer{
			Id: fake.newId("tr_"), Reference: fmt.Sprintf("UNKNOWN_%d", fake.nextId), Kind: "transfer", Status: "paid", Currency: currency, Source: accountRef,
			Destination: FakeBachsPlatformId, AmountMinor: amountMinor, CreatedAt: time.Now().UTC(),
		})
	}
}

func (fake *FakeBachs) DeleteWalletAtProvider(accountRef string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if account := fake.Accounts[accountRef]; account != nil {
		account.Deleted = true
	}
}

func (fake *FakeBachs) MainBalanceOf(currency string) int64 {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.MainBalance[currency]
}

func (fake *FakeBachs) FundMainBalance(currency string, amountMinor int64) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.MainBalance[currency] += amountMinor
}

func (fake *FakeBachs) TransferByReference(reference string) *FakeBachsTransfer {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	found := fake.payoutByReference(reference)
	if found == nil {
		found = fake.finalTransfer(reference)
	}
	if found == nil {
		return nil
	}
	copied := *found
	return &copied
}

func (fake *FakeBachs) SetRateLimitedRequests(count int) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.RateLimitNext = count
}

func (fake *FakeBachs) CreditWalletWithoutFee(accountRef string, amountMinor int64, reference string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if account := fake.Accounts[accountRef]; account != nil {
		account.Balances["NGN"] += amountMinor
		fake.Charges[reference] = &FakeBachsCharge{Id: reference, Status: "succeeded", AmountMinor: amountMinor, PaidMinor: amountMinor, Currency: "NGN", PaymentMethod: "NGN_BANK_TRANSFER", AccountId: accountRef, CreatedAt: time.Now().UTC()}
	}
}

func (fake *FakeBachs) WalletRefByNuban(nuban string) string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for _, account := range fake.Accounts {
		if account.VirtualAccount == nuban {
			return account.Id
		}
	}
	return ""
}

func (fake *FakeBachs) CollectionFor(reference string) *FakeBachsTransfer {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for _, transfer := range fake.Transfers {
		if transfer.Kind == "transfer" && transfer.Reference == reference && transfer.Leg == "collect" {
			copied := *transfer
			return &copied
		}
	}
	return nil
}

func (fake *FakeBachs) TransferLeg(reference, leg string) *FakeBachsTransfer {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for _, transfer := range fake.Transfers {
		if transfer.Kind == "transfer" && transfer.Reference == reference && transfer.Leg == leg {
			copied := *transfer
			return &copied
		}
	}
	return nil
}

func (fake *FakeBachs) SetNextTransferStatus(status string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.NextTransferStatus = status
}

func (fake *FakeBachs) SetTransferOutcome(reference, leg string, outcome interfaces.ProviderOutcome) bool {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for _, transfer := range fake.Transfers {
		if transfer.Kind != "transfer" || transfer.Reference != reference || transfer.Leg != leg {
			continue
		}
		wasPaid := transfer.Status == "paid"
		switch outcome {
		case interfaces.OutcomeSucceeded:
			transfer.Status = "paid"
		case interfaces.OutcomeFailed:
			transfer.Status, transfer.FailureReason = "failed", "Transfer failed"
		default:
			transfer.Status = "processing"
		}
		isPaid := transfer.Status == "paid"
		if wasPaid != isPaid {
			delta := -transfer.AmountMinor
			if wasPaid {
				delta = transfer.AmountMinor
			}
			fake.adjustBalance(transfer.Source, transfer.Currency, delta)
			fake.adjustBalance(transfer.Destination, transfer.Currency, -delta)
		}
		return true
	}
	return false
}
