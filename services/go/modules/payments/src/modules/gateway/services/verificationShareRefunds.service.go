package services

import (
	"context"
	"database/sql"
	"errors"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/payments/src/constants"
	"nantty/modules/payments/src/interfaces"
)

type storePartialRefunder interface {
	RefundSubscriptionPartially(ctx context.Context, purchaseToken string, amountMinor int64, currency string) error
}

type PartialBillingRefund struct {
	BillingReference string
	Reference        string
	Currency         string
	Reason           string
	AmountMinor      int64
}

func (gateway *PaymentGateway) RefundBillingSubscriptionPartially(ctx context.Context, request PartialBillingRefund) (interfaces.RefundResult, error) {
	if request.AmountMinor <= 0 || request.Reference == "" {
		return interfaces.RefundResult{}, errors.New("a partial refund needs an amount and an idempotency reference")
	}
	provider, err := gateway.billingRefundProvider(ctx, request.BillingReference)
	if err != nil {
		return interfaces.RefundResult{}, err
	}
	postLedger := func(ctx context.Context, transaction *sql.Tx) error {
		_, err := gateway.Container.Ledger.PostBalancedJournalEntry(ctx, transaction, ledgermodels.JournalEntryRequest{
			Reference: request.Reference, Kind: "verification.checkmarkShareRefunded", ExternalReference: request.BillingReference,
			Description: "Checkmark share returned after a rejected verification",
			Lines: []ledgermodels.JournalLineRequest{
				{Account: ledgermodels.PaymentsAwaitingApplicationAccount(request.Currency), Direction: ledgermodels.Debit, AmountMinor: request.AmountMinor},
				{Account: ledgermodels.RefundsPayableAccount(provider.Name(), request.Currency), Direction: ledgermodels.Credit, AmountMinor: request.AmountMinor},
			},
		})
		return err
	}
	return gateway.refundBillingChargeOnce(ctx, provider, interfaces.RefundRequest{
		ChargeReference: request.BillingReference, ProviderCheckoutId: gateway.billingCheckoutId(ctx, request.BillingReference), RefundReference: request.Reference, AmountMinor: request.AmountMinor,
		Currency: request.Currency, FullRefund: false, Reason: request.Reason,
	}, postLedger)
}

func (gateway *PaymentGateway) RefundStoreSubscriptionPartially(ctx context.Context, store, purchaseToken string, amountMinor int64, currency string) error {
	if store != constants.StoreGooglePlay {
		return ErrStoreRefundNotSupported
	}
	verifier, err := gateway.Container.StoreVerifier(store)
	if err != nil {
		return err
	}
	refunder, supported := verifier.(storePartialRefunder)
	if !supported {
		return ErrStoreRefundNotSupported
	}
	return refunder.RefundSubscriptionPartially(ctx, purchaseToken, amountMinor, currency)
}
