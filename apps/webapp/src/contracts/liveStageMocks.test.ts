import assert from "node:assert/strict";
import { test } from "node:test";

import { dispatchMockApiRequest } from "@/mocks/dispatch.mock";
import { demoFanAccount, me, mockSession } from "@/mocks/fixtures.mock";
import { useAuthStore } from "@/store/auth.store";
import type { LiveStage } from "@/types/liveStage.type";
import { stagePollingInterval } from "@/utils/liveStagePolling.util";

const request = async <T = LiveStage>(method: string, path: string, body?: unknown): Promise<T> =>
  await dispatchMockApiRequest(method, path, new URLSearchParams(), body === undefined ? null : new TextEncoder().encode(JSON.stringify(body))) as T;

test("stage polling backs off with realtime and stops for disabled or signed-out viewers", () => {
  assert.equal(stagePollingInterval(true, true), 60_000);
  assert.equal(stagePollingInterval(true, false), 15_000);
  assert.equal(stagePollingInterval(false, true), false);
  assert.equal(stagePollingInterval(false, false), false);
});

test("webapp stage mocks preserve join requests, invitations, host controls and guest presence", async () => {
  const originalUser = mockSession.signedInUserId;
  const originalAuthUser = useAuthStore.getState().user;
  const setActingUser = (user: typeof me) => {
    mockSession.signedInUserId = user.id;
    useAuthStore.getState().setViewerFromSession({ ...user, isCreator: user.id === me.id });
  };
  try {
    setActingUser(me);
    const live = await request<{ id: string }>("POST", "/api/v1/lives", { title: "Stage mock regression" });
    const base = `/api/v1/lives/${live.id}`;
    assert.equal((await request("GET", `${base}/stage`)).myRole, "host");
    const viewers = await request<{ data: { id: string }[] }>("GET", `${base}/viewers`);
    assert.ok(viewers.data.some((user) => user.id === demoFanAccount.id));
    setActingUser(demoFanAccount);
    assert.equal((await request("POST", `${base}/guests/requests`)).myJoinRequest?.state, "pending");
    await assert.rejects(() => request("POST", `${base}/guests/invitations`, { userId: me.id }), { status: 403 });
    setActingUser(me);
    const pending = await request("GET", `${base}/stage`);
    const approved = await request("POST", `${base}/guests/requests/${pending.joinRequests[0]!.id}/approve`);
    assert.equal(approved.joinRequests.length, 0);
    setActingUser(demoFanAccount);
    assert.equal((await request("GET", `${base}/stage`)).myRole, "guest");
    const connected = await request("POST", `${base}/guests/me/connection`, { connected: true });
    assert.equal(connected.streamers.find((entry) => entry.user.id === demoFanAccount.id)?.state, "onStage");
    assert.equal((await request("POST", `${base}/guests/me/leave`)).myRole, "viewer");
    setActingUser(me);
    await request("POST", `${base}/guests/invitations`, { userId: demoFanAccount.id });
    setActingUser(demoFanAccount);
    const invited = await request("GET", `${base}/stage`);
    assert.ok(invited.invitationForMe);
    const declined = await request("POST", `${base}/guests/invitations/${invited.invitationForMe.id}/decline`);
    assert.equal(declined.invitationForMe, null);
    setActingUser(me);
    await request("POST", `${base}/guests/invitations`, { userId: demoFanAccount.id });
    setActingUser(demoFanAccount);
    const invitation = (await request("GET", `${base}/stage`)).invitationForMe!;
    assert.equal((await request("POST", `${base}/guests/invitations/${invitation.id}/accept`)).myRole, "guest");
    setActingUser(me);
    const muted = await request("POST", `${base}/guests/${demoFanAccount.id}/mute`, { audio: true, video: true });
    assert.ok(muted.streamers.some((entry) => entry.user.id === demoFanAccount.id && entry.audioMuted && entry.videoMuted));
    await request("POST", `${base}/guests/${demoFanAccount.id}/remove`);
    setActingUser(demoFanAccount);
    assert.equal((await request("GET", `${base}/stage`)).myRole, "viewer");
    assert.equal((await request("GET", "/api/v1/lives/live_s0/stage")).streamers.length, 1);
  } finally {
    mockSession.signedInUserId = originalUser;
    useAuthStore.getState().setViewerFromSession(originalAuthUser);
  }
});
