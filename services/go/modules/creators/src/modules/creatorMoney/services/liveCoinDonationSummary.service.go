package services

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"

	"github.com/google/uuid"

	"nantty/modules/creators/src/generated/ent"
	"nantty/modules/creators/src/generated/ent/tiptransaction"
)

type LiveCoinDonationSummary struct {
	LiveId        string `json:"liveId"`
	DonorCount    int64  `json:"donorCount"`
	DonationCount int64  `json:"donationCount"`
	Coins         int64  `json:"coins"`
	CreatorCoins  int64  `json:"creatorCoins"`
}

func (money CreatorMoney) LiveCoinDonationSummary(ctx context.Context, creatorId, liveId string) (LiveCoinDonationSummary, error) {
	if _, err := uuid.Parse(liveId); err != nil {
		return LiveCoinDonationSummary{}, ErrTipTargetNotFound
	}
	live, found, err := money.Container.Directory.FindLive(ctx, liveId)
	if err != nil {
		return LiveCoinDonationSummary{}, err
	}
	if !found || live.HostId != creatorId {
		return LiveCoinDonationSummary{}, ErrTipTargetNotFound
	}
	client := money.Container.Client(money.Container.Resources.Database)
	var totals []struct {
		DonorCount    int64 `json:"donor_count"`
		DonationCount int64 `json:"count"`
		Coins         int64 `json:"coins"`
		CreatorCoins  int64 `json:"creator_coins"`
	}
	err = client.TipTransaction.Query().Where(
		tiptransaction.TargetTypeEQ(tiptransaction.TargetTypeLive),
		tiptransaction.TargetID(liveId),
		tiptransaction.CreatorUserID(creatorId),
	).Aggregate(ent.Count(), ent.As(func(selector *sql.Selector) string {
		return fmt.Sprintf("COUNT(DISTINCT %s)", selector.C(tiptransaction.FieldSenderUserID))
	}, "donor_count"), ent.As(ent.Sum(tiptransaction.FieldCoins), "coins"), ent.As(ent.Sum(tiptransaction.FieldCreatorCoins), "creator_coins")).Scan(ctx, &totals)
	if err != nil {
		return LiveCoinDonationSummary{}, err
	}
	if len(totals) == 0 {
		return LiveCoinDonationSummary{LiveId: liveId}, nil
	}
	return LiveCoinDonationSummary{LiveId: liveId, DonorCount: totals[0].DonorCount, DonationCount: totals[0].DonationCount, Coins: totals[0].Coins, CreatorCoins: totals[0].CreatorCoins}, nil
}
