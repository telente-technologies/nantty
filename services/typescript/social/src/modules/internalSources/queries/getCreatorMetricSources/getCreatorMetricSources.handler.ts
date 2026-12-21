import { notFound, SocialError } from "../../../../errors/social.error.js";
import type { HandlerContext } from "../../../../types/handlerContext.type.js";

export interface CreatorMetricSourceQuery {
  readonly accountId: string;
  readonly profileId: string;
}

export function createGetCreatorMetricSourcesHandler(context: HandlerContext) {
  return async ({ accountId, profileId }: CreatorMetricSourceQuery) => {
    const profile = await context.directory.findOwnedPostableProfile(accountId, profileId);
    if (profile === null || profile.kind !== "personal") throw notFound("CREATOR_PROFILE_NOT_FOUND", "Personal profile not found.");
    const findIdentities = context.directory.findCreatorFollowerIdentities;
    if (findIdentities === undefined) throw new SocialError(503, "CREATOR_SOURCE_UNAVAILABLE", "Creator identity source unavailable.");
    const asOf = context.clock.now();
    const start = new Date(asOf.getTime() - 60 * 86_400_000);
    const db = context.database.client;
    // Read the social graph and post metadata from one consistent social snapshot.
    const counts = await db.$transaction(async (tx) => {
      const blocked = await tx.block.findMany({
        where: { OR: [{ blockerId: accountId }, { blockedId: accountId }] },
        select: { blockerId: true, blockedId: true },
      });
      const excluded = new Set([accountId, ...blocked.map((row) => row.blockerId === accountId ? row.blockedId : row.blockerId)]);
      let activeAcceptedFollowers = 0;
      let verifiedActiveAcceptedFollowers = 0;
      let cursor: string | undefined;
      for (;;) {
        const page = await tx.follow.findMany({
          where: { followeeId: accountId, state: "accepted", ...(cursor === undefined ? {} : { id: { gt: cursor } }) },
          orderBy: { id: "asc" }, take: 500, select: { id: true, followerId: true },
        });
        const ids = [...new Set(page.map((row) => row.followerId).filter((id) => !excluded.has(id)))];
        const identities = await findIdentities(ids);
        for (const id of ids) {
          const identity = identities.get(id);
          if (identity === undefined) continue;
          activeAcceptedFollowers++;
          if (identity.verified) verifiedActiveAcceptedFollowers++;
        }
        if (page.length < 500) break;
        cursor = page[page.length - 1]!.id;
      }
      const originalWhere = {
        authorId: accountId, authorProfileId: profileId, authorProfileKind: "personal",
        kind: "post" as const, publicationState: "published" as const, moderationVisibility: "visible" as const,
        deletedAt: null, resharedFromId: null, isQuote: false, replyToCommentId: null,
        replyToClipId: null, isAiGenerated: false, createdAt: { gte: start, lt: asOf },
      };
      const originalPostsLast60Days = await tx.post.count({ where: originalWhere });
      const unattributed = await tx.post.count({ where: {
        authorId: accountId, authorProfileId: null, kind: "post", publicationState: "published",
        deletedAt: null, createdAt: { gte: start, lt: asOf },
      } });
      return { activeAcceptedFollowers, verifiedActiveAcceptedFollowers, originalPostsLast60Days: unattributed === 0 ? originalPostsLast60Days : null };
    }, { isolationLevel: "RepeatableRead", timeout: 60_000 });
    return {
      contract: "social_creator_metric_sources_v1", accountId, profileId, asOf: asOf.toISOString(),
      ...counts,
      // Accepted relationships and profile verification do not establish fraud-cleared followers.
      realFollowers: null, verifiedFollowers: null,
    };
  };
}
