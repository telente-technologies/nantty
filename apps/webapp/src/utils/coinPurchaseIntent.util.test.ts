import assert from "node:assert/strict";
import test from "node:test";
import { clearConfirmedCoinPurchaseIntents, coinPurchaseIntentKey, readCoinPurchaseIntent, migrateLegacyCoinPurchaseIntent } from "./coinPurchaseIntent.util";

test("only verified references clear the matching account purchase", () => {
  const values = new Map<string, string>();
  const storage: Storage = {
    get length() { return values.size; },
    clear: () => values.clear(),
    getItem: (key) => values.get(key) ?? null,
    key: (index) => [...values.keys()][index] ?? null,
    removeItem: (key) => { values.delete(key); },
    setItem: (key, value) => { values.set(key, value); },
  };
  const first = coinPurchaseIntentKey("a", "pack");
  const second = coinPurchaseIntentKey("b", "pack");
  storage.setItem(first, JSON.stringify({ key: "coins_12345678", reference: "ref-1" }));
  storage.setItem(second, JSON.stringify({ key: "coins_12345678", reference: "ref-1" }));
  clearConfirmedCoinPurchaseIntents(storage, "a", "other");
  assert.ok(storage.getItem(first));
  clearConfirmedCoinPurchaseIntents(storage, "a", "ref-1");
  assert.equal(storage.getItem(first), null);
  assert.ok(storage.getItem(second));
});

test("rejects malformed purchase intents", () => {
  for (const value of [null, "bad", "{}", '{"key":"bad","reference":null}']) assert.equal(readCoinPurchaseIntent(value), null);
  assert.deepEqual(readCoinPurchaseIntent('{"key":"coins_12345678","reference":null}'), { key: "coins_12345678", reference: null });
});

test("legacy purchases migrate without losing the original key or overwriting conflicts", () => {
  const values = new Map<string, string>();
  const storage: Storage = {
    get length() { return values.size; },
    clear: () => values.clear(),
    getItem: (key) => values.get(key) ?? null,
    key: (index) => [...values.keys()][index] ?? null,
    removeItem: (key) => { values.delete(key); },
    setItem: (key, value) => { values.set(key, value); },
  };
  const legacy = "pending-coin-purchase:a";
  const key = "coins_" + "a".repeat(32);
  const target = coinPurchaseIntentKey("a", "pack");
  storage.setItem(legacy, JSON.stringify({ packageId: "pack", key, reference: "ref" }));
  storage.setItem(target, JSON.stringify({ key: "coins_" + "b".repeat(32), reference: null }));
  assert.throws(() => migrateLegacyCoinPurchaseIntent(storage, "a"));
  assert.ok(storage.getItem(legacy));
  storage.removeItem(target);
  migrateLegacyCoinPurchaseIntent(storage, "a");
  assert.equal(storage.getItem(legacy), null);
  assert.deepEqual(readCoinPurchaseIntent(storage.getItem(target)), { key, reference: "ref" });
  clearConfirmedCoinPurchaseIntents(storage, "a", "ref");
  assert.equal(storage.getItem(target), null);
});
