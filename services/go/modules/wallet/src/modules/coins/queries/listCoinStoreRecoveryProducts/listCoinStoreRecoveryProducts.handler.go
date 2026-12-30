package listcoinstorerecoveryproducts

import (
	"context"

	"nantty/modules/wallet/src/generated/ent/coinpackage"
	"nantty/modules/wallet/src/modules/coins"
	gettoken "nantty/modules/wallet/src/modules/coins/commands/getCoinStoreAccountToken"
)

type Handler struct {
	Application *coins.Application
}

type Result struct {
	ProductIds []string `json:"productIds"`
}

func (handler Handler) Execute(ctx context.Context, platform string) (Result, error) {
	stores := map[string]string{"ios": "apple_iap", "android": "google_play"}
	store, ok := stores[platform]
	if !ok || !handler.Application.Container.Payments.StoreBillingConfigured(store) {
		return Result{}, gettoken.ErrStorePlatformUnsupported
	}
	products, err := handler.Application.Catalog.ListStoreRecoveryProducts(ctx, coinpackage.ClientPlatform(platform))
	if err != nil {
		return Result{}, err
	}
	return Result{ProductIds: products}, nil
}
