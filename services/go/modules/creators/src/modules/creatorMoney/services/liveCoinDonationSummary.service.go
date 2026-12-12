package services

import (
	"context"
	"fmt"
	"sort"

	"entgo.io/ent/dialect/sql"

	"github.com/google/uuid"

	"nantty/modules/creators/src/generated/ent"
	"nantty/modules/creators/src/generated/ent/tiptransaction"
)

type LiveCoinDonationSummary struct {
	LiveId        string         `json:"liveId"`
	DonorCount    int64          `json:"donorCount"`
	DonationCount int64          `json:"donationCount"`
	Coins         int64          `json:"coins"`
	CreatorCoins  int64          `json:"creatorCoins"`
	TopDonors     []LiveTopDonor `json:"topDonors"`
}

type LiveTopDonor struct {
	UserId    string  `json:"userId"`
	Username  string  `json:"username"`
	Name      string  `json:"name"`
	AvatarUrl *string `json:"avatarUrl"`
	Coins     int64   `json:"coins"`
}

const liveTopDonorLimit = 5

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
	donations := func() *ent.TipTransactionQuery {
		return client.TipTransaction.Query().Where(
			tiptransaction.TargetTypeEQ(tiptransaction.TargetTypeLive),
			tiptransaction.TargetID(liveId),
			tiptransaction.CreatorUserID(creatorId),
		)
	}
	var totals []struct {
		DonorCount    int64 `json:"donor_count"`
		DonationCount int64 `json:"count"`
		Coins         int64 `json:"coins"`
		CreatorCoins  int64 `json:"creator_coins"`
	}
	err = donations().Aggregate(ent.Count(), ent.As(func(selector *sql.Selector) string {
		return fmt.Sprintf("COUNT(DISTINCT %s)", selector.C(tiptransaction.FieldSenderUserID))
	}, "donor_count"), ent.As(ent.Sum(tiptransaction.FieldCoins), "coins"), ent.As(ent.Sum(tiptransaction.FieldCreatorCoins), "creator_coins")).Scan(ctx, &totals)
	if err != nil {
		return LiveCoinDonationSummary{}, err
	}
	if len(totals) == 0 {
		return LiveCoinDonationSummary{LiveId: liveId, TopDonors: []LiveTopDonor{}}, nil
	}
	topDonors, err := money.liveTopDonors(ctx, donations())
	if err != nil {
		return LiveCoinDonationSummary{}, err
	}
	return LiveCoinDonationSummary{LiveId: liveId, DonorCount: totals[0].DonorCount, DonationCount: totals[0].DonationCount, Coins: totals[0].Coins, CreatorCoins: totals[0].CreatorCoins, TopDonors: topDonors}, nil
}

func (money CreatorMoney) liveTopDonors(ctx context.Context, donations *ent.TipTransactionQuery) ([]LiveTopDonor, error) {
	var sums []struct {
		SenderUserID string `json:"sender_user_id"`
		Coins        int64  `json:"sum"`
	}
	if err := donations.GroupBy(tiptransaction.FieldSenderUserID).Aggregate(ent.Sum(tiptransaction.FieldCoins)).Scan(ctx, &sums); err != nil {
		return nil, err
	}
	sort.Slice(sums, func(left, right int) bool {
		if sums[left].Coins == sums[right].Coins {
			return sums[left].SenderUserID < sums[right].SenderUserID
		}
		return sums[left].Coins > sums[right].Coins
	})
	sums = sums[:min(len(sums), liveTopDonorLimit)]
	ids := make([]string, 0, len(sums))
	for _, sum := range sums {
		ids = append(ids, sum.SenderUserID)
	}
	users, err := money.Container.Directory.FindUserSummaries(ctx, ids)
	if err != nil {
		return nil, err
	}
	donors := make([]LiveTopDonor, 0, len(sums))
	for _, sum := range sums {
		user := users[sum.SenderUserID]
		donors = append(donors, LiveTopDonor{UserId: sum.SenderUserID, Username: user.Username, Name: user.Name, AvatarUrl: user.AvatarUrl, Coins: sum.Coins})
	}
	return donors, nil
}
