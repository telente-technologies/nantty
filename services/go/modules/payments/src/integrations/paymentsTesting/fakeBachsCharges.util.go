package paymentstesting

import (
	"net/http"
	"strings"
	"time"
)

func (fake *FakeBachs) routeCharges(request fakeBachsRequest) (int, any) {
	segments := request.segments
	switch {
	case request.method == http.MethodPost && segments[0] == "checkout-sessions":
		return fake.createCheckout(request.body)
	case request.method == http.MethodGet && segments[0] == "checkout-sessions" && len(segments) == 2:
		for _, charge := range fake.Charges {
			if charge.CheckoutId == segments[1] {
				return http.StatusOK, fake.checkoutJson(charge)
			}
		}
		return http.StatusNotFound, "NOT_FOUND: Checkout not found"
	case request.method == http.MethodGet && segments[0] == "payments" && len(segments) == 1:
		return fake.listAccountPayments(request.accountId, request.query["status_filter"])
	case request.method == http.MethodGet && segments[0] == "payments" && len(segments) == 2:
		if charge := fake.Charges[segments[1]]; charge != nil && charge.AccountId == request.accountId && charge.Status != "created" {
			return http.StatusOK, fake.paymentJson(charge)
		}
		return http.StatusNotFound, "NOT_FOUND: Payment not found"
	case request.method == http.MethodPost && segments[0] == "charges":
		return fake.chargeCustomer(request.body)
	case request.method == http.MethodPost && segments[0] == "refunds":
		return fake.createRefund(request.body)
	case request.method == http.MethodGet && segments[0] == "refunds" && len(segments) == 1:
		items := []map[string]any{}
		for index := len(fake.Refunds) - 1; index >= 0; index-- {
			items = append(items, fake.refundJson(fake.Refunds[index]))
		}
		return http.StatusOK, map[string]any{"total": len(items), "items": items}
	case request.method == http.MethodGet && segments[0] == "refunds" && len(segments) == 2:
		for _, refund := range fake.Refunds {
			if refund.Id == segments[1] {
				return http.StatusOK, fake.refundJson(refund)
			}
		}
		return http.StatusNotFound, "NOT_FOUND: Refund not found"
	case request.method == http.MethodGet && segments[0] == "refunds" && len(segments) == 3 && segments[1] == "by-charge":
		for index := len(fake.Refunds) - 1; index >= 0; index-- {
			if refund := fake.Refunds[index]; refund.ChargeId == segments[2] && refund.Status != "failed" {
				return http.StatusOK, fake.refundJson(refund)
			}
		}
		return http.StatusNotFound, "NOT_FOUND: Refund not found"
	}
	return http.StatusNotFound, "NOT_FOUND: Route not found"
}

func (fake *FakeBachs) createCheckout(body map[string]any) (int, any) {
	reference := text(body["reference"])
	customer, _ := body["customer"].(map[string]any)
	email := strings.ToLower(text(customer["email"]))
	if reference == "" || email == "" {
		return http.StatusBadRequest, "VALIDATION_ERROR: reference and customer.email are required"
	}
	for _, existing := range fake.Charges {
		if existing.Reference == reference && existing.CheckoutId != "" {
			return http.StatusConflict, "CONFLICT: Reference already used"
		}
	}
	charge := &FakeBachsCharge{
		Id: fake.newId("pay_"), CheckoutId: fake.newId("chk_"), Reference: reference, Email: email, Name: text(customer["name"]),
		Status: "created", CheckoutStatus: "open", PaymentMethod: "CARD", CreatedAt: time.Now().UTC(), SaveCard: body["save_payment_method"] == true,
	}
	charge.Metadata, _ = body["metadata"].(map[string]any)
	if pricing, priced := body["pricing"].(map[string]any); priced {
		charge.Currency = text(pricing["currency"])
		amount, valid := fakeMinor(pricing["amount"], charge.Currency)
		if !valid {
			return http.StatusBadRequest, "VALIDATION_ERROR: pricing.amount is invalid"
		}
		charge.AmountMinor = amount
	} else if cart, carted := body["product_cart"].([]any); carted && len(cart) == 1 {
		item, _ := cart[0].(map[string]any)
		charge.PlanProduct = text(item["product_id"])
		charge.Currency, charge.AmountMinor = "USD", 999
		if product := fake.Products[charge.PlanProduct]; product != nil {
			price, _ := product["price"].(map[string]any)
			charge.Currency = text(price["currency"])
			charge.AmountMinor, _ = fakeMinor(price["amount"], charge.Currency)
		}
	} else {
		return http.StatusBadRequest, "VALIDATION_ERROR: pricing or product_cart is required"
	}
	if text(body["billing_currency"]) != charge.Currency {
		return http.StatusBadRequest, "VALIDATION_ERROR: billing_currency must match the checkout currency"
	}
	fake.Charges[charge.Id] = charge
	return http.StatusCreated, map[string]any{
		"checkout_id": charge.CheckoutId, "checkout_url": "https://sandbox-checkout.bachs.io/c/" + charge.CheckoutId, "status": "open", "reference": reference,
		"expires_at": time.Now().UTC().Add(time.Hour).Format(time.RFC3339), "created_at": charge.CreatedAt.Format(time.RFC3339),
	}
}

func (fake *FakeBachs) checkoutJson(charge *FakeBachsCharge) map[string]any {
	data := map[string]any{
		"checkout_id": charge.CheckoutId, "reference": charge.Reference, "status": charge.CheckoutStatus, "amount": fakeMajor(charge.AmountMinor, charge.Currency),
		"currency": charge.Currency, "metadata": charge.Metadata, "customer": map[string]any{"id": nil, "email": charge.Email}, "charge": nil,
	}
	if charge.CustomerId != "" {
		data["customer"] = map[string]any{"id": charge.CustomerId, "email": charge.Email}
	}
	if charge.Status != "created" {
		data["charge"] = map[string]any{"payment_id": charge.Id}
		data["payment_status"] = map[string]string{"succeeded": "succeeded", "failed": "failed"}[charge.Status]
	}
	return data
}

func (fake *FakeBachs) paymentJson(charge *FakeBachsCharge) map[string]any {
	data := map[string]any{
		"payment_id": charge.Id, "reference": charge.Reference, "status": charge.Status, "amount": fakeMajor(charge.AmountMinor, charge.Currency),
		"amount_paid": fakeMajor(charge.PaidMinor, charge.Currency), "amount_remaining": fakeMajor(max(charge.AmountMinor-charge.PaidMinor, 0), charge.Currency),
		"currency": charge.Currency, "payment_method": charge.PaymentMethod, "customer": map[string]any{"email": charge.Email, "name": charge.Name},
		"fees": map[string]any{"amount": fakeMajor(charge.AppFeeMinor, charge.Currency), "currency": charge.Currency}, "created_at": charge.CreatedAt.Format(time.RFC3339),
	}
	if charge.CheckoutId != "" {
		data["checkout_id"] = charge.CheckoutId
	}
	if charge.Status == "failed" {
		data["failure_message"] = "Insufficient funds"
	}
	if charge.CustomerId != "" && charge.PaymentMethod == "CARD" {
		data["payment_method_details"] = map[string]any{"card_brand": "mastercard", "card_last4": "8381", "card_exp_month": 9, "card_exp_year": 2032}
	}
	return data
}

func (fake *FakeBachs) listAccountPayments(accountId, statusFilter string) (int, any) {
	items := []map[string]any{}
	for _, charge := range fake.Charges {
		if charge.AccountId != accountId || charge.Status == "created" || (statusFilter != "" && charge.Status != statusFilter) {
			continue
		}
		items = append(items, map[string]any{
			"id": charge.Id, "reference": charge.Reference, "status": charge.Status, "amount": fakeMajor(charge.AmountMinor, charge.Currency), "amount_paid": fakeMajor(charge.PaidMinor, charge.Currency),
			"currency": charge.Currency, "fee": fakeMajor(charge.AppFeeMinor, charge.Currency), "transaction_date": charge.CreatedAt.Format(time.RFC3339),
		})
	}
	if fake.incompletePaymentHistory {
		for len(items) < 100 {
			items = append(items, map[string]any{"id": "history-payment", "reference": "unrelated-payment"})
		}
		return http.StatusOK, map[string]any{"items": items, "pagination": map[string]any{"has_more": true, "total": 501, "returned": len(items)}}
	}
	return http.StatusOK, map[string]any{"items": items, "pagination": map[string]any{"has_more": false, "total": len(items), "returned": len(items)}}
}

func (fake *FakeBachs) chargeCustomer(body map[string]any) (int, any) {
	customer, reference, currency := text(body["customer"]), text(body["reference"]), text(body["currency"])
	amount, valid := fakeMinor(body["amount"], currency)
	if !valid || reference == "" {
		return http.StatusBadRequest, "VALIDATION_ERROR: amount and reference are required"
	}
	saved := false
	for _, charge := range fake.Charges {
		if charge.CustomerId == customer && charge.SaveCard && charge.Status == "succeeded" {
			saved = true
		}
		if charge.Reference == reference {
			return http.StatusConflict, "CONFLICT: Reference already used"
		}
	}
	if !saved {
		return http.StatusBadRequest, "NO_SAVED_PAYMENT_METHOD: The customer has no saved card"
	}
	charge := &FakeBachsCharge{
		Id: fake.newId("pay_"), Reference: reference, CustomerId: customer, Email: "saved@nantty.test", AmountMinor: amount, PaidMinor: amount, Currency: currency,
		Status: "succeeded", PaymentMethod: "CARD", AppFeeMinor: amount * 14 / 1000, CreatedAt: time.Now().UTC(),
	}
	if fake.DecliningCustomers[customer] {
		charge.Status, charge.PaidMinor, charge.AppFeeMinor = "failed", 0, 0
	} else {
		fake.MainBalance[currency] += amount - charge.AppFeeMinor
	}
	fake.Charges[charge.Id] = charge
	return http.StatusCreated, fake.paymentJson(charge)
}

func (fake *FakeBachs) refundStatus() string {
	if fake.RefundStatus != "" {
		return fake.RefundStatus
	}
	return "success"
}

func (fake *FakeBachs) createRefund(body map[string]any) (int, any) {
	charge := fake.Charges[text(body["charge_id"])]
	reference := text(body["reference"])
	if charge == nil || charge.Status != "succeeded" {
		return http.StatusBadRequest, "BAD_REQUEST: Charge is not refundable"
	}
	for _, refund := range fake.Refunds {
		if refund.Reference == reference {
			return http.StatusConflict, "CONFLICT: Refund reference already exists"
		}
		if refund.ChargeId == charge.Id && refund.Status != "failed" && refund.Status != "success" {
			return http.StatusConflict, "CONFLICT: A refund already exists for this charge"
		}
	}
	amount := charge.PaidMinor - charge.RefundedMinor
	if value, partial := body["amount"]; partial {
		parsed, valid := fakeMinor(value, charge.Currency)
		if !valid {
			return http.StatusBadRequest, "VALIDATION_ERROR: Invalid amount"
		}
		amount = parsed
	}
	if amount <= 0 || amount > charge.PaidMinor-charge.RefundedMinor {
		return http.StatusBadRequest, "BAD_REQUEST: Refund amount exceeds refundable balance"
	}
	if fake.balanceOf(charge.AccountId, charge.Currency) < amount {
		return http.StatusBadRequest, "BAD_REQUEST: Insufficient balance to refund"
	}
	charge.RefundedMinor += amount
	fake.adjustBalance(charge.AccountId, charge.Currency, -amount)
	refund := &FakeBachsRefund{Id: fake.newId("rfnd_"), ChargeId: charge.Id, Reference: reference, Status: fake.refundStatus(), Currency: charge.Currency, AmountMinor: amount}
	if refund.Status != "success" && refund.Status != "failed" {
		refund.Status = "processing"
	}
	fake.Refunds = append(fake.Refunds, refund)
	return http.StatusCreated, fake.refundJson(refund)
}

func (fake *FakeBachs) refundJson(refund *FakeBachsRefund) map[string]any {
	data := map[string]any{
		"refund_id": refund.Id, "charge_id": refund.ChargeId, "reference": refund.Reference, "status": refund.Status,
		"requested_amount": fakeMajor(refund.AmountMinor, refund.Currency), "refund_fee_amount": "0.00", "fee_bearer": "org", "refunded_amount": nil,
	}
	if refund.Status == "success" {
		data["refunded_amount"] = fakeMajor(refund.AmountMinor, refund.Currency)
	}
	return data
}
