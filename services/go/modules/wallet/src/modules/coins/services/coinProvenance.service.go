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
		COALESCE(e.metadata->>'coinPurchaseId', ''), l.direction, l.amount_minor, l.balance_after_minor,
		COALESCE(account_order.account_version, 0) FROM `+lines+` l
		JOIN `+entries+` e ON e.id = l.entry_id
		LEFT JOIN `+pgx.Identifier{schema, "journal_line_account_order"}.Sanitize()+` account_order
			ON account_order.line_id = l.id AND account_order.account_id = l.account_id AND account_order.line_number = l.line_number
		WHERE l.account_id = $1 ORDER BY account_order.account_version, account_order.line_number`, accountId)
	if err != nil {
		return models.CoinClawback{}, err
	}
	type lot struct {
		reference  string
		transferId string
		purchase   bool
		coins      int64
	}
	type lotAllocation struct {
		index int
		coins int64
	}
	lots := []lot{}
	transferAllocations := map[string][]lotAllocation{}
	targetCredits := int64(0)
	runningBalance := int64(0)
	for rows.Next() {
		var reference, kind, entrySourceId, targetReference, targetTransferId, purchaseId, direction string
		var amount, balanceAfter, accountVersion int64
		if err := rows.Scan(&reference, &kind, &entrySourceId, &targetReference, &targetTransferId, &purchaseId, &direction, &amount, &balanceAfter, &accountVersion); err != nil {
			rows.Close()
			return models.CoinClawback{}, err
		}
		if amount <= 0 || accountVersion <= 0 {
			rows.Close()
			return models.CoinClawback{}, fmt.Errorf("coin ledger posting is missing a valid account sequence or amount")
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
				allocations := transferAllocations[targetTransferId]
				restored := int64(0)
				for _, allocation := range allocations {
					if allocation.index < 0 || allocation.index >= len(lots) || restored > amount-allocation.coins {
						rows.Close()
						return models.CoinClawback{}, fmt.Errorf("coin transfer reversal provenance does not reconcile")
					}
					lots[allocation.index].coins += allocation.coins
					restored += allocation.coins
				}
				if restored != amount {
					rows.Close()
					return models.CoinClawback{}, fmt.Errorf("coin transfer reversal provenance does not reconcile")
				}
				continue
			}
			isSource := reference == sourceReference || entrySourceId == sourceId
			lots = append(lots, lot{reference: reference, transferId: entrySourceId, purchase: isSource, coins: amount})
			if isSource {
				targetCredits += amount
			}
			continue
		}
		// Older clawbacks predate explicit source metadata; their kind and
		// reference (or chargeback purchase ID) still identify the source.
		if targetReference == "" && targetTransferId == "" {
			switch kind {
			case "coins.refundClawedBack":
				targetReference = "coin-purchase:" + strings.TrimPrefix(reference, "coin-purchase-refund:")
				if !strings.HasPrefix(reference, "coin-purchase-refund:") {
					targetReference = ""
				}
			case "coins.purchaseReversed":
				if strings.HasPrefix(reference, "coin-purchase-reversal:") {
					targetReference = "coin-purchase:" + strings.TrimPrefix(reference, "coin-purchase-reversal:")
				}
			case "coins.purchaseChargebackLost":
				if purchaseId != "" {
					targetReference = "coin-purchase:" + purchaseId
				}
			case "coins.transferReversed":
				if strings.HasPrefix(reference, "coin-transfer-reversal:") {
					targetTransferId = strings.TrimPrefix(reference, "coin-transfer-reversal:")
				}
			}
			if (kind == "coins.refundClawedBack" || kind == "coins.purchaseReversed" || kind == "coins.purchaseChargebackLost" || kind == "coins.transferReversed") && targetReference == "" && targetTransferId == "" {
				rows.Close()
				return models.CoinClawback{}, fmt.Errorf("coin clawback source is missing")
			}
		}
		if targetReference != "" && targetTransferId != "" {
			rows.Close()
			return models.CoinClawback{}, fmt.Errorf("coin clawback source is ambiguous")
		}
		remaining := amount
		allocations := []lotAllocation{}
		for index := range lots {
			if targetReference != "" && lots[index].reference != targetReference || targetTransferId != "" && lots[index].transferId != targetTransferId {
				continue
			}
			spent := min(remaining, lots[index].coins)
			lots[index].coins -= spent
			if kind == "coins.transferred" && entrySourceId != "" {
				allocations = append(allocations, lotAllocation{index: index, coins: spent})
			}
			remaining -= spent
			if remaining == 0 {
				break
			}
		}
		if remaining != 0 {
			rows.Close()
			return models.CoinClawback{}, fmt.Errorf("coin ledger history does not reconcile")
		}
		if kind == "coins.transferred" && entrySourceId != "" {
			transferAllocations[entrySourceId] = allocations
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
