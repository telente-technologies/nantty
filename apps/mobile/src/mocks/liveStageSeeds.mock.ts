import type { LiveSessionDetails, UserSummary } from "@/types";
import type { GuestSlot, LiveStageJoinRequest, LiveStageStreamer } from "@/types/liveStage.type";

import { buildMockUserSummary } from "./fixtures.mock";
import { liveMocks } from "./live.mock";
import type { MockRoute } from "./registry.mock";

export interface MockGuestSlot extends Omit<GuestSlot, "state"> {
  state: GuestSlot["state"];
  readonly resolvesAt: number;
  readonly willAccept: boolean;
  readonly isForMe: boolean;
}

export interface MockJoinRequest extends Omit<LiveStageJoinRequest, "state"> {
  state: LiveStageJoinRequest["state"];
  readonly autoApprovesAt: number | null;
}

export interface MockStage {
  readonly liveId: string;
  readonly host: UserSummary;
  readonly isHostedByMe: boolean;
  readonly openedAt: number;
  streamers: LiveStageStreamer[];
  invitations: MockGuestSlot[];
  joinRequests: MockJoinRequest[];
  slotsCreated: number;
  hasHostInvitedMe: boolean;
  simulatedJoinRequestsSent: number;
}

export const INVITE_RESPONSE_DELAY_MS = 2_500;
export const INVITE_EXPIRY_MS = 60_000;
export const VIEWER_REQUEST_AUTO_APPROVE_MS = 3_000;
export const HOST_INVITES_VIEWER_AFTER_MS = 20_000;
export const SIMULATED_JOIN_REQUEST_OFFSETS_MS = [12_000, 40_000, 90_000] as const;

export const hashTextToSeed = (text: string) => [...text].reduce((hash, char) => (Math.imul(hash, 31) + char.charCodeAt(0)) | 0, 7);

export const mockAudienceUser = (index: number) => buildMockUserSummary(30 + index);
export const MOCK_AUDIENCE_SIZE = 24;
export const listMockAudienceUsers = () => Array.from({ length: MOCK_AUDIENCE_SIZE }, (_, index) => mockAudienceUser(index));

const invokeMockGetRoute = <T>(routes: readonly MockRoute[], path: string, params: Record<string, string>): T => {
  const route = routes.find((candidate) => candidate.method === "GET" && candidate.path === path)!;
  return route.handler({ params, query: new URLSearchParams(), body: undefined }) as T;
};

export const readMockLiveSession = (liveId: string) => invokeMockGetRoute<LiveSessionDetails>(liveMocks, "/api/v1/lives/:liveId", { liveId });

export const buildStreamer = (user: UserSummary, role: "host" | "guest", slotId: string, stageRole: "speaker" | "cohost" = "speaker", title?: string): LiveStageStreamer => ({
  slotId,
  user,
  role,
  stageRole,
  ...(title ? { title } : {}),
  state: "onStage",
  audioMuted: false,
  videoMuted: false,
  audioMutedByHost: false,
  videoMutedByHost: false,
  audioMutedBySelf: false,
  videoMutedBySelf: false,
  position: 0,
});

export const seededGuestCountForLive = (liveId: string) => (liveId === "live_s1" ? 5 : liveId === "live_s2" ? 3 : 1);
