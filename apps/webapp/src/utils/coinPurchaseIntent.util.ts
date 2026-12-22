export interface CoinPurchaseIntent {
  readonly key: string;
  readonly reference: string | null;
}

export function coinPurchaseIntentKey(userId: string, packageId: string): string {
  return `pending-coin-purchase:${encodeURIComponent(userId)}:${encodeURIComponent(packageId)}`;
}

export function readCoinPurchaseIntent(value: string | null): CoinPurchaseIntent | null {
  if (!value) return null;
  try {
    const data: unknown = JSON.parse(value);
    if (!data || typeof data !== "object") return null;
    const { key, reference } = data as Record<string, unknown>;
    if (typeof key !== "string" || !/^[a-zA-Z0-9_-]{8,128}$/.test(key) ||
      !(reference === null || (typeof reference === "string" && reference.length > 0 && reference.length <= 200))) return null;
    return { key, reference };
  } catch { return null; }
}

export function clearConfirmedCoinPurchaseIntents(storage: Storage, userId: string, reference: string): void {
  const prefix = `pending-coin-purchase:${encodeURIComponent(userId)}:`;
  const keys: string[] = [];
  for (let index = 0; index < storage.length; index += 1) {
    const key = storage.key(index);
    if (key?.startsWith(prefix) && readCoinPurchaseIntent(storage.getItem(key))?.reference === reference) keys.push(key);
  }
  for (const key of keys) storage.removeItem(key);
}

// Preserve requests created by the previous wallet implementation.
export function migrateLegacyCoinPurchaseIntent(storage: Storage, userId: string): void {
  const legacyKey = `pending-coin-purchase:${userId}`;
  const raw = storage.getItem(legacyKey);
  if (raw === null) return;
  const data: unknown = JSON.parse(raw);
  if (!data || typeof data !== "object") throw new Error("Invalid saved purchase.");
  const { packageId, key, reference } = data as Record<string, unknown>;
  if (typeof packageId !== "string" || !packageId || typeof key !== "string" ||
    !/^coins_[a-f0-9]{32}$/.test(key) ||
    !(reference === undefined || (typeof reference === "string" && reference.length > 0 && reference.length <= 200))) {
    throw new Error("Invalid saved purchase.");
  }
  const target = coinPurchaseIntentKey(userId, packageId);
  const intent = { key, reference: reference ?? null };
  const existing = storage.getItem(target);
  if (existing !== null) {
    const saved = readCoinPurchaseIntent(existing);
    if (!saved || saved.key !== key || (saved.reference && intent.reference && saved.reference !== intent.reference)) {
      throw new Error("Conflicting saved purchases.");
    }
    storage.setItem(target, JSON.stringify({ key, reference: saved.reference ?? intent.reference }));
  } else {
    storage.setItem(target, JSON.stringify(intent));
  }
  storage.removeItem(legacyKey);
}
