package routes

import (
	"net/http"

	"nantty/modules/live/src/container"
	"nantty/modules/live/src/middlewares"
	"nantty/modules/live/src/modules/gifts/controllers"
)

func MountGiftsRoutes(mux *http.ServeMux, deployed *container.Container) {
	controller := controllers.GiftsController{Container: deployed}
	admin := middlewares.Admin(deployed)
	mux.Handle("GET /api/v1/admin/gifts", admin(controller.ListAllGifts))
	mux.Handle("POST /api/v1/admin/gifts", admin(controller.CreateGift))
	mux.Handle("PATCH /api/v1/admin/gifts/{giftId}", admin(controller.UpdateGift))
	mux.Handle("DELETE /api/v1/admin/gifts/{giftId}", admin(controller.RetireGift))
}
