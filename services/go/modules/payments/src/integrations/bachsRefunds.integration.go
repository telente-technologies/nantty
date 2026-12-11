package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"nantty/modules/payments/src/interfaces"
)

type BachsRefund struct {
	Scope                BachsAccountScope
	ID                   string
	ChargeID             string
	Reference            string
	Status               string
	Currency             string
	RequestedAmountMinor int64
	RefundedAmountMinor  *int64
	FeeMinor             int64
	FeeBearer            string
}

// GetRefund reads a refund without interpreting its outcome or posting funds.
// Currency must be the independently verified settlement currency of the charge.
func (reader *BachsPaymentReader) GetRefund(ctx context.Context, refundID, chargeID, reference, currency string) (BachsRefund, error) {
	if !bachsPaymentIDPattern.MatchString(refundID) || !bachsPaymentIDPattern.MatchString(chargeID) || reference == "" {
		return BachsRefund{}, errors.New("bachs: refund ID, charge ID and reference are required")
	}
	if currency != "NGN" && currency != "USD" {
		return BachsRefund{}, fmt.Errorf("bachs: %w", interfaces.ErrCurrencyNotSupported)
	}
	bodyBytes, err := reader.get(ctx, "/v1/refunds/"+refundID)
	if err != nil {
		return BachsRefund{}, err
	}
	var body struct {
		ID        string  `json:"refund_id"`
		ChargeID  string  `json:"charge_id"`
		Reference string  `json:"reference"`
		Status    string  `json:"status"`
		Requested string  `json:"requested_amount"`
		Refunded  *string `json:"refunded_amount"`
		Fee       string  `json:"refund_fee_amount"`
		FeeBearer string  `json:"fee_bearer"`
	}
	if err := json.Unmarshal(bodyBytes, &body); err != nil {
		return BachsRefund{}, fmt.Errorf("bachs: invalid refund response: %w", err)
	}
	if body.ID != refundID || body.ChargeID != chargeID || body.Reference != reference || body.Status == "" ||
		(body.FeeBearer != "org" && body.FeeBearer != "customer") {
		return BachsRefund{}, errors.New("bachs: mismatched or incomplete refund response")
	}
	requested, err := bachsAmount(body.Requested, currency)
	if err != nil || requested <= 0 {
		return BachsRefund{}, errors.New("bachs: invalid requested refund amount")
	}
	refunded, err := bachsOptionalAmount(body.Refunded, currency)
	if err != nil {
		return BachsRefund{}, fmt.Errorf("bachs: invalid refunded amount: %w", err)
	}
	fee, err := bachsAmount(body.Fee, currency)
	if err != nil {
		return BachsRefund{}, fmt.Errorf("bachs: invalid refund fee: %w", err)
	}
	return BachsRefund{
		Scope: reader.scope, ID: body.ID, ChargeID: body.ChargeID, Reference: body.Reference, Status: body.Status, Currency: currency,
		RequestedAmountMinor: requested, RefundedAmountMinor: refunded, FeeMinor: fee, FeeBearer: body.FeeBearer,
	}, nil
}
