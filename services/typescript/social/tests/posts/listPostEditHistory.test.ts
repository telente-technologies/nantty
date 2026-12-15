import { beforeEach, describe, expect, it, vi } from "vitest";

const repository = vi.hoisted(() => ({ listVisibleEditHistory: vi.fn() }));
const access = vi.hoisted(() => ({ loadPostVisibleToViewer: vi.fn() }));

vi.mock("../../src/modules/posts/repositories/post.repository.js", () => ({ postRepository: repository }));
vi.mock("../../src/modules/posts/services/postAccess.service.js", () => access);

import { createListPostEditHistoryHandler } from "../../src/modules/posts/queries/listPostEditHistory/listPostEditHistory.handler.js";
import type { HandlerContext } from "../../src/types/handlerContext.type.js";

const authorId = "0192f0a0-0000-7000-8000-000000000001";
const viewerId = "0192f0a0-0000-7000-8000-000000000002";
const postId = "0192f0a0-0000-7000-8000-000000000003";
const now = new Date("2026-12-15T12:00:00.000Z");

function context(subscribed: boolean): HandlerContext {
  return {
    database: { client: {} },
    clock: { now: () => now },
    premium: { hasSubscribedToCreator: vi.fn().mockResolvedValue(subscribed) },
  } as unknown as HandlerContext;
}

describe("post edit-history query", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    access.loadPostVisibleToViewer.mockResolvedValue({ id: postId, authorId, kind: "post", visibility: "public" });
    repository.listVisibleEditHistory.mockResolvedValue([
      { text: "still visible", editedAt: new Date(now.getTime() - 1_000), expiresAt: new Date(now.getTime() + 1_000) },
      { text: "expired", editedAt: new Date(now.getTime() - 2_000), expiresAt: new Date(now.getTime()) },
    ]);
  });

  it("filters expired snapshots using the current server time", async () => {
    const history = await createListPostEditHistoryHandler(context(true))({ viewerId, postId });
    expect(history).toEqual([{ text: "still visible", editedAt: new Date(now.getTime() - 1_000).toISOString(), expiresAt: new Date(now.getTime() + 1_000).toISOString() }]);
    expect(repository.listVisibleEditHistory).toHaveBeenCalledWith(expect.anything(), postId, now);
  });

  it("requires subscriber entitlement before returning snapshots", async () => {
    access.loadPostVisibleToViewer.mockResolvedValue({ id: postId, authorId, kind: "post", visibility: "subscribers" });
    await expect(createListPostEditHistoryHandler(context(false))({ viewerId, postId })).rejects.toMatchObject({ status: 403, code: "SUBSCRIBERS_ONLY" });
    expect(repository.listVisibleEditHistory).not.toHaveBeenCalled();
  });
});
