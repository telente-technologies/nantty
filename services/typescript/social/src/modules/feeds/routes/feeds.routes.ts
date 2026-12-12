import type { HttpRouter } from "@nantty/fastify-platform";

import type { createFeedsController } from "../controllers/feeds.controller.js";

export function registerFeedsRoutes(router: HttpRouter, controller: ReturnType<typeof createFeedsController>): void {
  router.get("/api/v1/feeds/for-you", controller.forYou);
  router.get("/api/v1/feeds/popular", controller.popular);
  router.get("/api/v1/feeds/following", controller.following);
  router.get("/api/v1/feeds/suggested-clips", controller.suggestedClips);
  router.get("/api/v1/clips", controller.clips);
  router.post("/api/v1/feeds/feedback", controller.feedback);
  router.post("/api/v1/feeds/topic-feedback", controller.topicFeedback);
  router.post("/api/v1/feeds/interactions", controller.interaction);
  router.post("/api/v1/feeds/interactions/batch", controller.interactionBatch);
}
