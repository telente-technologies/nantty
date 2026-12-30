package ads_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"nantty/modules/ads/src/generated/ent/adaccount"
	"nantty/modules/ads/src/generated/ent/adimpression"
	"nantty/modules/ads/src/services"
)

func TestSettlementRejectsForeignCurrencyImpression(t *testing.T) {
	h := startAdsAgainstFreshSchema(t)
	ctx := context.Background()
	client := h.module.Container.Client
	account, err := client.AdAccount.Create().SetName("Currency mismatch").SetKind(adaccount.KindPersonal).
		SetOwnerUserID(uuid.New()).SetCountryCode("NG").SetCurrency("NGN").SetBalanceMinor(10_000).Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	impression, err := client.AdImpression.Create().SetID(uuid.Must(uuid.NewV7())).SetServedAt(h.clock.Now()).
		SetAdID(uuid.New()).SetAdGroupID(uuid.New()).SetCampaignID(uuid.New()).SetAccountID(account.ID).
		SetUserID("viewer").SetSessionID("currency-mismatch").SetPlacement("feed").SetSlotKind("feedPost").
		SetCurrency("USD").SetBasis(adimpression.BasisCpm).SetPriceMicros(1_000_000_000).
		SetPctrPpm(0).SetChargeMicros(1_000_000_000).SetCreatorUserID("creator").
		SetCreatorShareMicros(400_000_000).SetPlatformShareMicros(600_000_000).Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	count, err := (services.AdSettlement{Client: client, Now: h.clock.Now}).SettlePendingCharges(ctx)
	if err == nil || count != 0 {
		t.Fatalf("expected rejected settlement: %d %v", count, err)
	}
	updated, err := client.AdAccount.Get(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.BalanceMinor != 10_000 {
		t.Fatalf("balance changed: %d", updated.BalanceMinor)
	}
	pending, err := client.AdImpression.Get(ctx, impression.ID)
	if err != nil {
		t.Fatal(err)
	}
	if pending.SettlementBatchID != nil {
		t.Fatal("impression was settled")
	}
}
