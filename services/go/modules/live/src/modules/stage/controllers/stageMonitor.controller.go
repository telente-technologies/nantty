package controllers

import (
	"net/http"

	"github.com/google/uuid"

	"nantty/modules/live/src/services"
	"nantty/modules/live/src/types"
	"nantty/platform/httpserver"
)

func (controller StageController) IssueMonitorToken(writer http.ResponseWriter, request *http.Request) {
	controller.responder().WithActorAndLive(writer, request, func(actor types.Actor, liveId uuid.UUID) error {
		view, err := services.NewLiveService(controller.Container).IssueStageMonitorToken(request.Context(), actor, liveId)
		if err == nil {
			httpserver.WriteJsonResponse(writer, http.StatusOK, view)
		}
		return err
	})
}
