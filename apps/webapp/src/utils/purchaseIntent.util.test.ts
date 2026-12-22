import assert from "node:assert/strict";
import test from "node:test";
import { matchesPurchaseReference, parsePurchaseIntent, purchaseIntentStorageKey } from "./purchaseIntent.util";

test("purchase recovery preserves key and isolates accounts", () => {
  const intent = { packageId: "pack", key: "coins_" + "a".repeat(32), reference: "ref" };
  const raw = JSON.stringify(intent);
  assert.deepEqual(parsePurchaseIntent(raw), intent);
  assert.notEqual(purchaseIntentStorageKey("a"), purchaseIntentStorageKey("b"));
  assert.equal(matchesPurchaseReference(raw, "other"), false);
  assert.equal(matchesPurchaseReference(raw, "ref"), true);
  assert.equal(matchesPurchaseReference(raw, ""), false);
});

test("corrupt purchase records fail closed", () => {
  for (const raw of ["null", "{}", '{"packageId":"pack","key":"bad"}']) {
    assert.throws(() => parsePurchaseIntent(raw));
  }
});
