package controllers

import (
	"net/http"

	"nantty/modules/catalog/src/generated/ent"
	"nantty/modules/catalog/src/utils"
	"nantty/platform/httpserver"
)

func (controller InternalSourcesController) GetStoreOwner(writer http.ResponseWriter, request *http.Request) {
	storeId, err := utils.PathIdentifier(request, "storeId")
	if err != nil {
		controller.respond(writer, request, nil, err)
		return
	}
	store, err := controller.Container.Client.Store.Get(request.Context(), storeId)
	if ent.IsNotFound(err) {
		controller.respond(writer, request, nil, httpserver.ErrNotFound)
		return
	}
	if err != nil {
		controller.respond(writer, request, nil, err)
		return
	}
	controller.respond(writer, request, map[string]any{"storeId": store.ID.String(), "ownerAccountId": store.OwnerAccountID.String()}, nil)
}
