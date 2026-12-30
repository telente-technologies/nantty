import type { GuestReportReason, ID, LiveSafetyState, LiveStage, Page, StageGuest } from "@/types";

import { sendRequestToStudioServer } from "./clientApi.service";

const createIdempotencyKey = (prefix: string) => `${prefix}_${crypto.randomUUID()}`;

export const liveSafetyService = {
  fetchLiveSafety: async (liveId: ID) => (await sendRequestToStudioServer<{ readonly safety: LiveSafetyState | null }>(`/api/v1/lives/${liveId}/safety`)).safety,
  appealLiveSafetyHold: (liveId: ID, message: string) =>
    sendRequestToStudioServer<{ readonly status: "received" }>(`/api/v1/live-safety/${liveId}/appeal`, { method: "POST", body: { message }, idempotencyKey: createIdempotencyKey("appeal") }),
  fetchStage: (liveId: ID) => sendRequestToStudioServer<LiveStage>(`/api/v1/lives/${liveId}/stage`),
  issueStageMonitorToken: (liveId: ID) =>
    sendRequestToStudioServer<{ readonly url: string; readonly token: string; readonly role: string; readonly canPublish: boolean }>(`/api/v1/lives/${liveId}/stage/monitor-token`, { method: "POST" }),
  searchViewers: async (liveId: ID, query: string) =>
    (await sendRequestToStudioServer<Page<StageGuest["user"]>>(`/api/v1/lives/${liveId}/viewers`, { query: { q: query } })).data,
  inviteGuest: (liveId: ID, userId: ID, role: "speaker" | "cohost") =>
    sendRequestToStudioServer<LiveStage>(`/api/v1/lives/${liveId}/guests/invitations`, { method: "POST", body: { userId, role } }),
  decideRequest: (liveId: ID, requestId: ID, decision: "approve" | "decline") =>
    sendRequestToStudioServer<LiveStage>(`/api/v1/lives/${liveId}/guests/requests/${requestId}/${decision}`, { method: "POST" }),
  removeGuest: (liveId: ID, userId: ID) =>
    sendRequestToStudioServer<LiveStage>(`/api/v1/lives/${liveId}/guests/${userId}/remove`, { method: "POST" }),
  muteGuest: (liveId: ID, userId: ID, audio: boolean) =>
    sendRequestToStudioServer<LiveStage>(`/api/v1/lives/${liveId}/guests/${userId}/mute`, { method: "POST", body: { audio } }),
  reportGuest: (liveId: ID, guestUserId: ID, reason: GuestReportReason, details: string) =>
    sendRequestToStudioServer<{ readonly id: ID; readonly status: "received" }>("/api/v1/reports", {
      method: "POST",
      body: { targetType: "user", targetId: guestUserId, reportedUserId: guestUserId, reason, details: [`Reported from the control room of live ${liveId}.`, details].filter(Boolean).join(" ").slice(0, 500) },
      idempotencyKey: createIdempotencyKey("report"),
    }),
};
