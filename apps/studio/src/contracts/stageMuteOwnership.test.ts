import assert from "node:assert/strict";
import { test } from "node:test";

import { dispatchMockApiRequest } from "@/mocks/dispatch.mock";
import type { LiveStage } from "@/types";

test("host can restrict a self-muted guest and allowing the mic preserves self-mute", async () => {
  const send = async (body: { audio: boolean }) => await dispatchMockApiRequest("POST", "/api/v1/lives/live_mute_ownership/guests/u_guest_1/mute", new URLSearchParams(), new TextEncoder().encode(JSON.stringify(body))) as LiveStage;
  const muted = (await send({ audio: true })).streamers.find((guest) => guest.user.id === "u_guest_1")!;
  assert.equal(muted.audioMutedByHost, true);
  assert.equal(muted.audioMutedBySelf, true);
  assert.equal(muted.audioMuted, true);
  const allowed = (await send({ audio: false })).streamers.find((guest) => guest.user.id === "u_guest_1")!;
  assert.equal(allowed.audioMutedByHost, false);
  assert.equal(allowed.audioMutedBySelf, true);
  assert.equal(allowed.audioMuted, true);
});
