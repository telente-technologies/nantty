import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

import { StageGuestsPanel } from "@/components/live/stageGuestsPanel";
import { liveSafetyService } from "@/services/liveSafety.service";
import type { LiveStage } from "@/types";

const user = { id: "guest", name: "Guest", username: "guest", avatarUrl: null };
const stage: LiveStage = {
  myRole: "host",
  streamers: [{ slotId: "host", role: "host", state: "onStage", user: { ...user, id: "host" } }],
  invitations: [],
  joinRequests: [{ id: "request", state: "pending", user }],
};

function renderStage(value: LiveStage) {
  const client = new QueryClient();
  client.setQueryData(["live-stage-guests", "live"], value);
  client.setQueryData(["live-stage-viewers", "live", ""], [user]);
  return renderToStaticMarkup(createElement(QueryClientProvider, { client }, createElement(StageGuestsPanel, { liveId: "live", isActive: true })));
}

describe("Studio host stage", () => {
  it("shows host requests and viewer invitations, but not to non-hosts", () => {
    const host = renderStage(stage);
    assert.match(host, />Approve</);
    assert.match(host, />Decline</);
    assert.match(host, />Invite</);
    assert.match(host, /Guest audio and video are not available in Studio/);
    const viewer = renderStage({ ...stage, myRole: "viewer" });
    assert.doesNotMatch(viewer, />Approve<|>Invite<|Requests to join/);
  });

  it("prevents approving or inviting when seats are reserved", () => {
    const full = renderStage({ ...stage, invitations: Array.from({ length: 9 }, (_, index) => ({ id: String(index), state: "invited", user: { ...user, id: String(index) } })) });
    assert.match(full, /The stage is full/);
    assert.match(full, /<button[^>]*disabled[^>]*><span[^>]*>Approve</);
    assert.match(full, /<button[^>]*disabled[^>]*><span[^>]*>Invite</);
  });

  it("sends existing stage commands and searches through the BFF", async () => {
    const original = globalThis.fetch;
    const calls: { url: string; init?: RequestInit }[] = [];
    globalThis.fetch = async (input, init) => {
      calls.push({ url: String(input), init });
      return Response.json({ data: [user] });
    };
    try {
      assert.deepEqual(await liveSafetyService.searchViewers("live", "Ada Smith"), [user]);
      await liveSafetyService.inviteGuest("live", "guest", "cohost");
      await liveSafetyService.decideRequest("live", "request", "approve");
      await liveSafetyService.muteGuest("live", "guest", true);
      await liveSafetyService.removeGuest("live", "guest");
      assert.deepEqual(calls.map((call) => [call.init?.method, call.url]), [
        ["GET", "/bff/api/v1/lives/live/viewers?q=Ada+Smith"],
        ["POST", "/bff/api/v1/lives/live/guests/invitations"],
        ["POST", "/bff/api/v1/lives/live/guests/requests/request/approve"],
        ["POST", "/bff/api/v1/lives/live/guests/guest/mute"],
        ["POST", "/bff/api/v1/lives/live/guests/guest/remove"],
      ]);
      assert.deepEqual(JSON.parse(String(calls[1]?.init?.body)), { userId: "guest", role: "cohost" });
      assert.deepEqual(JSON.parse(String(calls[3]?.init?.body)), { audio: true });
    } finally {
      globalThis.fetch = original;
    }
  });

});
