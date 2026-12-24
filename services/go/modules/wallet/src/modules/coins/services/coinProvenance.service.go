package services

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	ledgermodels "nantty/modules/ledger/src/modules/journal/models"
	"nantty/modules/wallet/src/modules/coins/models"
)

func (purchases CoinPurchases) unspentCoinsFromLedgerCredit(ctx context.Context, transaction *sql.Tx, userId, sourceId, sourceReference string, sourceCoins int64) (models.CoinClawback, error) {
	account := ledgermodels.UserSpendableCoinsAccount(userId)
	if err := purchases.Container.Ledger.LockSpendableCoinAccounts(ctx, transaction, []ledgermodels.JournalLineRequest{{Account: account}}); err != nil {
		return models.CoinClawback{}, err
	}
	schema := purchases.Container.Settings.Money.LedgerSchema
	accounts := pgx.Identifier{schema, "ledger_accounts"}.Sanitize()
	entries := pgx.Identifier{schema, "journal_entries"}.Sanitize()
	lines := pgx.Identifier{schema, "journal_lines"}.Sanitize()
	var accountId string
	var storedBalance int64
	if err := transaction.QueryRowContext(ctx, `SELECT id, balance_minor FROM `+accounts+` WHERE code = $1 AND currency = $2`, account.Code, account.Currency).Scan(&accountId, &storedBalance); err != nil {
		return models.CoinClawback{}, fmt.Errorf("load purchased coin ledger account: %w", err)
	}
	rows, err := transaction.QueryContext(ctx, `SELECT e.reference, e.kind, COALESCE(e.metadata->>'coinTransferId', ''),
		COALESCE(e.metadata->>'clawbackSourceReference', ''), COALESCE(e.metadata->>'clawbackSourceTransferId', ''),
		l.direction, l.amount_minor, l.balance_after_minor FROM `+lines+` l
		JOIN `+entries+` e ON e.id = l.entry_id WHERE l.account_id = $1
		ORDER BY l.account_sequence`, accountId)
	if err != nil {
		return models.CoinClawback{}, err
	}
	type lot struct {
		reference  string
		transferId string
		purchase   bool
		coins      int64
	}
	lots := []lot{}
	type allocation struct {
		lotIndex int
		coins    int64
	}
	transfers := map[string][]allocation{}
	targetCredits := int64(0)
	runningBalance := int64(0)
	for rows.Next() {
		var reference, kind, entrySourceId, targetReference, targetTransferId, direction string
		var amount, balanceAfter int64
		if err := rows.Scan(&reference, &kind, &entrySourceId, &targetReference, &targetTransferId, &direction, &amount, &balanceAfter); err != nil {
			rows.Close()
			return models.CoinClawback{}, err
		}
		if amount <= 0 {
			rows.Close()
			return models.CoinClawback{}, fmt.Errorf("invalid coin ledger amount")
		}
		if direction == string(ledgermodels.Credit) {
			runningBalance += amount
		} else if direction == string(ledgermodels.Debit) {
			runningBalance -= amount
		} else {
			rows.Close()
			return models.CoinClawback{}, fmt.Errorf("invalid coin ledger direction")
		}
		if runningBalance < 0 || runningBalance != balanceAfter {
			rows.Close()
			return models.CoinClawback{}, fmt.Errorf("coin ledger history order does not reconcile")
		}
		if direction == string(ledgermodels.Credit) {
			if kind == "coins.transferReversed" {
				transferId := targetTransferId
				if transferId == "" && strings.HasPrefix(reference, "coin-transfer-reversal:") {
					transferId = strings.TrimPrefix(reference, "coin-transfer-reversal:")
				}
				allocations := transfers[transferId]
				restored := int64(0)
				for _, allocation := range allocations {
					restored += allocation.coins
				}
				if restored != amount {
					rows.Close()
					return models.CoinClawback{}, fmt.Errorf("coin transfer reversal allocations do not reconcile")
				}
				for _, allocation := range allocations {
					lots[allocation.lotIndex].coins += allocation.coins
				}
				delete(transfers, transferId)
				continue
			}
			isSource := reference == sourceReference || entrySourceId == sourceId
			lots = append(lots, lot{reference: reference, transferId: entrySourceId, purchase: isSource, coins: amount})
			if isSource {
				targetCredits += amount
			}
			continue
		}
		if targetReference != "" && targetTransferId != "" {
			rows.Close()
			return models.CoinClawback{}, fmt.Errorf("coin clawback source is ambiguous")
		}
		remaining := amount
		if kind == "coins.transferred" && (entrySourceId == "" || transfers[entrySourceId] != nil) {
			rows.Close()
			return models.CoinClawback{}, fmt.Errorf("coin transfer allocation identity is missing or repeated")
		}
		for index := range lots {
			if targetReference != "" && lots[index].reference != targetReference || targetTransferId != "" && lots[index].transferId != targetTransferId {
				continue
			}
			spent := min(remaining, lots[index].coins)
			if kind == "coins.transferred" && spent > 0 {
				transfers[entrySourceId] = append(transfers[entrySourceId], allocation{lotIndex: index, coins: spent})
			}
			lots[index].coins -= spent
			remaining -= spent
			if remaining == 0 {
				break
			}
		}
		if remaining != 0 {
			rows.Close()
			return models.CoinClawback{}, fmt.Errorf("coin ledger history does not reconcile")
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return models.CoinClawback{}, err
	}
	if err := rows.Close(); err != nil {
		return models.CoinClawback{}, err
	}
	if targetCredits != sourceCoins {
		return models.CoinClawback{}, fmt.Errorf("coin credit provenance does not reconcile")
	}
	if runningBalance != storedBalance {
		return models.CoinClawback{}, fmt.Errorf("coin ledger balance does not reconcile")
	}
	unspent := int64(0)
	for _, item := range lots {
		if item.purchase {
			unspent += item.coins
		}
	}
	return models.CoinClawback{RecoveredCoins: unspent, ShortfallCoins: sourceCoins - unspent}, nil
}
