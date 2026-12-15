import { conflict, forbidden, notFound, unprocessable } from "../../../../errors/social.error.js";
import { socialEventTypes } from "../../../../events/eventTypes.event.js";
import { appendDomainEventsToOutbox } from "../../../../events/outbox.event.js";
import type { Handler, HandlerContext } from "../../../../types/handlerContext.type.js";
import type { PostView } from "../../models/post.model.js";
import { postRepository } from "../../repositories/post.repository.js";
import { buildPostViews } from "../../services/postView.service.js";
import type { EditFeedPostCommand } from "./editFeedPost.command.js";

const editHistoryLifetimeMs = 30 * 24 * 60 * 60_000;

export function createEditFeedPostHandler(context: HandlerContext): Handler<EditFeedPostCommand, PostView> {
  return async ({ actorId, postId, text }) => {
    const post = await postRepository.findById(context.database.client, postId);
    if (post === null) throw notFound("POST_NOT_FOUND", "Post not found.");
    if (post.authorId !== actorId) throw forbidden("NOT_POST_AUTHOR", "Only the author can edit this post.");
    if (post.kind !== "post" || post.isQuote || post.resharedFromId !== null) throw unprocessable("FEED_POST_ONLY", "Only original feed posts can be edited. Reels and reshared posts cannot be edited.");
    if (post.publicationState !== "published" || post.deletedAt !== null) throw conflict("POST_NOT_EDITABLE", "This post can no longer be edited.");
    if (text.trim().length === 0 && post.media.length === 0) throw unprocessable("EMPTY_POST", "Add text or media before saving this post.");
    if (text === post.text) return (await buildPostViews(context, actorId, [post]))[0] as PostView;
    const now = context.clock.now();
    const updated = await context.database.transaction(async (transaction) => {
      const row = await postRepository.updateFeedText(transaction, postId, actorId, post.text, text, now, new Date(now.getTime() + editHistoryLifetimeMs));
      if (row === null) throw conflict("POST_CHANGED", "This post changed elsewhere. Refresh it and try again.");
      await appendDomainEventsToOutbox(transaction, [{ eventType: socialEventTypes.postUpdated, subject: postId, occurredAt: now, data: { postId, authorId: actorId, kind: "post", contentEditedAt: now.toISOString() } }]);
      return row;
    });
    return (await buildPostViews(context, actorId, [updated]))[0] as PostView;
  };
}
