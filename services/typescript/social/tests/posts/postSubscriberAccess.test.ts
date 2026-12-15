import { describe, expect, it, vi } from "vitest";

import { assertViewerMayReadConversation } from "../../src/modules/posts/services/postSubscriberAccess.service.js";
import type { HandlerContext } from "../../src/types/handlerContext.type.js";

const authorId = "0192f0a0-0000-7000-8000-000000000001";
const viewerId = "0192f0a0-0000-7000-8000-000000000002";

function context(subscribed: boolean): HandlerContext {
  return { premium: { hasSubscribedToCreator: vi.fn().mockResolvedValue(subscribed) } } as unknown as HandlerContext;
}

describe("subscriber-only post history access", () => {
  it("denies viewers without an active creator subscription", async () => {
    await expect(assertViewerMayReadConversation(context(false), viewerId, { authorId, visibility: "subscribers" }))
      .rejects.toMatchObject({ status: 403, code: "SUBSCRIBERS_ONLY" });
  });

  it("allows the author and active subscribers", async () => {
    await expect(assertViewerMayReadConversation(context(false), authorId, { authorId, visibility: "subscribers" })).resolves.toBeUndefined();
    await expect(assertViewerMayReadConversation(context(true), viewerId, { authorId, visibility: "subscribers" })).resolves.toBeUndefined();
  });

  it("does not add a subscription requirement to public posts", async () => {
    const serviceContext = context(false);
    await expect(assertViewerMayReadConversation(serviceContext, viewerId, { authorId, visibility: "public" })).resolves.toBeUndefined();
    expect(serviceContext.premium.hasSubscribedToCreator).not.toHaveBeenCalled();
  });
});
