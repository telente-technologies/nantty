import type { Logger } from "@nantty/fastify-platform";

import type { SocialDatabase } from "../databases/prisma.database.js";
import { publishFollowerManifest } from "../modules/follows/services/followerManifest.service.js";

export function startFollowerManifestJob(database: SocialDatabase, logger: Logger): () => void {
  const address = process.env["ANALYTICS_FOLLOWER_MANIFEST_URL"]?.trim();
  const token = process.env["ANALYTICS_FOLLOWER_MANIFEST_TOKEN"]?.trim();
  if (!address && !token) return () => {};
  if (!address || !token) throw new Error("Both follower manifest URL and token are required");
  const endpoint = new URL("/api/v1/internal/analytics/creator-follower-manifests", address);
  if (!["http:", "https:"].includes(endpoint.protocol)) throw new Error("Invalid analytics URL");
  let stopped = false;
  let timer: NodeJS.Timeout | undefined;
  const tick = async () => {
    let delay = 1_000;
    try {
      if (await publishFollowerManifest(database, endpoint, token)) delay = 0;
    } catch (error) {
      logger.warn("Follower manifest publication failed", { error: error instanceof Error ? error.message : String(error) });
    }
    if (!stopped) {
      timer = setTimeout(() => void tick(), delay);
      timer.unref();
    }
  };
  void tick();
  return () => { stopped = true; if (timer !== undefined) clearTimeout(timer); };
}
