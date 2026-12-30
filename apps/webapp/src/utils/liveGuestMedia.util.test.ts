import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { LiveStage } from "../types/liveStage.type";
import { changeGuestMedia } from "./liveGuestMedia.util";
import { applyStageEvent, approvedGuestSlot, guestGrantAllowsPublish } from "./liveStage.util";
import { disposeLiveRoom } from "./liveRoomCleanup.util";
import type { Room } from "livekit-client";

const guest = { id: "guest", name: "Guest", username: "guest", avatarUrl: null, verified: false };
function stage(role: LiveStage["myRole"] = "guest", slotId = "slot", state = "onStage"): LiveStage {
  return {
    liveId: "live", myRole: role,
    streamers: [{ slotId, state, role: "guest", user: guest, audioMuted: false, videoMuted: false }],
    invitations: [], invitationForMe: null, joinRequests: [], myJoinRequest: null,
  };
}

describe("guest media authorization", () => {
  it("requires the current guest slot and a guest publishing grant", () => {
    assert.equal(approvedGuestSlot(stage(), "guest"), "slot");
    assert.equal(approvedGuestSlot(stage("host"), "guest"), null);
    assert.equal(approvedGuestSlot(stage("viewer"), "guest"), null);
    assert.equal(approvedGuestSlot(stage("guest", "slot", "removed"), "guest"), null);
    assert.equal(approvedGuestSlot(stage(), "other"), null);
    assert.equal(guestGrantAllowsPublish({ role: "viewer", canPublish: true }, "slot"), false);
    assert.equal(guestGrantAllowsPublish({ role: "guest", canPublish: false }, "slot"), false);
    assert.equal(guestGrantAllowsPublish({ role: "guest", canPublish: true }, "slot"), true);
    assert.equal(guestGrantAllowsPublish({ role: "guest", canPublish: true }, null), false);
  });

  it("revalidates the exact slot on reconnect and before opening media", async () => {
    let applied = false;
    let updated = false;
    const result = await changeGuestMedia({
      slot: "slot", userId: "guest", enabled: true, isCurrent: () => true,
      fetchStage: async () => stage("guest", "replacement"),
      updateMute: async () => { updated = true; return stage(); },
      apply: async () => { applied = true; return undefined; },
      setStage: () => undefined,
    });

    assert.equal(result, false);
    assert.equal(updated, false);
    assert.equal(applied, false);
  });

  it("revokes a removed slot immediately without revoking a replacement", () => {
    const event = { type: "guest.removed", liveId: "live", slotId: "slot", userId: "guest" };
    assert.equal(approvedGuestSlot(applyStageEvent(stage(), event, "live", "guest"), "guest"), null);
    assert.equal(approvedGuestSlot(applyStageEvent(stage("guest", "replacement"), event, "live", "guest"), "guest"), "replacement");
    assert.equal(approvedGuestSlot(applyStageEvent(stage(), { ...event, liveId: "other" }, "live", "guest"), "guest"), "slot");
  });

  it("stops a track that resolves after removal or teardown", async () => {
    let current = true;
    let stopped = false;
    const result = await changeGuestMedia({
      slot: "slot", userId: "guest", enabled: true, isCurrent: () => current,
      fetchStage: async () => stage(), updateMute: async () => stage(),
      apply: async () => { current = false; return { track: { stop: () => { stopped = true; } } }; },
      setStage: () => undefined,
    });

    assert.equal(result, false);
    assert.equal(stopped, true);
  });

  it("stops local devices synchronously before disconnecting a replaced room", () => {
    const calls: string[] = [];
    const room = {
      removeAllListeners: () => { calls.push("listeners"); },
      localParticipant: { trackPublications: new Map([["mic", { track: { stop: () => calls.push("mic") } }], ["cam", { track: { stop: () => calls.push("camera") } }]]) },
      disconnect: async () => { calls.push("disconnect"); },
    } as unknown as Room;
    disposeLiveRoom(room);
    assert.deepEqual(calls, ["listeners", "mic", "camera", "disconnect"]);
  });

  it("does not start capture when server mute authorization fails", async () => {
    let applied = false;
    await assert.rejects(changeGuestMedia({
      slot: "slot", userId: "guest", enabled: true, isCurrent: () => true,
      fetchStage: async () => stage(), updateMute: async () => { throw new Error("muted by host"); },
      apply: async () => { applied = true; return undefined; }, setStage: () => undefined,
    }));
    assert.equal(applied, false);
  });
});
