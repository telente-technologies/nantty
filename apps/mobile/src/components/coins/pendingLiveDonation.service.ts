import * as Crypto from "expo-crypto";

import { secureStorage } from "@/utils/secureStorage.util";

export interface PendingLiveDonation {
  readonly accountId: string;
  readonly liveId: string;
  readonly coins: number;
  readonly note: string;
  readonly idempotencyKey: string;
}

async function storageKey(accountId: string) {
  const hash = await Crypto.digestStringAsync(Crypto.CryptoDigestAlgorithm.SHA256, accountId);
  return `nantty.pendingLiveDonation.v1.${hash}`;
}

function valid(value: unknown, accountId: string): value is PendingLiveDonation {
  if (typeof value !== "object" || value === null) return false;
  const item = value as Partial<PendingLiveDonation>;
  return item.accountId === accountId && typeof item.liveId === "string" && item.liveId.length > 0 &&
    Number.isSafeInteger(item.coins) && Number(item.coins) > 0 && Number(item.coins) <= 100_000 &&
    typeof item.note === "string" && item.note.length <= 280 &&
    typeof item.idempotencyKey === "string" && item.idempotencyKey.length >= 8;
}

export async function readPendingLiveDonation(accountId: string): Promise<PendingLiveDonation | null> {
  const raw = await secureStorage.get(await storageKey(accountId));
  if (raw === null) return null;
  const value: unknown = JSON.parse(raw);
  if (!valid(value, accountId)) throw new Error("The saved donation is invalid.");
  return value;
}

export async function savePendingLiveDonation(attempt: PendingLiveDonation): Promise<void> {
  if (!valid(attempt, attempt.accountId)) throw new Error("The donation request is invalid.");
  await secureStorage.set(await storageKey(attempt.accountId), JSON.stringify(attempt));
}

export async function clearPendingLiveDonation(accountId: string, expectedKey: string): Promise<void> {
  const current = await readPendingLiveDonation(accountId);
  if (current && current.idempotencyKey !== expectedKey) throw new Error("The pending donation changed.");
  await secureStorage.remove(await storageKey(accountId));
}
