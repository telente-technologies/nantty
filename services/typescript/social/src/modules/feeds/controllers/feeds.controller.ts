import type { Handler } from "../../../types/handlerContext.type.js";
import type { Page } from "../../../types/pagination.type.js";
import { clampPageSize } from "../../../utils/cursor.util.js";
import type { RouteFactory } from "../../../utils/route.util.js";
import type { PostView } from "../../posts/models/post.model.js";
import type { RecordFeedInteractionCommand } from "../commands/recordFeedInteraction/recordFeedInteraction.command.js";
import type { FeedInteractionBatchResult, RecordFeedInteractionBatchCommand } from "../commands/recordFeedInteractionBatch/recordFeedInteractionBatch.command.js";
import type { RecordFeedFeedbackCommand } from "../commands/recordFeedFeedback/recordFeedFeedback.command.js";
import type { RecordTopicFeedbackCommand, TopicFeedbackResult } from "../commands/recordTopicFeedback/recordTopicFeedback.command.js";
import type { GetForYouFeedQuery } from "../queries/getForYouFeed/getForYouFeed.query.js";
import type { GetFollowingFeedQuery } from "../queries/getFollowingFeed/getFollowingFeed.query.js";
import type { GetPopularFeedQuery } from "../queries/getPopularFeed/getPopularFeed.query.js";
import type { ListClipsQuery } from "../queries/listClips/listClips.query.js";
import { badRequest } from "../../../errors/social.error.js";
import { clipsQuerySchema, feedInteractionBatchBodySchema, feedInteractionBodySchema, feedbackBodySchema, feedQuerySchema, followingFeedQuerySchema, resolveFeedbackKind, topicFeedbackBodySchema } from "../validators/feeds.validator.js";

export interface FeedsHandlers {
  readonly getForYouFeed: Handler<GetForYouFeedQuery, Page<PostView>>;
  readonly getFollowingFeed: Handler<GetFollowingFeedQuery, Page<PostView>>;
  readonly getPopularFeed: Handler<GetPopularFeedQuery, Page<PostView>>;
  readonly listClips: Handler<ListClipsQuery, Page<PostView>>;
  readonly recordFeedFeedback: Handler<RecordFeedFeedbackCommand, void>;
  readonly recordTopicFeedback: Handler<RecordTopicFeedbackCommand, TopicFeedbackResult>;
  readonly recordFeedInteraction: Handler<RecordFeedInteractionCommand, void>;
  readonly recordFeedInteractionBatch: Handler<RecordFeedInteractionBatchCommand, FeedInteractionBatchResult>;
}

export function createFeedsController(route: RouteFactory, handlers: FeedsHandlers) {
  return {
    forYou: route({ authentication: "optional", query: feedQuerySchema }, ({ principal, query }) => handlers.getForYouFeed({ viewerId: principal?.accountId, topicId: query.topicId, cursor: query.cursor, limit: clampPageSize(query.limit, 10) })),
    popular: route({ authentication: "optional", query: feedQuerySchema }, ({ principal, query }) => handlers.getPopularFeed({ viewerId: principal?.accountId, cursor: query.cursor, limit: clampPageSize(query.limit, 10) })),
    following: route({ authentication: "required", query: followingFeedQuerySchema }, ({ principal, query }) => handlers.getFollowingFeed({ viewerId: principal.accountId, kinds: ["post", "clip"], cursor: query.cursor, limit: clampPageSize(query.limit, 10) })),
    clips: route({ authentication: "optional", query: clipsQuerySchema }, ({ principal, query }) => handlers.listClips({ viewerId: principal?.accountId, tab: query.tab ?? "forYou", cursor: query.cursor, limit: clampPageSize(query.limit, 10) })),
    suggestedClips: route({ authentication: "optional" }, async ({ principal }) => {
      const page = await handlers.listClips({ viewerId: principal?.accountId, tab: "forYou", cursor: undefined, limit: 12 });
      return page.data.filter((clip) => clip.sponsored === null).map((clip) => ({ id: clip.id, thumbnailUrl: clip.media[0]?.posterUrl ?? clip.media[0]?.url ?? null }));
    }),
    feedback: route({ authentication: "required", body: feedbackBodySchema }, ({ principal, body }) => {
      const kind = resolveFeedbackKind(body);
      if (kind === undefined) throw badRequest("FEEDBACK_KIND_REQUIRED", "Send the feedback kind.");
      return handlers.recordFeedFeedback({ userId: principal.accountId, postId: body.postId, kind });
    }),
    topicFeedback: route({ authentication: "required", body: topicFeedbackBodySchema }, ({ principal, body }) => handlers.recordTopicFeedback({ userId: principal.accountId, postId: body.postId, topic: body.topic, sentiment: body.sentiment })),
    interaction: route({ authentication: "required", body: feedInteractionBodySchema }, ({ principal, body }) => handlers.recordFeedInteraction({ ...body, viewerId: principal.accountId })),
    interactionBatch: route({ authentication: "required", body: feedInteractionBatchBodySchema }, ({ principal, body }) => handlers.recordFeedInteractionBatch({ viewerId: principal.accountId, events: body.events })),
  };
}
