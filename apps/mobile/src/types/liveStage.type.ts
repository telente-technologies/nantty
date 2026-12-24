import type { ID, UserSummary } from "./models.type";

export const MAXIMUM_STREAMERS_ON_STAGE = 10;

export type LiveStagePhase = "idle" | "inviting" | "onStage";
export type LiveStageRole = "host" | "guest" | "viewer";
export type LiveStageInviteRole = "speaker" | "cohost";
export type LiveStageLayout = "grid" | "spotlight";
export type GuestSlotState = "invited" | "joining" | "onStage" | "reconnecting" | "left" | "removed" | "declined" | "expired" | "cancelled" | "failed";

export interface LiveStageStreamer {
  readonly slotId: ID;
  readonly user: UserSummary;
  readonly role: "host" | "guest";
  readonly stageRole?: LiveStageInviteRole;
  readonly title?: string;
  readonly state: GuestSlotState;
  readonly audioMuted: boolean;
  readonly videoMuted: boolean;
  readonly audioMutedByHost?: boolean;
  readonly videoMutedByHost?: boolean;
  readonly audioMutedBySelf?: boolean;
  readonly videoMutedBySelf?: boolean;
  readonly position: number;
}

export interface GuestSlot {
  readonly id: ID;
  readonly liveId: ID;
  readonly user: UserSummary;
  readonly stageRole?: LiveStageInviteRole;
  readonly title?: string;
  readonly state: GuestSlotState;
  readonly invitedAt: string;
  readonly expiresAt: string;
  readonly joinedAt?: string;
  readonly leftAt?: string;
  readonly audioMutedByHost: boolean;
  readonly videoMutedByHost: boolean;
  readonly position: number;
}

export interface LiveStageJoinRequest {
  readonly id: ID;
  readonly user: UserSummary;
  readonly state: "pending" | "approved" | "declined";
  readonly requestedAt: string;
}

export interface LiveStage {
  readonly liveId: ID;
  readonly layout: LiveStageLayout;
  readonly phase: LiveStagePhase;
  readonly serverNow: string;
  readonly myRole: LiveStageRole;
  readonly streamers: readonly LiveStageStreamer[];
  readonly invitations: readonly GuestSlot[];
  readonly joinRequests: readonly LiveStageJoinRequest[];
  readonly invitationForMe: GuestSlot | null;
  readonly myJoinRequest: LiveStageJoinRequest | null;
}

export interface MuteStreamerInput {
  readonly audio?: boolean;
  readonly video?: boolean;
}
