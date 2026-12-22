import { randomUUID } from "node:crypto";

import type { SocialDatabase } from "../../../databases/prisma.database.js";

export interface FollowerManifest {
  manifestId: string;
  creatorId: string;
  revision: number;
  observedAt: string;
  active: boolean;
  relationships: { relationshipId: string; followerId: string }[];
}

interface PublicationRow {
  creatorId: string;
  revision: bigint;
  payload: FollowerManifest | null;
}

const maximumRelationships = 100_000;

// The row lock serializes snapshot creation with the graph-change trigger.
// Persist the exact body before sending so retries retain identity and observation time.
export async function prepareFollowerManifest(database: SocialDatabase): Promise<FollowerManifest | null> {
  return database.transaction(async (tx) => {
    // Refresh previously delivered observations before analytics' 24-hour expiry.
    await tx.$executeRaw`WITH due AS (
      SELECT "creatorId" FROM follower_manifest_publications
      WHERE revision = "publishedRevision" AND "nextAttempt" <= now()
      LIMIT 100 FOR UPDATE SKIP LOCKED
    ) UPDATE follower_manifest_publications p
      SET revision = p.revision + 1, payload = NULL, "nextAttempt" = now()
      FROM due WHERE p."creatorId" = due."creatorId"`;
    const rows = await tx.$queryRaw<PublicationRow[]>`
      SELECT "creatorId", revision, payload FROM follower_manifest_publications
      WHERE revision > "publishedRevision" AND "nextAttempt" <= now()
      ORDER BY "nextAttempt", "creatorId" LIMIT 1 FOR UPDATE SKIP LOCKED`;
    const row = rows[0];
    if (row === undefined) return null;
    if (row.payload !== null) return row.payload;
    const revision = Number(row.revision);
    if (!Number.isSafeInteger(revision)) throw new Error("Follower manifest revision exceeds safe JSON integer range");
    const relationships = await tx.$queryRaw<FollowerManifest["relationships"]>`
      SELECT f.id AS "relationshipId", f."followerId" FROM follows f
      WHERE f."followeeId" = ${row.creatorId}::uuid AND f.state = 'accepted'
        AND NOT EXISTS (
          SELECT 1 FROM blocks b
          WHERE (b."blockerId" = f."followerId" AND b."blockedId" = f."followeeId")
             OR (b."blockerId" = f."followeeId" AND b."blockedId" = f."followerId")
        )
      ORDER BY f.id LIMIT 100001`;
    const times = await tx.$queryRaw<{ observedAt: Date }[]>`SELECT clock_timestamp() AS "observedAt"`;
    const observedAt = times[0]?.observedAt;
    if (observedAt === undefined) throw new Error("Missing database observation time");
    const complete = relationships.length <= maximumRelationships;
    const manifest: FollowerManifest = {
      manifestId: randomUUID(), creatorId: row.creatorId, revision,
      observedAt: observedAt.toISOString(), active: complete,
      relationships: complete ? relationships : [],
    };
    await tx.$executeRaw`UPDATE follower_manifest_publications SET payload = ${JSON.stringify(manifest)}::jsonb WHERE "creatorId" = ${row.creatorId}::uuid`;
    return manifest;
  });
}

export async function publishFollowerManifest(database: SocialDatabase, endpoint: URL, token: string, send: typeof fetch = fetch): Promise<boolean> {
  if (token.trim() === "") throw new Error("Follower manifest token required");
  const manifest = await prepareFollowerManifest(database);
  if (manifest === null) return false;
  try {
    const response = await send(endpoint, {
      method: "POST", redirect: "error", signal: AbortSignal.timeout(15_000),
      headers: { "content-type": "application/json", "x-internal-token": token },
      body: JSON.stringify(manifest),
    });
    if (!response.ok) throw new Error(`Follower manifest delivery failed: ${response.status}`);
    await database.client.$executeRaw`UPDATE follower_manifest_publications
      SET "publishedRevision" = ${BigInt(manifest.revision)}, "nextAttempt" = now() + interval '12 hours'
      WHERE "creatorId" = ${manifest.creatorId}::uuid AND revision = ${BigInt(manifest.revision)}`;
  } catch (error) {
    await database.client.$executeRaw`UPDATE follower_manifest_publications
      SET "nextAttempt" = now() + interval '30 seconds'
      WHERE "creatorId" = ${manifest.creatorId}::uuid AND revision = ${BigInt(manifest.revision)}`;
    throw error;
  }
  return true;
}
