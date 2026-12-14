package routes

import (
	"net/http"

	"nantty/modules/catalog/src/container"
	"nantty/modules/catalog/src/middlewares"
	"nantty/modules/catalog/src/modules/internalSources/controllers"
)

func MountInternalSourcesRoutes(mux *http.ServeMux, deployed *container.Container) {
	controller := controllers.InternalSourcesController{Container: deployed}
	internal := middlewares.RequireInternalToken(deployed)
	mux.Handle("GET /api/v1/internal/search-sources/{collection}/{id}", internal(controller.GetSearchSource))
	mux.Handle("GET /api/v1/internal/moderation/targets/{type}/{id}", internal(controller.GetModerationTarget))
	mux.Handle("GET /api/v1/internal/audience-sources/stores/{storeId}/visitors", internal(controller.ListStoreVisitors))
	mux.Handle("GET /internal/v1/stores/{storeId}/members/{userId}", internal(controller.GetStoreMembership))
	mux.Handle("GET /internal/v1/stores/{storeId}/owner", internal(controller.GetStoreOwner))
	mux.Handle("POST /internal/v1/stores/{storeId}/products/ownership", internal(controller.ResolveProductOwnership))
	mux.Handle("GET /api/v1/internal/ownership/{kind}/{id}", internal(controller.GetDestinationOwnership))
}
