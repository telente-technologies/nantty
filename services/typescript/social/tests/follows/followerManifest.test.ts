import { describe, expect, it, vi } from "vitest";

import type { SocialDatabase } from "../../src/databases/prisma.database.js";
import { prepareFollowerManifest, publishFollowerManifest } from "../../src/modules/follows/services/followerManifest.service.js";

const creatorId = "00000000-0000-4000-8000-000000000001";
const saved = {
  manifestId: "00000000-0000-4000-8000-000000000002", creatorId, revision: 3,
  observedAt: "2026-01-01T00:00:00.000Z", active: true, relationships: [],
};

function databaseWith(queries: unknown[]) {
  const query = vi.fn(async (_sql: TemplateStringsArray, ..._values: unknown[]) => queries.shift());
  const execute = vi.fn(async () => 1);
  const tx = { $queryRaw: query, $executeRaw: execute };
  const database = { transaction: async (work: (transaction: typeof tx) => Promise<unknown>) => work(tx), client: tx };
  return { database: database as unknown as SocialDatabase, query, execute };
}

describe("follower manifests", () => {
  it("reuses the persisted body for retries", async () => {
    const { database, query } = databaseWith([[{ creatorId, revision: 3n, payload: saved }]]);
    expect(await prepareFollowerManifest(database)).toEqual(saved);
    expect(query).toHaveBeenCalledTimes(1);
  });

  it("excludes blocked relationships in either direction from the inventory query", async () => {
    const { database, query } = databaseWith([
      [{ creatorId, revision: 4n, payload: null }],
      [],
      [{ observedAt: new Date("2026-01-01T00:00:00Z") }],
    ]);
    await prepareFollowerManifest(database);
    expect(query).toHaveBeenNthCalledWith(2, expect.arrayContaining([
      expect.stringContaining("NOT EXISTS"),
    ]), creatorId);
    const sql = String(query.mock.calls[1]?.[0]);
    expect(sql).toContain('b."blockerId" = f."followerId"');
    expect(sql).toContain('b."blockerId" = f."followeeId"');
  });

  it("withdraws an oversized inventory rather than publishing a partial list", async () => {
    const { database } = databaseWith([
      [{ creatorId, revision: 4n, payload: null }],
      Array.from({ length: 100001 }, () => ({ relationshipId: "id", followerId: "follower" })),
      [{ observedAt: new Date("2026-01-01T00:00:00Z") }],
    ]);
    expect(await prepareFollowerManifest(database)).toMatchObject({ revision: 4, active: false, relationships: [] });
  });

  it("does not acknowledge failed authenticated delivery", async () => {
    const { database, execute } = databaseWith([[{ creatorId, revision: 3n, payload: saved }]]);
    const send = vi.fn(async () => new Response(null, { status: 503 }));
    await expect(publishFollowerManifest(database, new URL("https://analytics.example"), "secret", send)).rejects.toThrow("503");
    expect(send).toHaveBeenCalledWith(expect.any(URL), expect.objectContaining({
      redirect: "error", body: JSON.stringify(saved),
      headers: expect.objectContaining({ "x-internal-token": "secret" }),
    }));
    expect(execute).toHaveBeenCalledTimes(2);
  });

  it("requires a token before reading or sending", async () => {
    const { database, query } = databaseWith([]);
    await expect(publishFollowerManifest(database, new URL("https://analytics.example"), "")).rejects.toThrow();
    expect(query).not.toHaveBeenCalled();
  });
});
