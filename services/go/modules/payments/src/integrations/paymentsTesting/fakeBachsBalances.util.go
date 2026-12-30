package paymentstesting

func (fake *FakeBachs) balanceOf(accountId, currency string) int64 {
	if accountId == "" || accountId == FakeBachsPlatformId {
		return fake.MainBalance[currency]
	}
	if account := fake.Accounts[accountId]; account != nil {
		return account.Balances[currency]
	}
	return 0
}

func (fake *FakeBachs) adjustBalance(accountId, currency string, deltaMinor int64) {
	if accountId == "" || accountId == FakeBachsPlatformId {
		fake.MainBalance[currency] += deltaMinor
		return
	}
	if account := fake.Accounts[accountId]; account != nil {
		account.Balances[currency] += deltaMinor
	}
}
