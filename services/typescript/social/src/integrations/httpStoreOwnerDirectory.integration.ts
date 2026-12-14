import type { StoreOwnerDirectory } from "../interfaces/storeOwnerDirectory.interface.js";

const cacheLifetimeMs = 5 * 60_000;
const maximumCachedStores = 2_000;

export function createHttpStoreOwnerDirectory(source: { readonly baseUrl: string; readonly internalToken: string }, timeoutMs = 1500, now: () => number = Date.now, fetcher: typeof fetch = fetch): StoreOwnerDirectory {
  const cache = new Map<string, { readonly at: number; readonly ownerAccountId: string | null }>();
  return {
    async ownerAccountId(storeId) {
      const cached = cache.get(storeId);
      if (cached !== undefined && now() - cached.at < cacheLifetimeMs) return cached.ownerAccountId;
      const url = new URL(`/internal/v1/stores/${encodeURIComponent(storeId)}/owner`, source.baseUrl);
      const response = await fetcher(url, { headers: { "x-internal-token": source.internalToken }, signal: AbortSignal.timeout(timeoutMs) });
      if (response.status === 404) {
        cache.set(storeId, { at: now(), ownerAccountId: null });
        return null;
      }
      if (!response.ok) throw new Error(`Store owner lookup failed with ${response.status}`);
      const body = (await response.json()) as { readonly ownerAccountId?: unknown };
      const ownerAccountId = typeof body.ownerAccountId === "string" && body.ownerAccountId !== "" ? body.ownerAccountId : null;
      if (cache.size >= maximumCachedStores) cache.clear();
      cache.set(storeId, { at: now(), ownerAccountId });
      return ownerAccountId;
    },
  };
}
