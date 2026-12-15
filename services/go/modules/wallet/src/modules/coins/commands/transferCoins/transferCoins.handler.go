package transfercoins

import (
	"context"
	"database/sql"

	ledgerutils "nantty/modules/ledger/src/utils"
	"nantty/modules/wallet/src/modules/coins"
	"nantty/modules/wallet/src/modules/coins/dtos"
)

type Handler struct {
	Application *coins.Application
}

func (handler Handler) Execute(ctx context.Context, command Command) (dtos.CoinTransferReceiptDto, bool, error) {
	input := command.Input
	requestHash := ledgerutils.HashRequestFingerprint(input.RecipientUserId, input.Coins, input.Note)
	if input.ExpectedFeeBps != nil {
		requestHash = ledgerutils.HashRequestFingerprint(input.RecipientUserId, input.Coins, input.Note, input.ExpectedFeeBps)
	}
	return ledgerutils.RunIdempotentMoneyCommand(ctx, handler.Application.Container.Resources.Database, handler.Application.Container.Idempotency, ledgerutils.IdempotentCommand[dtos.CoinTransferReceiptDto]{
		Scope: input.SenderUserId + ":coins.transfer", Key: input.IdempotencyKey,
		RequestHash: requestHash,
		Execute: func(ctx context.Context, transaction *sql.Tx) (dtos.CoinTransferReceiptDto, error) {
			return handler.Application.Transfers.TransferCoinsInTransaction(ctx, transaction, input)
		},
	})
}
