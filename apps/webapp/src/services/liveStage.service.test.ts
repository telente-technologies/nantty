import assert from "node:assert/strict";
import { afterEach, it, mock } from "node:test";

import { liveStageService } from "./liveStage.service";

afterEach(() => mock.restoreAll());

it("uses separate authenticated stage and live actions without retaining invitation credentials", async () => {
  const calls: { url: string; method: string; body: unknown }[] = [];
  mock.method(globalThis, "fetch", async (input: string | URL | Request, init?: RequestInit) => {
    calls.push({ url: String(input), method: init?.method ?? "GET", body: init?.body ? JSON.parse(String(init.body)) : undefined });
    return new Response(JSON.stringify({ myRole: "guest", livekit: { token: "secret" } }), { status: 200 });
  });
  const accepted = await liveStageService.respond("live", "slot", "accept");
  assert.equal("livekit" in accepted, false);
  await liveStageService.connection("live", false);
  await liveStageService.connection("live", true);
  await liveStageService.leave("live");
  await liveStageService.leaveLive("live");
  assert.deepEqual(calls.map(({ url, method, body }) => [url, method, body]), [
    ["/bff/api/v1/lives/live/guests/invitations/slot/accept", "POST", undefined],
    ["/bff/api/v1/lives/live/guests/me/connection", "POST", { connected: false }],
    ["/bff/api/v1/lives/live/guests/me/connection", "POST", { connected: true }],
    ["/bff/api/v1/lives/live/guests/me/leave", "POST", undefined],
    ["/bff/api/v1/lives/live/leave", "POST", undefined],
  ]);
});

it("sends host decisions and guest self-mute to their distinct endpoints", async () => {
  const calls: string[] = [];
  mock.method(globalThis, "fetch", async (input: string | URL | Request) => {
    calls.push(String(input));
    return new Response("{}", { status: 200 });
  });
  await liveStageService.invite("live", "guest");
  await liveStageService.decide("live", "request", "approve");
  await liveStageService.remove("live", "guest");
  await liveStageService.mute("live", "me", { audio: false });
  assert.deepEqual(calls, [
    "/bff/api/v1/lives/live/guests/invitations",
    "/bff/api/v1/lives/live/guests/requests/request/approve",
    "/bff/api/v1/lives/live/guests/guest/remove",
    "/bff/api/v1/lives/live/guests/me/mute",
  ]);
});
