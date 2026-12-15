import { conflict, notFound, unprocessable } from "../../../../errors/social.error.js";
import { buildExcerpt, resolveEventActor } from "../../../../events/actor.event.js";
import { socialEventTypes } from "../../../../events/eventTypes.event.js";
import { appendDomainEventsToOutbox, type DomainEventInput } from "../../../../events/outbox.event.js";
import type { Prisma } from "../../../../generated/prisma/client.js";
import type { Handler, HandlerContext } from "../../../../types/handlerContext.type.js";
import { prepareMentionsForWrite } from "../../../mentions/services/mentionWrite.service.js";
import type { MentionEntity } from "../../../mentions/models/mention.model.js";
import type { PostView } from "../../models/post.model.js";
import { postRepository } from "../../repositories/post.repository.js";
import { buildPostViews } from "../../services/postView.service.js";
import type { EditFeedPostCommand } from "./editFeedPost.command.js";

const editHistoryLifetimeMs = 30 * 24 * 60 * 60_000;

function mentionsInText(value: Prisma.JsonValue, text: string): MentionEntity[] {
  if (!Array.isArray(value)) return [];
  const result: MentionEntity[] = [];
  let cursor = 0;
  for (const valueItem of value) {
    if (valueItem === null || Array.isArray(valueItem) || typeof valueItem !== "object") continue;
    const item = valueItem as Record<string, Prisma.JsonValue>;
    const username = typeof item.username === "string" ? item.username : null;
    const token = item.type === "all" ? "@all" : username === null ? null : `@${username}`;
    if (token === null) continue;
    let start = text.indexOf(token, cursor);
    while (start >= 0 && /[\p{L}\p{N}_]/u.test(text[start + token.length] ?? "")) start = text.indexOf(token, start + 1);
    if (start < 0) continue;
    if (item.type === "all") result.push({ type: "all", start, length: token.length });
    else if (typeof item.userId === "string" && username !== null) result.push({ userId: item.userId, username, start, length: token.length });
    cursor = start + token.length;
  }
  return result;
}

export function createEditFeedPostHandler(context: HandlerContext): Handler<EditFeedPostCommand, PostView> {
  return async ({ actorId, postId, text }) => {
    const post = await postRepository.findByIdIncludingHidden(context.database.client, postId);
    if (post === null) throw notFound("POST_NOT_FOUND", "Post not found.");
    if (post.authorId !== actorId) throw notFound("POST_NOT_FOUND", "Post not found.");
    if (post.kind !== "post" || post.isQuote || post.resharedFromId !== null) throw unprocessable("FEED_POST_ONLY", "Only original feed posts can be edited. Reels and reshared posts cannot be edited.");
    if (post.publicationState !== "published" || post.deletedAt !== null) throw conflict("POST_NOT_EDITABLE", "This post can no longer be edited.");
    if (text.trim().length === 0 && post.media.length === 0) throw unprocessable("POST_EMPTY", "Write something or add media.");
    if (text === post.text) return (await buildPostViews(context, actorId, [post]))[0] as PostView;
    const mentionResult = await prepareMentionsForWrite(context, { surface: "post", authorId: actorId, text, entities: mentionsInText(post.mentions, text) });
    const existingMentionIds = new Set(mentionsInText(post.mentions, post.text).flatMap((mention) => ("userId" in mention ? [mention.userId] : [])));
    const newMentionIds = mentionResult.userIdsToNotify.filter((userId) => !existingMentionIds.has(userId));
    const eventActor = newMentionIds.length === 0 ? undefined : await resolveEventActor(context.directory, actorId);
    const now = context.clock.now();
    const updated = await context.database.transaction(async (transaction) => {
      const row = await postRepository.updateFeedText(transaction, postId, actorId, post.text, text, mentionResult.entities as unknown as Prisma.InputJsonValue, now, new Date(now.getTime() + editHistoryLifetimeMs));
      if (row === null) throw conflict("POST_CHANGED", "This post changed elsewhere. Refresh it and try again.");
      const events: DomainEventInput[] = [{ eventType: socialEventTypes.postUpdated, subject: postId, occurredAt: now, data: { postId, authorId: actorId, kind: "post", text, mediaIds: row.media.map((media) => media.mediaId), contentEditedAt: now.toISOString() } as Prisma.InputJsonValue }];
      if (eventActor !== undefined) {
        for (const userId of newMentionIds) events.push({ eventType: socialEventTypes.mentionCreated, subject: postId, occurredAt: now, data: { recipientUserId: userId, mentionedUserId: userId, actor: eventActor, authorId: actorId, surface: "post", postId, excerpt: buildExcerpt(text), url: `/post/${postId}` } as Prisma.InputJsonValue });
      }
      await appendDomainEventsToOutbox(transaction, events);
      return row;
    });
    const preview = updated.media.length === 0 && context.linkPreviews !== undefined ? await context.linkPreviews.attachLinkPreviewToPost(postId, text).catch(() => null) : null;
    const row = preview === null ? updated : { ...updated, linkPreview: preview as unknown as Prisma.JsonValue };
    return (await buildPostViews(context, actorId, [row]))[0] as PostView;
  };
}
