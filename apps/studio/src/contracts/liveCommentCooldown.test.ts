import assert from "node:assert/strict";
import test from "node:test";

import { StudioRequestError } from "@/services/clientApi.service";
import { readCommentCooldownDeadline, readCommentRetryDeadline, remainingCommentCooldownSeconds } from "@/utils/liveCommentCooldown.util";

test("live comment cooldown follows the server deadline and uses a safe minimum fallback", () => {
  const now = 1_000_000;
  assert.equal(readCommentCooldownDeadline(new Date(now + 8000).toISOString(), now), now + 8000);
  assert.equal(readCommentCooldownDeadline(undefined, now), now + 5000);
  assert.equal(readCommentCooldownDeadline(new Date(now - 1000).toISOString(), now), now + 5000);
});

test("429 slow-mode errors drive a retry countdown without treating other errors as cooldowns", () => {
  const now = 1_000_000;
  assert.equal(readCommentRetryDeadline(new StudioRequestError(429, "SLOW_MODE", "Wait", { retryAfterSeconds: 9 }), now), now + 9000);
  assert.equal(readCommentRetryDeadline(new StudioRequestError(429, "SLOW_MODE", "Wait", undefined, undefined, 4), now), now + 4000);
  assert.equal(readCommentRetryDeadline(new StudioRequestError(503, "SERVER_ERROR", "No"), now), null);
  assert.equal(remainingCommentCooldownSeconds(now + 5100, now), 6);
  assert.equal(remainingCommentCooldownSeconds(now, now), 0);
});
