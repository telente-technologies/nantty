import type { HttpRouter } from "@nantty/fastify-platform";

import type { HandlerContext } from "../../types/handlerContext.type.js";
import type { RouteFactory } from "../../utils/route.util.js";
import { createRecordFeedInteractionHandler } from "./commands/recordFeedInteraction/recordFeedInteraction.handler.js";
import { createRecordFeedInteractionBatchHandler } from "./commands/recordFeedInteractionBatch/recordFeedInteractionBatch.handler.js";
import { createRecordFeedFeedbackHandler } from "./commands/recordFeedFeedback/recordFeedFeedback.handler.js";
import { createRecordTopicFeedbackHandler } from "./commands/recordTopicFeedback/recordTopicFeedback.handler.js";
import { createFeedsController } from "./controllers/feeds.controller.js";
import { createGetFollowingFeedHandler } from "./queries/getFollowingFeed/getFollowingFeed.handler.js";
import { createGetForYouFeedHandler } from "./queries/getForYouFeed/getForYouFeed.handler.js";
import { createGetPopularFeedHandler } from "./queries/getPopularFeed/getPopularFeed.handler.js";
import { createListClipsHandler } from "./queries/listClips/listClips.handler.js";
import { registerFeedsRoutes } from "./routes/feeds.routes.js";

export function mountFeedsModule(router: HttpRouter, route: RouteFactory, context: HandlerContext): void {
  const recordFeedInteraction = createRecordFeedInteractionHandler(context);
  registerFeedsRoutes(router, createFeedsController(route, {
    getForYouFeed: createGetForYouFeedHandler(context),
    getFollowingFeed: createGetFollowingFeedHandler(context),
    getPopularFeed: createGetPopularFeedHandler(context),
    listClips: createListClipsHandler(context),
    recordFeedFeedback: createRecordFeedFeedbackHandler(context),
    recordTopicFeedback: createRecordTopicFeedbackHandler(context),
    recordFeedInteraction,
    recordFeedInteractionBatch: createRecordFeedInteractionBatchHandler(recordFeedInteraction),
  }));
}
