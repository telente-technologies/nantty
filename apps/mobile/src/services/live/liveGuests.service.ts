import type { UserSummary } from "@/types";
import type { LiveStage, LiveStageInviteRole, MuteStreamerInput } from "@/types/liveStage.type";

import { api } from "../core/apiClient.service";

const livePath = (liveId: string) => `/api/v1/lives/${liveId}`;

export const liveGuestsService = {
  fetchLiveStage: (liveId: string) => api.get<LiveStage>(`${livePath(liveId)}/stage`),
  searchLiveViewersToInvite: (liveId: string, query: string) => api.getList<UserSummary>(`${livePath(liveId)}/viewers`, { q: query }),
  inviteViewerToStage: (liveId: string, userId: string, role: LiveStageInviteRole = "speaker", title?: string) =>
    api.post<LiveStage>(`${livePath(liveId)}/guests/invitations`, { userId, role, ...(title?.trim() ? { title: title.trim() } : {}) }),
  respondToStageInvitation: (liveId: string, slotId: string, response: "accept" | "decline") =>
    api.post<LiveStage>(`${livePath(liveId)}/guests/invitations/${slotId}/${response}`),
  requestToJoinStage: (liveId: string) => api.post<LiveStage>(`${livePath(liveId)}/guests/requests`),
  decideStageJoinRequest: (liveId: string, requestId: string, decision: "approve" | "decline") =>
    api.post<LiveStage>(`${livePath(liveId)}/guests/requests/${requestId}/${decision}`),
  removeGuestFromStage: (liveId: string, userId: string) => api.post<LiveStage>(`${livePath(liveId)}/guests/${userId}/remove`),
  muteStreamer: (liveId: string, userId: string, input: MuteStreamerInput) => api.post<LiveStage>(`${livePath(liveId)}/guests/${userId}/mute`, input),
  leaveStage: (liveId: string) => api.post<LiveStage>(`${livePath(liveId)}/guests/me/leave`),
};
