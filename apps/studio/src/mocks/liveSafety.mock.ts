import type { LiveSafetyState, LiveStage, StageGuest } from "@/types";

import { ApiError } from "@/errors/api.error";
import { createMockRoute, type MockRoute } from "./registry.mock";

const MOCK_PAUSED_LIVE_ID = "live_safety_paused";
const appealed = new Set<string>();

const readMockSafety = (liveId: string): LiveSafetyState | null =>
  liveId === MOCK_PAUSED_LIVE_ID
    ? { state: "paused", viewerMessage: "This live is paused while we review it", heldAt: new Date(Date.now() - 120_000).toISOString(), appealable: !appealed.has(liveId), hostReason: "We paused your live because it may show nudity or sexual content.", category: "sexual_explicit" }
    : null;

const MOCK_GUESTS: readonly StageGuest[] = [
  { slotId: "slot_1", role: "host", state: "onStage", user: { id: "u_host", name: "Host", username: "host", avatarUrl: null } },
  { slotId: "slot_2", role: "guest", state: "onStage", audioMuted: true, audioMutedBySelf: true, audioMutedByHost: false, user: { id: "u_guest_1", name: "Bisola Ade", username: "bisola.ade", avatarUrl: null } },
];
const viewer = { id: "u_viewer_1", name: "Ada James", username: "ada", avatarUrl: null };
const stages = new Map<string, LiveStage>();
const readStage = (liveId: string): LiveStage => {
  const stage = stages.get(liveId) ?? { myRole: "host", streamers: MOCK_GUESTS, invitations: [], joinRequests: [] };
  stages.set(liveId, stage);
  return stage;
};

export const liveSafetyMocks: MockRoute[] = [
  createMockRoute("GET", "/api/v1/lives/:liveId/safety", ({ params }) => ({ safety: readMockSafety(params.liveId!) })),
  createMockRoute("GET", "/api/v1/lives/:liveId/stage", ({ params }) => readStage(params.liveId!)),
  createMockRoute("POST", "/api/v1/lives/:liveId/stage/monitor-token", () => { throw new ApiError(503, "Stage media is unavailable in mock mode."); }),
  createMockRoute("GET", "/api/v1/lives/:liveId/viewers", ({ query }) => ({ data: [viewer].filter((user) => `${user.name} ${user.username}`.toLowerCase().includes((query.get("q") ?? "").toLowerCase())), nextCursor: null })),
  createMockRoute("POST", "/api/v1/lives/:liveId/guests/invitations", ({ params, body }) => {
    const stage = readStage(params.liveId!);
    const userId = (body as { userId?: string } | null)?.userId;
    const updated = { ...stage, invitations: userId === viewer.id && !stage.invitations.some((invite) => invite.user.id === userId) ? [...stage.invitations, { id: "invite_1", state: "invited", user: viewer }] : stage.invitations };
    stages.set(params.liveId!, updated);
    return updated;
  }),
  createMockRoute("POST", "/api/v1/lives/:liveId/guests/requests/:requestId/:decision", ({ params }) => {
    const stage = readStage(params.liveId!);
    const request = stage.joinRequests.find((item) => item.id === params.requestId);
    const updated = { ...stage, joinRequests: stage.joinRequests.filter((item) => item.id !== params.requestId), streamers: request && params.decision === "approve" ? [...stage.streamers, { slotId: request.id, role: "guest" as const, state: "joining", user: request.user }] : stage.streamers };
    stages.set(params.liveId!, updated);
    return updated;
  }),
  createMockRoute("POST", "/api/v1/lives/:liveId/guests/:userId/remove", ({ params }) => {
    const stage = readStage(params.liveId!);
    const updated = { ...stage, streamers: stage.streamers.filter((guest) => guest.role === "host" || guest.user.id !== params.userId) };
    stages.set(params.liveId!, updated);
    return updated;
  }),
  createMockRoute("POST", "/api/v1/lives/:liveId/guests/:userId/mute", ({ params, body }) => {
    const stage = readStage(params.liveId!);
    const audio = (body as { audio?: boolean } | null)?.audio;
    const updated = { ...stage, streamers: stage.streamers.map((guest) => guest.user.id === params.userId ? { ...guest, audioMutedByHost: audio ?? guest.audioMutedByHost ?? false, audioMuted: (audio ?? guest.audioMutedByHost ?? false) || guest.audioMutedBySelf === true } : guest) };
    stages.set(params.liveId!, updated);
    return updated;
  }),
  createMockRoute("POST", "/api/v1/live-safety/:liveId/appeal", ({ params }) => {
    appealed.add(params.liveId!);
    return { status: "received", incidentId: `inc_${params.liveId!}` };
  }),
  createMockRoute("POST", "/api/v1/reports", () => ({ id: `rep_${Date.now().toString(36)}`, status: "received", priority: "normal" })),
];
