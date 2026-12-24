import type { UserSummary } from "./models.type";

export interface LiveStage {
  readonly liveId: string;
  readonly myRole: "host" | "guest" | "viewer";
  readonly streamers: readonly {
    readonly slotId: string;
    readonly user: UserSummary;
    readonly role: "host" | "guest";
    readonly state: string;
    readonly audioMuted: boolean;
    readonly videoMuted: boolean;
    readonly audioMutedByHost?: boolean;
    readonly videoMutedByHost?: boolean;
    readonly audioMutedBySelf?: boolean;
    readonly videoMutedBySelf?: boolean;
  }[];
  readonly invitations: readonly { readonly id: string; readonly user: UserSummary; readonly state: string }[];
  readonly invitationForMe: { readonly id: string; readonly state: string } | null;
  readonly joinRequests: readonly { readonly id: string; readonly user: UserSummary; readonly state: string }[];
  readonly myJoinRequest: { readonly state: string } | null;
}
