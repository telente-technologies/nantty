import { beforeEach, describe, expect, it, vi } from "vitest";

const repository = vi.hoisted(() => ({ findByIdIncludingHidden: vi.fn(), updateFeedText: vi.fn(), listVisibleEditHistory: vi.fn() }));
const viewBuilder = vi.hoisted(() => ({ buildPostViews: vi.fn() }));
const outbox = vi.hoisted(() => ({ appendDomainEventsToOutbox: vi.fn() }));

vi.mock("../../src/modules/posts/repositories/post.repository.js", () => ({ postRepository: repository }));
vi.mock("../../src/modules/posts/services/postView.service.js", () => viewBuilder);
vi.mock("../../src/events/outbox.event.js", () => outbox);

import { createEditFeedPostHandler } from "../../src/modules/posts/commands/editFeedPost/editFeedPost.handler.js";
import type { HandlerContext } from "../../src/types/handlerContext.type.js";

const authorId = "0192f0a0-0000-7000-8000-000000000001";
const otherId = "0192f0a0-0000-7000-8000-000000000002";
const postId = "0192f0a0-0000-7000-8000-000000000003";
const now = new Date("2026-12-15T12:00:00.000Z");
const post = { id: postId, authorId, kind: "post", text: "before", mentions: [], isQuote: false, resharedFromId: null, publicationState: "published", deletedAt: null, media: [] };

function context(): HandlerContext {
  const database = { client: {}, transaction: (callback: (transaction: object) => Promise<unknown>) => callback({}) };
  return { database, clock: { now: () => now } } as unknown as HandlerContext;
}

describe("feed post editing", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    repository.findByIdIncludingHidden.mockResolvedValue(post);
    repository.updateFeedText.mockResolvedValue({ ...post, text: "after", contentEditedAt: now });
    viewBuilder.buildPostViews.mockResolvedValue([{ ...post, text: "after", contentEditedAt: now.toISOString() }]);
  });

  it("stores the prior text for 30 days and returns the updated post", async () => {
    const result = await createEditFeedPostHandler(context())({ actorId: authorId, postId, text: "after" });
    const expiresAt = repository.updateFeedText.mock.calls[0]?.[7] as Date;
    expect(expiresAt.getTime() - now.getTime()).toBe(30 * 24 * 60 * 60_000);
    expect(repository.updateFeedText).toHaveBeenCalledWith(expect.anything(), postId, authorId, "before", "after", [], now, expiresAt);
    expect(outbox.appendDomainEventsToOutbox).toHaveBeenCalledOnce();
    expect(result.text).toBe("after");
  });

  it("does not allow another author to edit the post", async () => {
    await expect(createEditFeedPostHandler(context())({ actorId: otherId, postId, text: "after" })).rejects.toMatchObject({ status: 404, code: "POST_NOT_FOUND" });
    expect(repository.updateFeedText).not.toHaveBeenCalled();
  });

  it("does not allow Reels, quotes, or reshared posts to be edited", async () => {
    repository.findByIdIncludingHidden.mockResolvedValueOnce({ ...post, kind: "clip" });
    await expect(createEditFeedPostHandler(context())({ actorId: authorId, postId, text: "after" })).rejects.toMatchObject({ status: 422, code: "FEED_POST_ONLY" });
    repository.findByIdIncludingHidden.mockResolvedValueOnce({ ...post, isQuote: true, resharedFromId: otherId });
    await expect(createEditFeedPostHandler(context())({ actorId: authorId, postId, text: "after" })).rejects.toMatchObject({ status: 422, code: "FEED_POST_ONLY" });
    expect(repository.updateFeedText).not.toHaveBeenCalled();
  });

  it("rejects edits to unpublished or deleted posts", async () => {
    repository.findByIdIncludingHidden.mockResolvedValueOnce({ ...post, publicationState: "scheduled" });
    await expect(createEditFeedPostHandler(context())({ actorId: authorId, postId, text: "after" })).rejects.toMatchObject({ status: 409, code: "POST_NOT_EDITABLE" });
    expect(repository.updateFeedText).not.toHaveBeenCalled();
  });

  it("uses the canonical empty-post validation code", async () => {
    await expect(createEditFeedPostHandler(context())({ actorId: authorId, postId, text: "  " })).rejects.toMatchObject({ status: 422, code: "POST_EMPTY" });
    expect(repository.updateFeedText).not.toHaveBeenCalled();
  });
});
