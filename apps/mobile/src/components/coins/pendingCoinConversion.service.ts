import * as Crypto from "expo-crypto";
import { Platform } from "react-native";

import { generateIdempotencyKey } from "@/services/core/apiClient.service";
import { secureStorage } from "@/utils/secureStorage.util";
import type { Money } from "@/types";

export interface PendingCoinConversion {
  readonly accountId: string;
  readonly idempotencyKey: string;
  readonly coins: number;
  readonly cashMinor: number;
  readonly currency: Money["currency"];
}

const operations = new Map<string, Promise<unknown>>();

function serialized<T>(accountId: string, operation: () => Promise<T>): Promise<T> {
  const previous = operations.get(accountId) ?? Promise.resolve();
  const next = previous.catch(() => undefined).then(operation);
  operations.set(accountId, next);
  void next.finally(() => {
    if (operations.get(accountId) === next) operations.delete(accountId);
  }).catch(() => undefined);
  return next;
}

async function storageKey(accountId: string) {
  if (!accountId || Platform.OS === "web") throw new Error("Secure conversion recovery is unavailable.");
  const hash = await Crypto.digestStringAsync(Crypto.CryptoDigestAlgorithm.SHA256, accountId);
  return `nantty.pendingCoinConversion.v1.${hash}`;
}

function valid(value: unknown, accountId: string): value is PendingCoinConversion {
  if (!value || typeof value !== "object") return false;
  const a = value as Partial<PendingCoinConversion>;
  return a.accountId === accountId && typeof a.idempotencyKey === "string" &&
    /^[A-Za-z0-9_-]{8,128}$/.test(a.idempotencyKey) &&
    Number.isSafeInteger(a.coins) && Number(a.coins) > 0 && Number(a.coins) <= 100_000_000 &&
    Number.isSafeInteger(a.cashMinor) && Number(a.cashMinor) > 0 &&
    typeof a.currency === "string" && /^(NGN|GHS|KES|ZAR|GBP|EUR|USD)$/.test(a.currency);
}

async function read(accountId: string) {
  const raw = await secureStorage.get(await storageKey(accountId));
  if (raw === null) return null;
  const parsed: unknown = JSON.parse(raw);
  if (!valid(parsed, accountId)) throw new Error("Saved conversion is invalid. Recovery is required.");
  return parsed;
}

export function readPendingCoinConversion(accountId: string) {
  return serialized(accountId, () => read(accountId));
}

export function beginCoinConversion(accountId: string, coins: number, cashMinor: number, currency: Money["currency"]) {
  return serialized(accountId, async () => {
    const existing = await read(accountId);
    if (existing) {
      if (existing.coins !== coins || existing.cashMinor !== cashMinor || existing.currency !== currency) {
        throw new Error("Resolve the pending conversion before starting another.");
      }
      return existing;
    }
    const attempt = { accountId, coins, cashMinor, currency, idempotencyKey: generateIdempotencyKey() };
    if (!valid(attempt, accountId)) throw new Error("Invalid conversion quote.");
    await secureStorage.set(await storageKey(accountId), JSON.stringify(attempt));
    return attempt;
  });
}

// Call only after a matching successful receipt or a definitive rate-change response.
export function clearSettledCoinConversion(attempt: PendingCoinConversion) {
  return serialized(attempt.accountId, async () => {
    const current = await read(attempt.accountId);
    if (!current) return;
    if (current.idempotencyKey !== attempt.idempotencyKey) throw new Error("Conversion recovery changed.");
    await secureStorage.remove(await storageKey(attempt.accountId));
  });
}

export function matchesConversionReceipt(attempt: PendingCoinConversion, receipt: {
  readonly coins: number; readonly cash: { readonly amountMinor: number; readonly currency: string };
}) {
  return receipt.coins === attempt.coins && receipt.cash?.amountMinor === attempt.cashMinor &&
    receipt.cash?.currency === attempt.currency;
}
