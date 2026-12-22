package ads_test

import (
											"context"
											"testing"

																						"github.com/google/uuid"

																																								"nantty/modules/ads/src/generated/ent/adaccount"
																																											"nantty/modules/ads/src/generated/ent/adimpression"
																													"nantty/modules/ads/src/services"
)

func TestSettlementPreservesPreviouslyAttributedShareDuringHold(t *testing.T) {
																														h := startAdsAgainstFreshSchema(t)
																									ctx := context.Background()
																															client := h.module.Container.Client
																																																																																						account, err := client.AdAccount.Create().SetName("Held creator settlement").SetKind(adaccount.KindPersonal).
																																																																																			SetOwnerUserID(uuid.New()).SetCountryCode("NG").SetCurrency("NGN").SetBalanceMinor(10_000).Save(ctx)
																											if err != nil {
		t.Fatal(err)
	}
																																																																													if err := client.AdImpression.Create().SetID(uuid.Must(uuid.NewV7())).SetServedAt(h.clock.Now()).
																																																																																SetAdID(uuid.New()).SetAdGroupID(uuid.New()).SetCampaignID(uuid.New()).SetAccountID(account.ID).
																																																																													SetUserID("viewer").SetSessionID("held-share").SetPlacement("feed").SetSlotKind("feedPost").
																																																																					SetCurrency("NGN").SetBasis(adimpression.BasisCpm).SetPriceMicros(1_000_000_000).
																																																															SetPctrPpm(0).SetChargeMicros(1_000_000_000).SetCreatorUserID("creator").
																																																																																										SetCreatorShareMicros(400_000_000).SetPlatformShareMicros(600_000_000).Exec(ctx); err != nil {
		t.Fatal(err)
	}
																																																													holds := services.CreatorMonetisationHolds{Client: client, Now: h.clock.Now}
																																																																						if err := holds.Apply(ctx, "creator", false, h.clock.Now()); err != nil {
		t.Fatal(err)
	}
																																																								settlement := services.AdSettlement{Client: client, Now: h.clock.Now}
																																										count, err := settlement.SettlePendingCharges(ctx)
																																																								if err != nil || count != 1 {
		t.Fatalf("settle: %d %v", count, err)
	}
																																											batch, err := client.AdSpendBatch.Query().Only(ctx)
																											if err != nil {
		t.Fatal(err)
	}
																																																																						if batch.CreatorShareMicros != 400_000_000 || batch.PlatformShareMicros != 600_000_000 {
																																																			t.Fatalf("hold changed the attributed split: %+v", batch)
					}
																																															earning, err := client.AdCreatorEarning.Query().Only(ctx)
																																																																				if err != nil || earning.AccruedMicros != 400_000_000 || earning.PostedMinor != 400 {
																																																												t.Fatalf("creator liability was not preserved: %+v %v", earning, err)
					}
																																									count, err = settlement.SettlePendingCharges(ctx)
																																																																			if err != nil || count != 0 {
		t.Fatalf("duplicate settlement: %d %v", count, err)
	}
}
