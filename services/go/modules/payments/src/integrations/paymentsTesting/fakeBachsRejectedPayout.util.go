package paymentstesting

func (fake *FakeBachs) RemoveFailedPayoutResource(reference string) bool {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for index, transfer := range fake.Transfers {
		if transfer.Kind == "payout" && transfer.Reference == reference && transfer.Status == "failed" {
			fake.Transfers = append(fake.Transfers[:index], fake.Transfers[index+1:]...)
			return true
		}
	}
	return false
}
