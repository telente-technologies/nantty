package services

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/wallet/src/container"
	"nantty/modules/wallet/src/generated/ent/walletriskflag"
	"nantty/modules/wallet/src/modules/coins/dtos"
	"nantty/modules/wallet/src/modules/coins/models"
	"nantty/modules/wallet/src/repositories"
	"nantty/platform/httpserver"
)

var (
	ErrCannotSendCoinsToSelf   = httpserver.NewApiError(http.StatusUnprocessableEntity, "CANNOT_SEND_TO_SELF", "You cannot send coins to yourself.")
	ErrRecipientCannotReceive  = httpserver.NewApiError(http.StatusUnprocessableEntity, "RECIPIENT_CANNOT_RECEIVE", "This person cannot receive coins.")
	ErrCoinTransferBlocked     = httpserver.NewApiError(http.StatusUnprocessableEntity, "COIN_TRANSFER_BLOCKED", "You cannot send coins to this person.")
	ErrInsufficientCoins       = httpserver.NewApiError(http.StatusPaymentRequired, "INSUFFICIENT_COINS", "You don't have enough coins. Buy more coins and try again.")
	ErrInsufficientEarnedCoins = httpserver.NewApiError(http.StatusUnprocessableEntity, "INSUFFICIENT_EARNED_COINS", "You do not have enough earned coins to convert.")
	ErrCoinTransferFeeChanged  = httpserver.NewApiError(http.StatusConflict, "COIN_TRANSFER_FEE_CHANGED", "The transfer fee changed. Review the updated quote before confirming.")
	ErrCoinSpendingRestricted  = httpserver.NewApiError(http.StatusForbidden, "COIN_SPENDING_RESTRICTED", "Coin spending is paused while an unresolved refund or chargeback shortfall is reviewed. Contact support.")
)

type CoinTransfers struct {
	Container *container.Container
	Accounts  repositories.AccountDirectory
}

func (transfers CoinTransfers) QuoteTransfer(ctx context.Context, coins int64) (dtos.CoinTransferQuoteDto, error) {
	feeBps := transfers.Container.CoinTransferFeeBps(ctx)
	split, err := models.SplitCoinTransfer(coins, feeBps)
	if err != nil {
		return dtos.CoinTransferQuoteDto{}, err
	}
	return dtos.CoinTransferQuoteDto{Coins: coins, FeeCoins: split.FeeCoins, NetCoins: split.NetCoins, FeePercent: float64(feeBps) / 100, FeeBasisPoints: feeBps}, nil
}

type CoinTransferInput struct {
	SenderUserId    string
	RecipientUserId string
	Coins           int64
	Note            string
	IdempotencyKey  string
	ExpectedFeeBps  *int64
}

func (transfers CoinTransfers) TransferCoinsInTransaction(ctx context.Context, transaction *sql.Tx, input CoinTransferInput) (dtos.CoinTransferReceiptDto, error) {
	if input.SenderUserId == input.RecipientUserId {
		return dtos.CoinTransferReceiptDto{}, ErrCannotSendCoinsToSelf
	}
	active, err := transfers.Accounts.IsActiveAccount(ctx, input.RecipientUserId)
	if err != nil {
		return dtos.CoinTransferReceiptDto{}, err
	}
	if !active {
		return dtos.CoinTransferReceiptDto{}, ErrRecipientCannotReceive
	}
	blocked, err := transfers.Container.Blocks.BlockedEitherWay(ctx, input.SenderUserId, input.RecipientUserId)
	if err != nil {
		return dtos.CoinTransferReceiptDto{}, err
	}
	if blocked {
		return dtos.CoinTransferReceiptDto{}, ErrCoinTransferBlocked
	}
	if err := transfers.Container.Ledger.LockSpendableCoinAccounts(ctx, transaction, []ledgermodels.JournalLineRequest{
		{Account: ledgermodels.UserSpendableCoinsAccount(input.SenderUserId)},
		{Account: ledgermodels.UserSpendableCoinsAccount(input.RecipientUserId)},
	}); err != nil {
		return dtos.CoinTransferReceiptDto{}, err
	}
	client := transfers.Container.Client(transaction)
	restricted, err := client.WalletRiskFlag.Query().Where(
		walletriskflag.UserID(input.SenderUserId), walletriskflag.ResolvedAtIsNil(), walletriskflag.CoinsShortfallGT(0),
	).Exist(ctx)
	if err != nil {
		return dtos.CoinTransferReceiptDto{}, err
	}
	if restricted {
		return dtos.CoinTransferReceiptDto{}, ErrCoinSpendingRestricted
	}
	feeBps := transfers.Container.CoinTransferFeeBps(ctx)
	if input.ExpectedFeeBps != nil && *input.ExpectedFeeBps != feeBps {
		return dtos.CoinTransferReceiptDto{}, ErrCoinTransferFeeChanged
	}
	split, err := models.SplitCoinTransfer(input.Coins, feeBps)
	if err != nil {
		return dtos.CoinTransferReceiptDto{}, err
	}
	flags, err := CoinRiskRules{Container: transfers.Container}.FlagsForTransfer(ctx, transaction, input.SenderUserId, input.RecipientUserId)
	if err != nil {
		return dtos.CoinTransferReceiptDto{}, err
	}
	now := transfers.Container.Now().UTC()
	transfer, err := client.CoinTransfer.Create().SetReviewStatus(ReviewStateForTransferFlags(flags)).SetReviewFlags(flags).SetSenderUserID(input.SenderUserId).SetRecipientUserID(input.RecipientUserId).
		SetCoins(input.Coins).SetFeeCoins(split.FeeCoins).SetNetCoins(split.NetCoins).SetFeeBps(feeBps).SetNote(input.Note).SetCreatedAt(now).Save(ctx)
	if err != nil {
		return dtos.CoinTransferReceiptDto{}, err
	}
	lines := []ledgermodels.JournalLineRequest{
		{Account: ledgermodels.UserSpendableCoinsAccount(input.SenderUserId), Direction: ledgermodels.Debit, AmountMinor: input.Coins},
		{Account: ledgermodels.UserSpendableCoinsAccount(input.RecipientUserId), Direction: ledgermodels.Credit, AmountMinor: split.NetCoins},
	}
	if split.FeeCoins > 0 {
		lines = append(lines, ledgermodels.JournalLineRequest{Account: ledgermodels.PlatformCoinTransferFeeRevenueAccount(), Direction: ledgermodels.Credit, AmountMinor: split.FeeCoins})
	}
	posted, err := transfers.Container.Ledger.PostBalancedJournalEntry(ctx, transaction, ledgermodels.JournalEntryRequest{
		Reference: "coin-transfer:" + input.SenderUserId + ":" + input.IdempotencyKey, Kind: "coins.transferred", Description: "Coin transfer",
		Metadata: map[string]any{"coinTransferId": transfer.ID.String(), "recipientUserId": input.RecipientUserId}, Lines: lines,
	})
	if errors.Is(err, ledgermodels.ErrInsufficientBalance) {
		return dtos.CoinTransferReceiptDto{}, ErrInsufficientCoins
	}
	if err != nil {
		return dtos.CoinTransferReceiptDto{}, err
	}
	balance, _ := posted.BalanceAfter(ledgermodels.UserSpendableCoinsAccount(input.SenderUserId))
	if err := transfers.Container.Outbox.EnqueueInTransaction(ctx, transaction, "coinTransfer.completed", transfer.ID.String(), now, map[string]any{
		"coinTransferId": transfer.ID.String(), "senderUserId": input.SenderUserId, "recipientUserId": input.RecipientUserId,
		"coins": input.Coins, "feeCoins": split.FeeCoins, "netCoins": split.NetCoins,
	}); err != nil {
		return dtos.CoinTransferReceiptDto{}, err
	}
	return dtos.CoinTransferReceiptDto{TransferId: transfer.ID.String(), Coins: input.Coins, FeeCoins: split.FeeCoins, NetCoins: split.NetCoins, Balance: balance}, nil
}
