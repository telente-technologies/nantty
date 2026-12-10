import type { HttpRouter } from "@nantty/fastify-platform";
import type { createAccountControlsController } from "../controllers/accountControls.controller.js";

export function registerAccountControlsRoutes(router: HttpRouter, controller: ReturnType<typeof createAccountControlsController>): void {
  router.get("/api/v1/users/:userId/mute", controller.getMuteStatus);
  router.put("/api/v1/users/:userId/mute", controller.mute);
  router.delete("/api/v1/users/:userId/mute", controller.unmute);
  router.get("/api/v1/users/me/lists", controller.list);
  router.post("/api/v1/users/me/lists", controller.createList);
  router.put("/api/v1/users/me/lists/:listId/members/:accountId", controller.addMember);
  router.delete("/api/v1/users/me/lists/:listId/members/:accountId", controller.removeMember);
}
