import assert from "node:assert/strict";
import { it } from "node:test";

import { removeMatchingTransferIntent } from "@/utils/coinTransferIntent.util";

it("only removes the matching transfer intent", () => {
  let value: string | null = JSON.stringify({ idempotencyKey: "newer" });
  const storage = { getItem: () => value, removeItem: () => { value = null; } };
  assert.equal(removeMatchingTransferIntent(storage, "account", "older"), true);
  assert.notEqual(value, null);
  assert.equal(removeMatchingTransferIntent(storage, "account", "newer"), true);
  assert.equal(value, null);
});

it("preserves unreadable intents and reports storage failures", () => {
  let removed = false;
  const storage = { getItem: () => "{", removeItem: () => { removed = true; } };
  assert.equal(removeMatchingTransferIntent(storage, "account", "key"), false);
  assert.equal(removed, false);
  assert.equal(removeMatchingTransferIntent({ ...storage, getItem: () => { throw new Error("unavailable"); } }, "account", "key"), false);
  assert.equal(removeMatchingTransferIntent({ getItem: () => '{"idempotencyKey":"key"}', removeItem: () => { throw new Error("unavailable"); } }, "account", "key"), false);
});
