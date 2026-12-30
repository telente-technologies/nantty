package services

import (
	"errors"
	"math"
)

func directPayoutBudget(budget int64, quote func(int64) (int64, error)) (int64, int64, error) {
	if budget <= 0 {
		return 0, 0, errors.New("direct seller payable must be positive")
	}
	low, high := int64(1), budget
	for low < high {
		mid := low + (high-low)/2
		fee, err := quote(mid)
		if err != nil {
			return 0, 0, err
		}
		if fee < 0 {
			return 0, 0, errors.New("direct seller payout fee is invalid")
		}
		if fee >= budget-mid {
			high = mid
		} else {
			low = mid + 1
		}
	}
	fee, err := quote(low)
	if err != nil {
		return 0, 0, err
	}
	if fee < 0 || fee >= budget || fee > math.MaxInt64-low {
		return 0, 0, errors.New("direct seller payout fee is invalid")
	}
	gross := low + fee
	if gross < budget || gross-budget > 1 {
		return 0, 0, errors.New("direct seller payout exceeds the rounding allowance")
	}
	return low, fee, nil
}
