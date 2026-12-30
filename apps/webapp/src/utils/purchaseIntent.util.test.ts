import assert from "node:assert/strict";
import test from "node:test";
import { canDiscardPurchase, matchesPurchaseReference, parsePurchaseIntent, purchaseIntentStorageKey } from "./purchaseIntent.util";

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


test("only a matching verified terminal purchase releases recovery", () => {
  const raw = JSON.stringify({ packageId: "pack", key: "coins_" + "a".repeat(32), reference: "ref" });
  assert.equal(canDiscardPurchase(raw, "ref", "pending"), false);
  assert.equal(canDiscardPurchase(raw, "ref", undefined), false);
  assert.equal(canDiscardPurchase(raw, "other", "failed"), false);
  assert.equal(canDiscardPurchase(raw, "ref", "failed"), true);
  assert.equal(canDiscardPurchase(raw, "ref", "succeeded"), true);
});
