export interface PendingLiveDonation {
  readonly coins: number;
  readonly idempotencyKey: string;
}

type DonationStorage = Pick<Storage, "getItem" | "setItem" | "removeItem">;

const keyFor = (accountId: string, liveId: string) => `nantty.liveDonation.v1.${encodeURIComponent(accountId)}.${encodeURIComponent(liveId)}`;

export function readPendingLiveDonation(storage: DonationStorage, accountId: string, liveId: string): PendingLiveDonation | null {
  const raw = storage.getItem(keyFor(accountId, liveId));
  if (raw === null) return null;
  const value: unknown = JSON.parse(raw);
  if (typeof value !== "object" || value === null || !("coins" in value) || !("idempotencyKey" in value) ||
      !Number.isSafeInteger(value.coins) || Number(value.coins) < 1 || Number(value.coins) > 100_000 ||
      typeof value.idempotencyKey !== "string" || value.idempotencyKey.length < 8) {
    throw new Error("The pending donation could not be verified.");
  }
  return { coins: Number(value.coins), idempotencyKey: value.idempotencyKey };
}

export function savePendingLiveDonation(storage: DonationStorage, accountId: string, liveId: string, attempt: PendingLiveDonation) {
  storage.setItem(keyFor(accountId, liveId), JSON.stringify(attempt));
}

export function clearPendingLiveDonation(storage: DonationStorage, accountId: string, liveId: string) {
  storage.removeItem(keyFor(accountId, liveId));
}
