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
