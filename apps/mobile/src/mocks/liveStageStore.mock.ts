import { ApiError } from "@/errors/api.error";
import type { UserSummary } from "@/types";
import { MAXIMUM_STREAMERS_ON_STAGE, type LiveStage, type LiveStagePhase } from "@/types/liveStage.type";

import { getSignedInMockUser } from "./fixtures.mock";
import {
  buildStreamer,
  HOST_INVITES_VIEWER_AFTER_MS,
  INVITE_EXPIRY_MS,
  mockAudienceUser,
  readMockLiveSession,
  seededGuestCountForLive,
  SIMULATED_JOIN_REQUEST_OFFSETS_MS,
  type MockGuestSlot,
  type MockStage,
} from "./liveStageSeeds.mock";
import { summariseUser } from "./userDirectory.mock";

const stagesByLiveId = new Map<string, MockStage>();

export const signedInMockUserSummary = (): UserSummary => summariseUser(getSignedInMockUser());

const nextSlotId = (stage: MockStage) => `slot_${stage.liveId}_${(stage.slotsCreated += 1)}`;

const createMockStage = (liveId: string, now: number): MockStage => {
  const session = readMockLiveSession(liveId);
  const isHostedByMe = session.host.id === signedInMockUserSummary().id;
  const stage: MockStage = {
    liveId,
    host: session.host,
    isHostedByMe,
    openedAt: now,
    streamers: [],
    invitations: [],
    joinRequests: [],
    slotsCreated: 0,
    hasHostInvitedMe: false,
    simulatedJoinRequestsSent: 0,
  };
  const seededGuests = isHostedByMe ? [] : Array.from({ length: seededGuestCountForLive(liveId) }, (_, index) => mockAudienceUser(index));
  stage.streamers = [buildStreamer(session.host, "host", nextSlotId(stage)), ...seededGuests.map((guest) => buildStreamer(guest, "guest", nextSlotId(stage)))];
  return stage;
};

export const isStreamerOnMockStage = (stage: MockStage, userId: string) => stage.streamers.some((streamer) => streamer.user.id === userId);

export const countReservedStageSeats = (stage: MockStage) =>
  stage.streamers.length + stage.invitations.filter((slot) => slot.state === "invited" && !slot.isForMe).length;

export const addGuestToMockStageOrThrow = (stage: MockStage, user: UserSummary, slotId = nextSlotId(stage), stageRole: "speaker" | "cohost" = "speaker", title?: string) => {
  if (isStreamerOnMockStage(stage, user.id)) return;
  if (stage.streamers.length >= MAXIMUM_STREAMERS_ON_STAGE) throw new ApiError(409, "The stage is full. Up to 10 people can be on stage.", "STAGE_FULL");
  stage.streamers.push(buildStreamer(user, "guest", slotId, stageRole, title));
};

export const removeStreamerFromMockStage = (stage: MockStage, userId: string) => {
  stage.streamers = stage.streamers.filter((streamer) => streamer.user.id !== userId || streamer.role === "host");
};

const resolveDueInvitationsAndRequests = (stage: MockStage, now: number) => {
  const myUserId = signedInMockUserSummary().id;
  for (const slot of stage.invitations) {
    if (slot.state !== "invited") continue;
    if (now >= Date.parse(slot.expiresAt)) slot.state = "expired";
    if (slot.state !== "invited" || slot.isForMe || now < slot.resolvesAt) continue;
    slot.state = slot.willAccept && stage.streamers.length < MAXIMUM_STREAMERS_ON_STAGE ? "onStage" : "declined";
    if (slot.state === "onStage") addGuestToMockStageOrThrow(stage, slot.user, slot.id);
  }
  for (const request of stage.joinRequests) {
    if (request.state !== "pending" || request.autoApprovesAt === null || now < request.autoApprovesAt) continue;
    const hasRoom = stage.streamers.length < MAXIMUM_STREAMERS_ON_STAGE;
    request.state = hasRoom ? "approved" : "declined";
    if (hasRoom) addGuestToMockStageOrThrow(stage, request.user);
  }
  if (!stage.isHostedByMe && !stage.hasHostInvitedMe && !isStreamerOnMockStage(stage, myUserId) && now >= stage.openedAt + HOST_INVITES_VIEWER_AFTER_MS) {
    stage.hasHostInvitedMe = true;
    stage.invitations.push(buildMockGuestSlot(stage, signedInMockUserSummary(), now, { resolvesAt: Number.POSITIVE_INFINITY, willAccept: false, isForMe: true }));
  }
  while (stage.isHostedByMe && stage.simulatedJoinRequestsSent < SIMULATED_JOIN_REQUEST_OFFSETS_MS.length) {
    const requestAt = stage.openedAt + SIMULATED_JOIN_REQUEST_OFFSETS_MS[stage.simulatedJoinRequestsSent]!;
    if (now < requestAt) break;
    const requester = mockAudienceUser(16 + stage.simulatedJoinRequestsSent);
    stage.simulatedJoinRequestsSent += 1;
    if (isStreamerOnMockStage(stage, requester.id)) continue;
    stage.joinRequests.push({ id: `jr_${requestAt.toString(36)}`, user: requester, state: "pending", requestedAt: new Date(requestAt).toISOString(), autoApprovesAt: null });
  }
};

export const buildMockGuestSlot = (stage: MockStage, user: UserSummary, now: number, simulation: Pick<MockGuestSlot, "resolvesAt" | "willAccept" | "isForMe">, designation: Pick<MockGuestSlot, "stageRole" | "title"> = {}): MockGuestSlot => ({
  id: nextSlotId(stage),
  liveId: stage.liveId,
  user,
  state: "invited",
  invitedAt: new Date(now).toISOString(),
  expiresAt: new Date(now + INVITE_EXPIRY_MS).toISOString(),
  audioMutedByHost: false,
  videoMutedByHost: false,
  position: stage.streamers.length,
  stageRole: designation.stageRole ?? "speaker",
  ...(designation.title?.trim() ? { title: designation.title.trim() } : {}),
  ...simulation,
});

export const findOrCreateMockStageAdvancedToNow = (liveId: string, now = Date.now()) => {
  const stage = stagesByLiveId.get(liveId) ?? createMockStage(liveId, now);
  stagesByLiveId.set(liveId, stage);
  resolveDueInvitationsAndRequests(stage, now);
  return stage;
};

const describeStagePhase = (stage: MockStage): LiveStagePhase => {
  if (stage.streamers.length > 1) return "onStage";
  return stage.invitations.some((slot) => slot.state === "invited" && !slot.isForMe) ? "inviting" : "idle";
};

const stripSimulationFields = ({ resolvesAt: _r, willAccept: _w, isForMe: _f, ...slot }: MockGuestSlot) => slot;

export const serializeMockStage = (stage: MockStage, now = Date.now()): LiveStage => {
  const myUserId = signedInMockUserSummary().id;
  const invitationForMe = stage.invitations.find((slot) => slot.isForMe && slot.state === "invited");
  const myJoinRequest = [...stage.joinRequests].reverse().find((request) => request.user.id === myUserId);
  return {
    liveId: stage.liveId,
    layout: stage.streamers.length === 1 ? "spotlight" : "grid",
    phase: describeStagePhase(stage),
    serverNow: new Date(now).toISOString(),
    myRole: stage.isHostedByMe ? "host" : isStreamerOnMockStage(stage, myUserId) ? "guest" : "viewer",
    streamers: stage.streamers.map((streamer, position) => ({ ...streamer, position })),
    invitations: stage.invitations.filter((slot) => !slot.isForMe).map(stripSimulationFields),
    joinRequests: stage.joinRequests.filter((request) => request.state === "pending").map(({ autoApprovesAt: _a, ...request }) => request),
    invitationForMe: invitationForMe ? stripSimulationFields(invitationForMe) : null,
    myJoinRequest: myJoinRequest ? (({ autoApprovesAt: _a, ...request }) => request)(myJoinRequest) : null,
  };
};
