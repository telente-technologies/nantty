import assert from "node:assert/strict";
import test from "node:test";

import { WebappRequestError } from "@/services/clientApi.service";
import { canReplayLiveComment, commentCooldownKey, createPendingLiveComment, readCommentCooldownDeadline, readCommentRetryDeadline, readStoredCommentCooldown, remainingCommentCooldownSeconds } from "@/utils/liveCommentCooldown.util";

test("comment cooldown uses server deadlines and a safe fallback", () => {
  const now = 1_000_000;
  assert.equal(readCommentCooldownDeadline(new Date(now + 8000).toISOString(), now), now + 8000);
  assert.equal(readCommentCooldownDeadline("invalid", now), now + 5000);
  assert.equal(remainingCommentCooldownSeconds(now + 5100, now), 6);
  assert.equal(remainingCommentCooldownSeconds(now, now), 0);
});

test("rate limits use valid retry metadata and other errors do not start a cooldown", () => {
  const now = 1_000_000;
  assert.equal(readCommentRetryDeadline(new WebappRequestError(429, "SLOW_MODE", "Wait", undefined, { retryAfterSeconds: 9 }, { retryAfterSeconds: 4 }), now), now + 9000);
  assert.equal(readCommentRetryDeadline(new WebappRequestError(429, "HTTP_429", "Wait", undefined, { retryAfterSeconds: -1 }, { retryAfterSeconds: 8 }), now), now + 8000);
  assert.equal(readCommentRetryDeadline(new WebappRequestError(429, "SLOW_MODE", "Wait", undefined, { retryAfterSeconds: "invalid" }), now), now + 5000);
  assert.equal(readCommentRetryDeadline(new WebappRequestError(503, "SLOW_MODE", "No"), now), null);
});

test("stored cooldown is scoped to account and live and expires", () => {
  const values = new Map<string, string>();
  const storage = { getItem: (key: string) => values.get(key) ?? null, removeItem: (key: string) => { values.delete(key); } };
  const key = commentCooldownKey("live", "user");
  values.set(key, "10100");
  assert.equal(readStoredCommentCooldown(storage, key, 10000), 10100);
  assert.equal(readStoredCommentCooldown(storage, commentCooldownKey("other", "user"), 10000), null);
  assert.equal(readStoredCommentCooldown(storage, commentCooldownKey("live", "other"), 10000), null);
  assert.equal(readStoredCommentCooldown(storage, key, 10100), null);
  assert.equal(values.has(key), false);
  assert.equal(readStoredCommentCooldown({ getItem: () => { throw new Error("blocked"); }, removeItem: () => {} }, key, 10000), null);
});

test("sign-in replay sends only while the live is open and the commenter is eligible", () => {
  assert.equal(canReplayLiveComment(10_000, null, false, 11_000), true);
  assert.equal(canReplayLiveComment(10_000, 12_000, false, 11_000), false);
  assert.equal(canReplayLiveComment(10_000, null, true, 11_000), false);
  assert.equal(canReplayLiveComment(10_000, null, false, 40_000), false);
});

test("a delayed sign-in does not refresh the original comment submission time", () => {
  const pending = createPendingLiveComment("Hello", 10_000);
  assert.deepEqual(pending, { text: "Hello", queuedAt: 10_000 });
  assert.equal(canReplayLiveComment(pending.queuedAt, null, false, 40_000), false);
});
