import { ApiError } from "@/errors/api.error";
import type { LiveSessionDetails, UserSummary } from "@/types";
import type { LiveStage } from "@/types/liveStage.type";

import { buildMockUserSummary, demoFanAccount, getSignedInMockUser, me } from "./fixtures.mock";
import { createMockRoute, type MockRoute } from "./registry.mock";
import { findDirectoryUserById, summariseUser } from "./userDirectory.mock";

export function createLiveStageMocks(readLive: (id: string) => LiveSessionDetails): MockRoute[] {
  const stages = new Map<string, LiveStage>();
  const read = (id: string): LiveStage => {
    const stage = stages.get(id) ?? {
      liveId: id, myRole: "host", streamers: [{ slotId: `host-${id}`, user: readLive(id).host, role: "host", state: "onStage", audioMuted: false, videoMuted: false }],
      invitations: [], invitationForMe: null, joinRequests: [], myJoinRequest: null,
    } satisfies LiveStage;
    stages.set(id, stage);
    return stage;
  };
  const view = (id: string): LiveStage => {
    const stage = read(id);
    const user = getSignedInMockUser();
    const host = readLive(id).host.id === user.id;
    const invitation = stage.invitations.find((entry) => entry.user.id === user.id && entry.state === "invited");
    const request = stage.joinRequests.find((entry) => entry.user.id === user.id && entry.state === "pending");
    return { ...stage, myRole: host ? "host" : stage.streamers.some((entry) => entry.user.id === user.id && entry.role === "guest") ? "guest" : "viewer",
      invitations: host ? stage.invitations : [], joinRequests: host ? stage.joinRequests : [],
      invitationForMe: invitation ? { id: invitation.id, state: invitation.state } : null, myJoinRequest: request ? { state: request.state } : null };
  };
  const requireHost = (id: string) => {
    if (readLive(id).host.id !== getSignedInMockUser().id) throw new ApiError(403, "Only the host can manage the stage.", "NOT_LIVE_HOST");
  };
  const save = (id: string, stage: LiveStage) => { stages.set(id, stage); return view(id); };
  const addGuest = (stage: LiveStage, user: UserSummary, slotId: string): LiveStage => ({ ...stage,
    streamers: stage.streamers.some((entry) => entry.user.id === user.id) ? stage.streamers : [...stage.streamers, { slotId, user, role: "guest", state: "joining", audioMuted: false, videoMuted: false }],
    invitations: stage.invitations.filter((entry) => entry.user.id !== user.id), joinRequests: stage.joinRequests.filter((entry) => entry.user.id !== user.id) });
  return [
    createMockRoute("GET", "/api/v1/lives/:liveId/stage", ({ params }) => view(params.liveId!)),
    createMockRoute("GET", "/api/v1/lives/:liveId/viewers", ({ params, query }) => {
      requireHost(params.liveId!);
      const users = [summariseUser(me), summariseUser(demoFanAccount), ...Array.from({ length: 4 }, (_, index) => buildMockUserSummary(index))];
      const search = (query.get("q") ?? "").toLowerCase();
      return { data: users.filter((user) => user.id !== readLive(params.liveId!).host.id && `${user.name} ${user.username}`.toLowerCase().includes(search)), nextCursor: null };
    }),
    createMockRoute("POST", "/api/v1/lives/:liveId/guests/invitations", ({ params, body }) => {
      const id = params.liveId!;
      requireHost(id);
      const user = findDirectoryUserById((body as { userId: string }).userId);
      if (!user || user.id === readLive(id).host.id) throw new ApiError(400, "Choose an eligible viewer.", "INVALID_GUEST");
      const stage = read(id);
      if (stage.invitations.some((entry) => entry.user.id === user.id) || stage.streamers.some((entry) => entry.user.id === user.id)) return view(id);
      return save(id, { ...stage, invitations: [...stage.invitations, { id: crypto.randomUUID(), user: summariseUser(user), state: "invited" }] });
    }),
    createMockRoute("POST", "/api/v1/lives/:liveId/guests/invitations/:slotId/:response", ({ params }) => {
      const id = params.liveId!;
      const stage = read(id);
      const invite = stage.invitations.find((entry) => entry.id === params.slotId && entry.user.id === getSignedInMockUser().id);
      if (!invite) throw new ApiError(404, "Invitation not found.", "INVITATION_NOT_FOUND");
      if (params.response === "accept") return save(id, addGuest(stage, invite.user, invite.id));
      if (params.response !== "decline") throw new ApiError(400, "Invalid invitation response.", "INVALID_RESPONSE");
      return save(id, { ...stage, invitations: stage.invitations.filter((entry) => entry.id !== invite.id) });
    }),
    createMockRoute("POST", "/api/v1/lives/:liveId/guests/requests", ({ params }) => {
      const id = params.liveId!;
      const stage = read(id);
      const user = summariseUser(getSignedInMockUser());
      if (user.id === readLive(id).host.id || stage.streamers.some((entry) => entry.user.id === user.id) || stage.joinRequests.some((entry) => entry.user.id === user.id)) return view(id);
      return save(id, { ...stage, joinRequests: [...stage.joinRequests, { id: crypto.randomUUID(), user, state: "pending" }] });
    }),
    createMockRoute("POST", "/api/v1/lives/:liveId/guests/requests/:requestId/:decision", ({ params }) => {
      const id = params.liveId!;
      requireHost(id);
      const stage = read(id);
      const request = stage.joinRequests.find((entry) => entry.id === params.requestId);
      if (!request) throw new ApiError(404, "Join request not found.", "REQUEST_NOT_FOUND");
      if (params.decision === "approve") return save(id, addGuest(stage, request.user, request.id));
      if (params.decision !== "decline") throw new ApiError(400, "Invalid request decision.", "INVALID_DECISION");
      return save(id, { ...stage, joinRequests: stage.joinRequests.filter((entry) => entry.id !== request.id) });
    }),
    createMockRoute("POST", "/api/v1/lives/:liveId/guests/me/leave", ({ params }) => {
      const id = params.liveId!;
      return save(id, { ...read(id), streamers: read(id).streamers.filter((entry) => entry.role === "host" || entry.user.id !== getSignedInMockUser().id) });
    }),
    createMockRoute("POST", "/api/v1/lives/:liveId/guests/me/connection", ({ params, body }) => {
      const id = params.liveId!;
      const connected = (body as { connected: boolean }).connected;
      return save(id, { ...read(id), streamers: read(id).streamers.map((entry) => entry.user.id === getSignedInMockUser().id && entry.role === "guest" ? { ...entry, state: connected ? "onStage" : "reconnecting" } : entry) });
    }),
    createMockRoute("POST", "/api/v1/lives/:liveId/guests/:userId/remove", ({ params }) => {
      const id = params.liveId!;
      requireHost(id);
      return save(id, { ...read(id), streamers: read(id).streamers.filter((entry) => entry.role === "host" || entry.user.id !== params.userId) });
    }),
    createMockRoute("POST", "/api/v1/lives/:liveId/guests/:userId/mute", ({ params, body }) => {
      const id = params.liveId!;
      requireHost(id);
      const input = body as { audio?: boolean; video?: boolean };
      return save(id, { ...read(id), streamers: read(id).streamers.map((entry) => entry.role === "guest" && entry.user.id === params.userId ? {
        ...entry, audioMutedByHost: input.audio ?? entry.audioMutedByHost ?? false, videoMutedByHost: input.video ?? entry.videoMutedByHost ?? false,
        audioMuted: (input.audio ?? entry.audioMutedByHost ?? false) || entry.audioMutedBySelf === true,
        videoMuted: (input.video ?? entry.videoMutedByHost ?? false) || entry.videoMutedBySelf === true,
      } : entry) });
    }),
  ];
}
