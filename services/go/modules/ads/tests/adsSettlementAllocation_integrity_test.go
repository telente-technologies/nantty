package ads_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"nantty/modules/ads/src/generated/ent/adaccount"
	"nantty/modules/ads/src/generated/ent/adimpression"
	"nantty/modules/ads/src/services"
)

func TestSettlementRejectsInvalidRevenueAllocations(t *testing.T) {
	for _, scenario := range []string{"missing_creator", "overflow", "carry_overflow"} {
		t.Run(scenario, func(t *testing.T) {
			h := startAdsAgainstFreshSchema(t)
			ctx := context.Background()
			client := h.module.Container.Client
			builder := client.AdAccount.Create().SetName("Allocation").SetKind(adaccount.KindPersonal).SetOwnerUserID(uuid.New()).
				SetCountryCode("NG").SetCurrency("NGN").SetBalanceMinor(1)
			if scenario == "carry_overflow" {
				builder.SetSpendCarryMicros(1)
			}
			account, err := builder.Save(ctx)
			if err != nil {
				t.Fatal(err)
			}
			count := 1
			if scenario == "overflow" {
				count = 2
			}
			for range count {
				charge, creator, platform, creatorID := int64(100), int64(40), int64(60), uuid.NewString()
				switch scenario {
				case "missing_creator":
					creatorID = ""
				case "overflow", "carry_overflow":
					charge, creator, platform = int64(1<<63-1), 0, int64(1<<63-1)
				}
				err := client.AdImpression.Create().SetID(uuid.Must(uuid.NewV7())).SetServedAt(h.clock.Now()).SetAdID(uuid.New()).SetAdGroupID(uuid.New()).SetCampaignID(uuid.New()).
					SetAccountID(account.ID).SetUserID("viewer").SetSessionID("allocation").SetPlacement("feed").SetSlotKind("feedPost").SetCurrency("NGN").SetBasis(adimpression.BasisCpm).
					SetPriceMicros(100).SetPctrPpm(0).SetChargeMicros(charge).SetCreatorUserID(creatorID).SetCreatorShareMicros(creator).SetPlatformShareMicros(platform).Exec(ctx)
				if err != nil {
					t.Fatal(err)
				}
			}
			settled, err := (services.AdSettlement{Client: client, Now: h.clock.Now}).SettlePendingCharges(ctx)
			if err == nil || settled != 0 {
				t.Fatalf("invalid allocation settled: %d, %v", settled, err)
			}
			batches, err := client.AdSpendBatch.Query().Count(ctx)
			if err != nil || batches != 0 {
				t.Fatalf("invalid allocation created batch: %d, %v", batches, err)
			}
		})
	}
}
