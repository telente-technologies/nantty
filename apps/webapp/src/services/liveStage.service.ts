import type { UserSummary } from "@/types";
import type { LiveStage } from "@/types/liveStage.type";
import { sendListRequestToWebappServer, sendRequestToWebappServer } from "./clientApi.service";

const path = (liveId: string) => `/api/v1/lives/${encodeURIComponent(liveId)}`;
const post = async (url: string, body?: unknown) => {
  const { livekit: _livekit, ...stage } = await sendRequestToWebappServer<LiveStage & { readonly livekit?: unknown }>(url, { method: "POST", body });
  return stage;
};

export const liveStageService = {
  fetch: (id: string) => sendRequestToWebappServer<LiveStage>(`${path(id)}/stage`),
  viewers: (id: string, q: string) => sendListRequestToWebappServer<UserSummary>(`${path(id)}/viewers`, { query: { q } }),
  invite: (id: string, userId: string) => post(`${path(id)}/guests/invitations`, { userId, role: "speaker" }),
  respond: (id: string, slot: string, response: "accept" | "decline") => post(`${path(id)}/guests/invitations/${encodeURIComponent(slot)}/${response}`),
  request: (id: string) => post(`${path(id)}/guests/requests`),
  decide: (id: string, request: string, decision: "approve" | "decline") => post(`${path(id)}/guests/requests/${encodeURIComponent(request)}/${decision}`),
  remove: (id: string, user: string) => post(`${path(id)}/guests/${encodeURIComponent(user)}/remove`),
  mute: (id: string, user: string, input: { audio?: boolean; video?: boolean }) => post(`${path(id)}/guests/${encodeURIComponent(user)}/mute`, input),
  leave: (id: string) => post(`${path(id)}/guests/me/leave`),
  connection: (id: string, connected: boolean) => post(`${path(id)}/guests/me/connection`, { connected }),
  joinLive: (id: string) => sendRequestToWebappServer<void>(`${path(id)}/join`, { method: "POST" }),
  leaveLive: (id: string) => sendRequestToWebappServer<void>(`${path(id)}/leave`, { method: "POST" }),
};
