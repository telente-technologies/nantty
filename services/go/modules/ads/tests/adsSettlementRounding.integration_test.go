package ads_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"nantty/modules/ads/src/generated/ent/adaccount"
	"nantty/modules/ads/src/generated/ent/adimpression"
	"nantty/modules/ads/src/services"
)

func TestShortfallAllocationRetainsRoundingResidual(t *testing.T) {
	h := startAdsAgainstFreshSchema(t)
	ctx := context.Background()
	client := h.module.Container.Client
	account, err := client.AdAccount.Create().SetName("Rounding").SetKind(adaccount.KindPersonal).SetOwnerUserID(uuid.New()).
		SetCountryCode("NG").SetCurrency("NGN").SetBalanceMinor(1).Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		err := client.AdImpression.Create().SetID(uuid.Must(uuid.NewV7())).SetServedAt(h.clock.Now()).SetAdID(uuid.New()).SetAdGroupID(uuid.New()).SetCampaignID(uuid.New()).
			SetAccountID(account.ID).SetUserID("viewer").SetSessionID("rounding").SetPlacement("feed").SetSlotKind("feedPost").SetCurrency("NGN").SetBasis(adimpression.BasisCpm).
			SetPriceMicros(1_000_000).SetPctrPpm(0).SetChargeMicros(1_000_000).SetCreatorUserID(uuid.NewString()).SetCreatorShareMicros(500_000).SetPlatformShareMicros(500_000).Exec(ctx)
		if err != nil {
			t.Fatal(err)
		}
	}
	count, err := (services.AdSettlement{Client: client, Now: h.clock.Now}).SettlePendingCharges(ctx)
	if err != nil || count != 3 {
		t.Fatalf("settlement: %d %v", count, err)
	}
	batch, err := client.AdSpendBatch.Query().Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if batch.CreatorShareMicros != 499_998 || batch.PlatformShareMicros != 500_002 {
		t.Fatalf("collected share must retain rounding residual: %+v", batch)
	}
}
