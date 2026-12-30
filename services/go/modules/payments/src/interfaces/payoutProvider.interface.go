package interfaces

import "context"

type TransferRequest struct {
	RecipientCode      string
	ConnectedAccountID string
	AmountMinor        int64
	FeeMinor           int64
	Currency           string
	Reference          string
	Reason             string
	SourceWalletRef    string
	BankCode           string
	AccountNumber      string
	BeneficiaryName    string
	BranchCode         string
	LegObserver        MoneyLegObserver
}

type TransferResult struct {
	ProviderTransferId string
	Outcome            ProviderOutcome
	FeeMinor           int64
	FailureReason      string
}

type ProviderBalance struct {
	Currency       string
	AvailableMinor int64
}

type PayoutProvider interface {
	CreateTransfer(ctx context.Context, request TransferRequest) (TransferResult, error)
	VerifyTransfer(ctx context.Context, reference string) (TransferResult, error)
	ReadPlatformBalances(ctx context.Context) ([]ProviderBalance, error)
	QuotePayoutFee(currency string, amountMinor int64) (int64, error)
}
