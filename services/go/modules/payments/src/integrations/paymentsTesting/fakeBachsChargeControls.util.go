package paymentstesting

import (
	"net/http"
	"time"
)

func (fake *FakeBachs) chargeByReference(reference string) *FakeBachsCharge {
	for _, charge := range fake.Charges {
		if charge.Reference == reference && reference != "" {
			return charge
		}
	}
	return nil
}

func (fake *FakeBachs) CompleteCheckout(reference string, paidAmountOverride, appFeeMinor int64, paymentType string) *FakeBachsCharge {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	charge := fake.chargeByReference(reference)
	if charge == nil {
		return nil
	}
	charge.PaidMinor, charge.AppFeeMinor, charge.Status, charge.CheckoutStatus = charge.AmountMinor, appFeeMinor, "succeeded", "completed"
	if paidAmountOverride > 0 {
		charge.PaidMinor = paidAmountOverride
		switch {
		case paidAmountOverride < charge.AmountMinor:
			charge.Status = "underpaid"
		case paidAmountOverride > charge.AmountMinor:
			charge.Status = "overpaid"
		}
	}
	charge.PaymentMethod = "CARD"
	if paymentType != "card" {
		charge.PaymentMethod = "NGN_BANK_TRANSFER"
	}
	if paymentType == "card" && charge.CustomerId == "" {
		charge.CustomerId = fake.newId("cust_")
	}
	fake.MainBalance[charge.Currency] += charge.PaidMinor - appFeeMinor
	return charge
}

func (fake *FakeBachs) ChargeWebhook(charge *FakeBachsCharge) ([]byte, http.Header) {
	fake.mutex.Lock()
	event := map[string]string{"succeeded": "collection.succeeded", "underpaid": "collection.underpaid", "failed": "collection.failed"}[charge.Status]
	if event == "" {
		event = "collection.succeeded"
	}
	data := map[string]any{
		"charge_id": charge.Id, "checkout_id": charge.CheckoutId, "reference": charge.Reference, "status": charge.Status,
		"amount": fakeMajor(charge.PaidMinor, charge.Currency), "currency": charge.Currency,
	}
	fake.mutex.Unlock()
	return SignedBachsWebhook(event, data)
}

func (fake *FakeBachs) TransactionByReference(reference string) *FakeBachsCharge {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.chargeByReference(reference)
}

func (fake *FakeBachs) SeedSuccessfulCharge(reference string, amountMinor int64, currency string) *FakeBachsCharge {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	charge := &FakeBachsCharge{
		Id: fake.newId("pay_"), CheckoutId: fake.newId("chk_"), Reference: reference, Email: "seeded@nantty.test", AmountMinor: amountMinor, PaidMinor: amountMinor, Currency: currency,
		Status: "succeeded", CheckoutStatus: "completed", PaymentMethod: "CARD", CreatedAt: time.Now().UTC(),
	}
	fake.Charges[charge.Id] = charge
	fake.MainBalance[currency] += amountMinor
	return charge
}

func (fake *FakeBachs) FailCheckout(reference string) bool {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if charge := fake.chargeByReference(reference); charge != nil {
		charge.Status, charge.CheckoutStatus = "failed", "expired"
		return true
	}
	return false
}

func (fake *FakeBachs) DeclineFutureChargesOn(reference string) bool {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if charge := fake.chargeByReference(reference); charge != nil && charge.CustomerId != "" {
		fake.DecliningCustomers[charge.CustomerId] = true
		return true
	}
	return false
}

func (fake *FakeBachs) RefundAmountsMinor() []int64 {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	amounts := make([]int64, 0, len(fake.Refunds))
	for _, refund := range fake.Refunds {
		amounts = append(amounts, refund.AmountMinor)
	}
	return amounts
}

func (fake *FakeBachs) MarkRefundStatus(providerRefundId, status string) bool {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for _, refund := range fake.Refunds {
		if refund.Id == providerRefundId {
			refund.Status = status
			return true
		}
	}
	return false
}

func (fake *FakeBachs) MarkRefundFailed(providerRefundId string) bool {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for _, refund := range fake.Refunds {
		if refund.Id != providerRefundId || refund.Status == "failed" {
			continue
		}
		refund.Status = "failed"
		if charge := fake.Charges[refund.ChargeId]; charge != nil {
			charge.RefundedMinor -= refund.AmountMinor
			fake.adjustBalance(charge.AccountId, charge.Currency, refund.AmountMinor)
		}
		return true
	}
	return false
}

func (fake *FakeBachs) RefundWebhookForCharge(reference, status string) ([]byte, http.Header, bool) {
	fake.mutex.Lock()
	charge := fake.chargeByReference(reference)
	var data map[string]any
	if charge != nil {
		for index := len(fake.Refunds) - 1; index >= 0; index-- {
			if refund := fake.Refunds[index]; refund.ChargeId == charge.Id {
				refund.Status = status
				data = fake.refundJson(refund)
				break
			}
		}
	}
	fake.mutex.Unlock()
	if data == nil {
		return nil, nil, false
	}
	event := map[string]string{"success": "refund.paid", "failed": "refund.failed"}[status]
	if event == "" {
		event = "refund.created"
	}
	body, headers := SignedBachsWebhook(event, data)
	return body, headers, true
}

func (fake *FakeBachs) OpenChargeback(chargeReference string, amountMinor int64) (map[string]any, bool) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	charge := fake.chargeByReference(chargeReference)
	if charge == nil || charge.Status != "succeeded" {
		return nil, false
	}
	if amountMinor <= 0 {
		amountMinor = charge.PaidMinor
	}
	fake.MainBalance[charge.Currency] -= amountMinor
	dispute := &FakeBachsDispute{Id: fake.newId("dsp_"), ChargeId: charge.Id, Status: "needs_response", Currency: charge.Currency, Reason: "fraudulent", AmountMinor: amountMinor}
	fake.Disputes = append(fake.Disputes, dispute)
	return fake.disputeJson(dispute), true
}

func (fake *FakeBachs) SetDisputeForCharge(chargeReference, disputeId, status string, amountMinor int64) bool {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	charge := fake.chargeByReference(chargeReference)
	status = map[string]string{"open": "needs_response", "lost": "lost", "won": "won"}[status]
	if charge == nil || charge.Status != "succeeded" || disputeId == "" || status == "" || amountMinor <= 0 {
		return false
	}
	for _, dispute := range fake.Disputes {
		if dispute.Id == disputeId {
			if dispute.ChargeId != charge.Id || dispute.AmountMinor != amountMinor {
				return false
			}
			dispute.Status = status
			return true
		}
	}
	fake.Disputes = append(fake.Disputes, &FakeBachsDispute{Id: disputeId, ChargeId: charge.Id, Status: status, Currency: charge.Currency, Reason: "test dispute", AmountMinor: amountMinor})
	return true
}

func (fake *FakeBachs) ResolveChargeback(id string, merchantWon bool) map[string]any {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for _, dispute := range fake.Disputes {
		if dispute.Id != id {
			continue
		}
		dispute.Status = "lost"
		if merchantWon {
			dispute.Status = "won"
			fake.MainBalance[dispute.Currency] += dispute.AmountMinor
		}
		return fake.disputeJson(dispute)
	}
	return nil
}

func (fake *FakeBachs) DisputeWebhook(id string) ([]byte, http.Header) {
	fake.mutex.Lock()
	data := map[string]any{"dispute_id": id}
	for _, dispute := range fake.Disputes {
		if dispute.Id == id {
			data = fake.disputeJson(dispute)
		}
	}
	fake.mutex.Unlock()
	return SignedBachsWebhook("dispute.updated", data)
}

func (fake *FakeBachs) ReferenceForCheckout(checkoutId string) string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for _, charge := range fake.Charges {
		if charge.CheckoutId == checkoutId && checkoutId != "" {
			return charge.Reference
		}
	}
	return ""
}
