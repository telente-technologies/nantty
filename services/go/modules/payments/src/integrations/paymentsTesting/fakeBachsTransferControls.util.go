package paymentstesting

import "nantty/modules/payments/src/interfaces"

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
