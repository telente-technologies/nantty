import assert from "node:assert/strict";
import { test } from "node:test";

import type { LiveStage } from "@/types/liveStage.type";
import { approvedGuestSlot } from "@/utils/liveStage.util";

test("accepted joining guests have a connection slot while unrelated viewers do not", () => {
  const stage: LiveStage = { liveId: "live", myRole: "guest", invitations: [], joinRequests: [], invitationForMe: null, myJoinRequest: null,
    streamers: [{ slotId: "accepted-slot", role: "guest", state: "joining", user: { id: "guest", name: "Guest", username: "guest", avatarUrl: null, verified: false }, audioMuted: false, videoMuted: false }] };
  assert.equal(approvedGuestSlot(stage, "guest"), "accepted-slot");
  assert.equal(approvedGuestSlot(stage, "other"), null);
  assert.equal(approvedGuestSlot({ ...stage, myRole: "viewer" }, "guest"), null);
  assert.equal(approvedGuestSlot({ ...stage, streamers: [{ ...stage.streamers[0]!, state: "invited" }] }, "guest"), null);
});
