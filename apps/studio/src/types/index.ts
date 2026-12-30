export type ID = string;
export type ISODate = string;

export interface User {
  readonly id: ID;
  readonly name: string;
  readonly username: string;
  readonly avatarUrl: string | null;
  readonly email: string | null;
  readonly isCreator: boolean;
  readonly channelHandle: string;
  readonly hasStore: boolean;
  readonly storeId: ID | null;
}

export interface AuthSession {
  readonly accessToken: string;
  readonly refreshToken: string;
  readonly expiresIn?: number;
  readonly user: User;
}

export type LiveState = "idle" | "connecting" | "live" | "ended";

export type LiveCategory = "justChatting" | "gaming" | "music" | "irl" | "education" | "shopping";

export interface LiveTopDonor {
  readonly userId: ID;
  readonly username: string;
  readonly name: string;
  readonly avatarUrl: string | null;
  readonly coins: number;
}

export interface LiveEarnings {
  readonly donorCount: number;
  readonly coins: number;
  readonly creatorCoins: number;
  readonly donationCount: number;
  readonly topDonors: readonly LiveTopDonor[];
}

export interface LiveAnalyticsSummaryWire {
  readonly liveId: ID;
  readonly uniqueViewers: number;
  readonly peakViewers: number;
  readonly comments: number;
  readonly uniqueCommenters: number;
  readonly stageGuests: number;
  readonly productsAdded: number;
  readonly newFollowers: number | null;
  readonly startedAt: ISODate | null;
  readonly endedAt: ISODate | null;
  readonly durationSeconds: number;
  readonly totalWatchSeconds: number;
  readonly averageWatchSeconds: number;
}

export interface HostRanking {
  readonly globalRank: number;
  readonly categoryRank: number | null;
  readonly category: string | null;
  readonly period: string;
}

export interface Money {
  readonly amountMinor: number;
  readonly currency: string;
}

export interface LiveProduct {
  readonly id: ID;
  readonly title: string;
  readonly price: Money;
  readonly imageUrl: string | null;
  readonly pinned: boolean;
}

export interface LiveComment {
  readonly id: ID;
  readonly authorName: string;
  readonly text: string;
  readonly createdAt: ISODate;
  readonly nextCommentAt?: ISODate;
}

export interface Page<T> {
  readonly data: readonly T[];
  readonly nextCursor: string | null;
}

export interface LiveCommentWire {
  readonly id: ID;
  readonly author: { readonly id: ID; readonly name: string; readonly username: string; readonly avatarUrl: string | null };
  readonly text: string;
  readonly createdAt: ISODate;
  readonly nextCommentAt?: ISODate;
}

export interface LiveCoinDonationSummaryWire {
  readonly liveId: ID;
  readonly donorCount: number;
  readonly donationCount: number;
  readonly coins: number;
  readonly creatorCoins: number;
  readonly topDonors: readonly LiveTopDonor[];
}

export interface LiveSession {
  readonly id: ID;
  readonly title: string;
  readonly category: LiveCategory;
  readonly earnings: LiveEarnings;
  readonly state: LiveState;
  readonly createdAt: ISODate;
  readonly startedAt: ISODate | null;
  readonly endedAt: ISODate | null;
  readonly viewers: number;
  readonly peakViewers: number;
  readonly hlsUrl: string | null;
  readonly scheduledAt: ISODate | null;
}

export interface LiveDetail extends Omit<LiveSession, "createdAt"> {
  readonly storeId: ID | null;
  readonly hostRanking: HostRanking | null;
  readonly hostId: ID | null;
}

export interface StoreOption {
  readonly id: ID;
  readonly name: string;
  readonly isCurrent: boolean;
}

export interface MyStoreWire {
  readonly storeId: ID;
  readonly storeName: string;
  readonly role: string;
  readonly isCurrent: boolean;
}

export interface StreamKey {
  readonly ingestUrl: string;
  readonly streamKey: string;
}

export interface LiveProductPinWire {
  readonly productId: ID;
  readonly pinned: boolean;
}

export interface StudioLiveWire {
  readonly id: ID;
  readonly title: string;
  readonly category: LiveCategory;
  readonly state: LiveState;
  readonly createdAt: ISODate;
  readonly startedAt: ISODate | null;
  readonly endedAt: ISODate | null;
  readonly viewers: number;
  readonly peakViewers: number;
  readonly streamKeyHint: string | null;
  readonly ingestProtocol: string | null;
  readonly hlsUrl: string | null;
  readonly earnings: { readonly coins: number; readonly giftCount: number };
  readonly recordEnabled: boolean;
  readonly visibility: string;
  readonly products: readonly LiveProductPinWire[];
  readonly scheduledAt?: ISODate | null;
}

export interface LiveSessionWire {
  readonly id: ID;
  readonly title: string;
  readonly category: LiveCategory;
  readonly state: LiveState;
  readonly viewers: number;
  readonly peakViewers: number;
  readonly startedAt: ISODate | null;
  readonly endedAt: ISODate | null;
  readonly playbackUrl: string | null;
  readonly storeId?: ID | null;
  readonly hostRanking?: HostRanking | null;
  readonly scheduledAt?: ISODate | null;
  readonly host?: { readonly id: ID; readonly name?: string; readonly username?: string };
}

export interface StreamKeyWire {
  readonly liveId: ID;
  readonly protocol: string;
  readonly ingestUrl: string;
  readonly streamKey: string;
  readonly streamKeyHint: string;
  readonly issuedAt: ISODate;
}

export interface LiveCoinDonationSummaryWire {
  readonly liveId: ID;
  readonly donorCount: number;
  readonly donationCount: number;
  readonly coins: number;
  readonly creatorCoins: number;
  readonly topDonors: readonly LiveTopDonor[];
}

export interface SellerProductWire {
  readonly id: ID;
  readonly name: string;
  readonly status: string;
  readonly images: readonly { readonly url: string }[];
  readonly variants: readonly { readonly price: Money }[];
}

export type OverlayLayerType = "text" | "image" | "shape" | "countdown" | "ticker";

export interface OverlayLayer {
  readonly id: ID;
  readonly type: OverlayLayerType;
  readonly name: string;
  readonly x: number;
  readonly y: number;
  readonly width: number;
  readonly height: number;
  readonly zIndex: number;
  readonly opacity: number;
  readonly text?: string;
  readonly fontSize?: number;
  readonly color?: string;
  readonly background?: string;
  readonly src?: string;
  readonly radius?: number;
}

export interface OverlayScene {
  readonly id: ID;
  readonly liveId: ID;
  readonly name: string;
  readonly layers: readonly OverlayLayer[];
}

export interface LiveSafetyState {
  readonly state: "paused" | "warning";
  readonly viewerMessage: string;
  readonly heldAt: ISODate | null;
  readonly hostReason?: string;
  readonly category?: string;
  readonly appealable: boolean;
  readonly warningMessage?: string;
  readonly warnedAt?: ISODate;
}

export interface StageGuest {
  readonly slotId: ID;
  readonly role: "host" | "guest";
  readonly state: string;
  readonly audioMuted?: boolean;
  readonly videoMuted?: boolean;
  readonly audioMutedByHost?: boolean;
  readonly videoMutedByHost?: boolean;
  readonly audioMutedBySelf?: boolean;
  readonly videoMutedBySelf?: boolean;
  readonly user: { readonly id: ID; readonly name: string; readonly username: string; readonly avatarUrl: string | null };
}

export interface LiveStage {
  readonly myRole: "host" | "guest" | "viewer";
  readonly streamers: readonly StageGuest[];
  readonly invitations: readonly { readonly id: ID; readonly state: string; readonly user: StageGuest["user"] }[];
  readonly joinRequests: readonly { readonly id: ID; readonly state: string; readonly user: StageGuest["user"] }[];
}

export type GuestReportReason = "child_safety" | "self_harm" | "violence" | "sexual_content" | "hate" | "harassment" | "scam" | "intellectual_property" | "other";
