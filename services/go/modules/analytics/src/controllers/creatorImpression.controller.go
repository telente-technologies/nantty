package controllers

import (
	"errors"
	"net/http"

	"nantty/modules/analytics/src/store"
	"nantty/modules/analytics/src/types"
	"nantty/platform/httpserver"
)

func (controller AnalyticsController) IngestCreatorImpression(writer http.ResponseWriter, request *http.Request) {
	var event types.CreatorImpressionObservation
	if err := httpserver.DecodeJsonBodyRejectingUnknownFields(writer, request, &event); err != nil {
		httpserver.WriteErrorResponse(writer, request, controller.Logger, err)
		return
	}
	inserted, err := controller.Service.RecordCreatorImpression(request.Context(), event)
	if errors.Is(err, store.ErrImpressionConflict) {
		err = httpserver.NewApiError(http.StatusConflict, "IMPRESSION_EVENT_CONFLICT", "Source event ID was reused with different data.")
	}
	if err != nil {
		httpserver.WriteErrorResponse(writer, request, controller.Logger, err)
		return
	}
	httpserver.WriteJsonResponse(writer, http.StatusAccepted, map[string]bool{"inserted": inserted})
}
