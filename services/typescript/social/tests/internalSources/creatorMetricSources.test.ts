import { describe, expect, it, vi } from "vitest";

import { createGetCreatorMetricSourcesHandler } from "../../src/modules/internalSources/queries/getCreatorMetricSources/getCreatorMetricSources.handler.js";
import type { HandlerContext } from "../../src/types/handlerContext.type.js";

const now = new Date("2026-12-24T12:00:00Z");
function fixture(unattributed = 0) {
  const postCount = vi.fn(async (args: { where: { authorProfileId?: string | null } }) =>
    args.where.authorProfileId === null ? unattributed : 12);
  const tx = {
    block: { findMany: async () => [{ blockerId: "creator", blockedId: "blocked" }] },
    follow: { findMany: async () => ["creator", "blocked", "verified", "ordinary", "inactive"].map((followerId, i) => ({ id: String(i), followerId })) },
    post: { count: postCount },
  };
  const directory = {
    findOwnedPostableProfile: async () => ({ id: "profile", accountId: "creator", kind: "personal" }),
    findCreatorFollowerIdentities: async (ids: readonly string[]) => new Map(ids.flatMap((id) =>
      id === "verified" || id === "ordinary" ? [[id, { verified: id === "verified" }] as const] : [])),
  };
  const context = {
    clock: { now: () => now }, directory,
    database: { client: { $transaction: async (work: (client: typeof tx) => Promise<unknown>) => work(tx) } },
  } as unknown as HandlerContext;
  return { context, directory, postCount };
}

describe("creator metric source evidence", () => {
  it("counts accepted active personal identities and excludes self and blocked accounts", async () => {
    const { context, postCount } = fixture();
    const result = await createGetCreatorMetricSourcesHandler(context)({ accountId: "creator", profileId: "profile" });
    expect(result).toMatchObject({
      activeAcceptedFollowers: 2, verifiedActiveAcceptedFollowers: 1,
      realFollowers: null, verifiedFollowers: null, originalPostsLast60Days: 12,
    });
    expect(postCount.mock.calls[0]?.[0]).toMatchObject({ where: {
      authorId: "creator", authorProfileId: "profile", kind: "post", publicationState: "published",
      moderationVisibility: "visible", resharedFromId: null, isQuote: false, isAiGenerated: false,
      createdAt: { gte: new Date(now.getTime() - 60 * 86_400_000), lt: now },
    } });
  });

  it("withholds original counts when legacy posts lack profile attribution", async () => {
    const { context } = fixture(1);
    expect((await createGetCreatorMetricSourcesHandler(context)({ accountId: "creator", profileId: "profile" })).originalPostsLast60Days).toBeNull();
  });

  it("fails closed for missing identity dependencies and propagates source failures", async () => {
    const { context, directory } = fixture();
    delete (directory as Partial<typeof directory>).findCreatorFollowerIdentities;
    await expect(createGetCreatorMetricSourcesHandler(context)({ accountId: "creator", profileId: "profile" })).rejects.toMatchObject({ status: 503 });
    const other = fixture();
    other.directory.findCreatorFollowerIdentities = async () => { throw new Error("identity unavailable"); };
    await expect(createGetCreatorMetricSourcesHandler(other.context)({ accountId: "creator", profileId: "profile" })).rejects.toThrow("identity unavailable");
  });

  it("rejects an unowned or non-personal profile", async () => {
    const { context, directory } = fixture();
    directory.findOwnedPostableProfile = async () => ({ id: "profile", accountId: "creator", kind: "business" });
    await expect(createGetCreatorMetricSourcesHandler(context)({ accountId: "creator", profileId: "profile" })).rejects.toMatchObject({ status: 404 });
  });
});
