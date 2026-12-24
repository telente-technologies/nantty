package models

func ProportionalStoreRefundFee(refundedAmount, fee, amount int64) (int64, error) {
	if amount <= 0 || refundedAmount < 0 || refundedAmount > amount || fee < 0 || fee > amount {
		return 0, ErrCoinAmountOutOfRange
	}
	if fee == 0 {
		return 0, nil
	}
	return ProportionalCoinChargeback(refundedAmount, fee, amount)
}
