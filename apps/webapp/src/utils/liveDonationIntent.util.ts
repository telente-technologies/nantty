export interface LiveDonationIntent {
  readonly coins: number;
  readonly key: string;
}

export function parseLiveDonationIntent(value: string | null): LiveDonationIntent | null {
  if (!value) return null;
  try {
    const data: unknown = JSON.parse(value);
    if (!data || typeof data !== "object") return null;
    const { coins, key } = data as Record<string, unknown>;
    if (typeof coins !== "number" || !Number.isSafeInteger(coins) || coins < 1 || coins > 100_000 ||
      typeof key !== "string" || !/^[a-zA-Z0-9_-]{8,128}$/.test(key)) return null;
    return { coins, key };
  } catch { return null; }
}
