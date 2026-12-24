package payments_test

import (
	service "nantty/modules/payments/src/modules/gateway/services"
	"testing"

	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/storepurchase"
	"nantty/modules/payments/src/interfaces"
)

func TestMatchesVerifiedStoreReplay(t *testing.T) {
	purchase := &ent.StorePurchase{
		Status: storepurchase.StatusVerified, Purpose: "coins", ProductID: "sku",
		OriginalTransactionID: "original", Environment: "sandbox",
	}
	verified := interfaces.VerifiedStorePurchase{ProductId: "sku", OriginalTransactionId: "original", Environment: "sandbox"}
	if !service.MatchesVerifiedStoreReplay(purchase, "coins", verified) {
		t.Fatal("matching replay rejected")
	}
	for _, tc := range []struct {
		name   string
		change func(*ent.StorePurchase)
	}{
		{"purpose", func(p *ent.StorePurchase) { p.Purpose = "other" }},
		{"product", func(p *ent.StorePurchase) { p.ProductID = "other" }},
		{"original", func(p *ent.StorePurchase) { p.OriginalTransactionID = "other" }},
		{"environment", func(p *ent.StorePurchase) { p.Environment = "production" }},
		{"refunded", func(p *ent.StorePurchase) { p.Status = storepurchase.StatusRefunded }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			copy := *purchase
			tc.change(&copy)
			if service.MatchesVerifiedStoreReplay(&copy, "coins", verified) {
				t.Fatal("incompatible replay accepted")
			}
		})
	}
}
