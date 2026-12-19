import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { RemoteParticipant, RemoteTrack } from "livekit-client";

import { StageConversationMedia } from "@/components/live/stageConversationMedia";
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
    assert.match(host, />Connect to guests</);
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
      await liveSafetyService.issueStageMonitorToken("live");
      assert.deepEqual(calls.map((call) => [call.init?.method, call.url]), [
        ["GET", "/bff/api/v1/lives/live/viewers?q=Ada+Smith"],
        ["POST", "/bff/api/v1/lives/live/guests/invitations"],
        ["POST", "/bff/api/v1/lives/live/guests/requests/request/approve"],
        ["POST", "/bff/api/v1/lives/live/guests/guest/mute"],
        ["POST", "/bff/api/v1/lives/live/guests/guest/remove"],
        ["POST", "/bff/api/v1/lives/live/stage/monitor-token"],
      ]);
      assert.deepEqual(JSON.parse(String(calls[1]?.init?.body)), { userId: "guest", role: "cohost" });
      assert.deepEqual(JSON.parse(String(calls[3]?.init?.body)), { audio: true });
    } finally {
      globalThis.fetch = original;
    }
  });

  it("subscribes only to guests and avoids duplicate playback", () => {
    const attached: object[] = [];
    const detached: object[] = [];
    const media = new StageConversationMedia({ appendChild: (element: object) => attached.push(element) } as unknown as HTMLElement, "guest");
    const makeTrack = (sid: string) => {
      const element = { setAttribute: () => undefined, remove: () => detached.push(element) };
      return { sid, kind: "audio", attach: () => element, detach: () => undefined } as unknown as RemoteTrack;
    };
    const first = makeTrack("audio");
    const replacement = makeTrack("audio");
    const subscriptionChanges: boolean[] = [];
    const publication = { isDesired: false, track: first, setSubscribed: (value: boolean) => subscriptionChanges.push(value) };
    const participant = { identity: "guest", trackPublications: new Map([["audio", publication]]) } as unknown as RemoteParticipant;
    const hostParticipant = { identity: "host", trackPublications: new Map([["host", { ...publication, track: makeTrack("host") }]]) } as unknown as RemoteParticipant;
    const guests = [...stage.streamers, { slotId: "guest", role: "guest" as const, state: "onStage", user }];
    media.sync([participant, hostParticipant], guests);
    assert.deepEqual(subscriptionChanges, [true]);
    assert.equal(attached.length, 1);
    media.attach(first, "guest", guests);
    assert.equal(attached.length, 1);
    media.attach(replacement, "guest", guests);
    media.detach(first);
    assert.equal(attached.length, 2);
    assert.equal(detached.length, 1);
    publication.isDesired = true;
    media.sync([participant], stage.streamers);
    assert.deepEqual(subscriptionChanges, [true, false]);
    assert.equal(detached.length, 2);
    media.clear();
  });
});
