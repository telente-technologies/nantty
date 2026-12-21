package controllers

import (
	"net/http"

	ledgerutils "nantty/modules/ledger/src/utils"
	listproducts "nantty/modules/wallet/src/modules/coins/queries/listCoinStoreRecoveryProducts"
	"nantty/platform/httpserver"
)

func (controller CoinsController) ListCoinStoreRecoveryProducts(writer http.ResponseWriter, request *http.Request) {
	if _, err := ledgerutils.RequirePrincipal(request); err != nil {
		controller.fail(writer, request, err)
		return
	}
	result, err := listproducts.Handler{Application: controller.Application}.Execute(request.Context(), request.URL.Query().Get("platform"))
	if err != nil {
		controller.fail(writer, request, err)
		return
	}
	writer.Header().Set("Cache-Control", "no-store")
	httpserver.WriteJsonResponse(writer, http.StatusOK, result)
}
