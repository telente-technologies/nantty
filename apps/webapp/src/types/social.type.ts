import type { Comment, Conversation, ID, LiveSession, Media, Message, MessageReactionSummary, Post, UserSummary } from "./models.type";
import type { LiveSafetyState } from "./liveSafety.type";
import type { MentionEntity } from "./mentions.type";
import type { ReplyPolicy, SensitiveLabel } from "./postAudience.type";

export type ConversationFilter = "all" | "direct";
export type ClipsFeedTab = "forYou" | "following";
export type CreateMode = "story" | "post" | "product" | "live";
export type PostAudience = "everyone" | "followers";

export interface StoryTrayItem {
  readonly user: UserSummary;
  readonly hasUnseen: boolean;
}

export interface ChatSearchResults {
  readonly conversations: readonly { readonly id: ID; readonly peer: UserSummary; readonly snippet: string }[];
  readonly people: readonly UserSummary[];
}

export type ClipSoundStatus = "available" | "under_copyright_review" | "removed";

export interface ClipSound {
  readonly id: ID;
  readonly title: string;
  readonly owner: UserSummary;
  readonly isOriginal: boolean;
  readonly allowReuse: boolean;
  readonly status: ClipSoundStatus;
  readonly usageCount: number;
  readonly audioUrl?: string | null;
  readonly coverUrl?: string | null;
  readonly sourceClipId?: ID | null;
  readonly savedByViewer?: boolean;
}

export interface Clip extends Post {
  readonly durationSeconds: number;
  readonly shares: number;
  readonly sound?: ClipSound | null;
  readonly promotedLive?: { readonly liveSessionId: ID; readonly title: string; readonly viewers: number } | null;
}

export interface CommentWithReplies extends Comment {
  readonly previewReplies: readonly Comment[];
}

export interface NewCommentInput {
  readonly text: string;
  readonly parentCommentId?: ID;
  readonly asProfileId?: ID;
}

export interface LiveSessionDetails extends LiveSession {
  readonly isFollowingHost: boolean;
  readonly startedAt: string;
}

export interface SuggestedLive {
  readonly id: ID;
  readonly host: UserSummary;
  readonly title: string;
  readonly coverUrl: string | null;
}

export type ClipTransition = "none" | "crossfade" | "slide";

export interface ClipMediaInput {
  readonly mediaId: ID;
  readonly type: "image" | "video";
  readonly trim?: { readonly startMs: number; readonly endMs: number };
}

export interface ClipSlideshowInput {
  readonly durationsMs: readonly number[];
  readonly transition: ClipTransition;
}

export interface PostLocationTag {
  readonly placeId: string;
  readonly name: string;
  readonly area?: string | null;
}

export interface NewPostInput {
  readonly text: string;
  readonly mediaIds: readonly ID[];
  readonly audience: PostAudience;
  readonly asProfileId?: ID;
  readonly kind?: "post" | "clip";
  readonly media?: readonly ClipMediaInput[];
  readonly slideshow?: ClipSlideshowInput;
  readonly look?: string;
  readonly location?: PostLocationTag;
  readonly soundId?: ID;
  readonly mentions?: readonly MentionEntity[];
  readonly replyPolicy?: ReplyPolicy;
  readonly visibility?: "public" | "subscribers";
  readonly sensitiveLabels?: readonly SensitiveLabel[];
  readonly isAiGenerated?: boolean;
  readonly taggedUserIds?: readonly ID[];
  readonly productIds?: readonly ID[];
  readonly quotedPostId?: ID | null;
  readonly replyToComment?: ReplyToComment;
}

export interface ReplyToComment {
  readonly commentId: ID;
  readonly clipId: ID;
  readonly commenterUserId: ID;
}

export interface TagCandidate {
  readonly user: UserSummary;
  readonly canTag: boolean;
  readonly unavailableReason: string | null;
}

export type MediaUploadPurpose =
  | "post"
  | "clip"
  | "story"
  | "avatar"
  | "banner"
  | "product"
  | "chat"
  | "voice"
  | "dispute_evidence"
  | "identity_document"
  | "verification_document";
export type MediaUploadStatus = "uploading" | "processing" | "ready" | "failed";
export type MediaVariantFormat = "avif" | "webp" | "jpeg" | "mp4" | "hls";

export interface MediaVariant {
  readonly url: string;
  readonly width: number;
  readonly height: number;
  readonly format: MediaVariantFormat;
  readonly bitrateKbps?: number;
}

export interface MediaAsset {
  readonly id: ID;
  readonly type: "image" | "video" | "audio";
  readonly status: "processing" | "ready" | "failed";
  readonly width: number;
  readonly height: number;
  readonly durationSeconds?: number;
  readonly blurhash?: string;
  readonly posterUrl?: string;
  readonly hlsUrl?: string;
  readonly variants: readonly MediaVariant[];
}

export interface CreateUploadSessionRequest {
  readonly fileName: string;
  readonly mimeType: string;
  readonly sizeBytes: number;
  readonly purpose: MediaUploadPurpose;
  readonly sha256?: string;
}

export interface UploadSession {
  readonly uploadId: ID;
  readonly mediaId?: ID;
  readonly mode?: "single" | "multipart";
  readonly partSizeBytes?: number;
  readonly partCount?: number;
  readonly chunkSizeBytes: number;
  readonly totalChunks: number;
  readonly uploadedChunks: readonly number[];
}

export interface UploadSessionStatus {
  readonly status: MediaUploadStatus;
  readonly uploadedChunks: readonly number[];
  readonly media?: MediaAsset;
}

export interface CompletedUpload {
  readonly mediaId: ID;
  readonly status: "processing";
}

export type AdPlacement = "feed" | "clips" | "stories" | "mart" | "search" | "live_discovery" | "live" | "feedCommentThread";
export type AdEventType = "impression" | "click" | "card_view";

export interface AdEvent {
  readonly campaignId: ID;
  readonly placement: AdPlacement;
  readonly type: AdEventType;
  readonly itemId: ID;
  readonly token?: string;
  readonly cardIndex?: number;
}

export interface NewStoryInput {
  readonly mediaId: ID;
  readonly media: Media;
}

export type CreatorProgramStatus = "none" | "pending" | "approved" | "rejected" | "suspended";

export interface CreatorStatus {
  readonly status: CreatorProgramStatus;
  readonly canGoLive: boolean;
  readonly tier?: string;
}

export interface LiveSessionDetails {
  readonly access?: { readonly allowed: boolean; readonly reason: string };
  readonly safety?: LiveSafetyState | null;
  readonly coverUrl?: string | null;
  readonly playbackUrl?: string | null;
  readonly coinDonationsEnabled?: boolean;
  readonly hostIsCreator?: boolean;
  readonly pinnedProductId?: ID | null;
  readonly hostRanking?: LiveHostRanking | null;
}

export interface LiveHostRanking {
  readonly globalRank: number;
  readonly categoryRank: number | null;
  readonly category: string | null;
  readonly period: "day" | "week" | "month" | "all";
}

export interface CoinBalance {
  readonly coins: number;
  readonly earnedCoins: number;
}

export interface CoinActivityEntry {
  readonly id: ID;
  readonly transactionId: ID;
  readonly type: "credit" | "debit";
  readonly coins: number;
  readonly balanceAfter: number;
  readonly createdAt: string;
}

export interface CoinPackage {
  readonly id: ID;
  readonly coins: number;
  readonly bonusCoins?: number;
  readonly price: import("./money.type").Money;
  readonly billingNote?: string;
}

export type CoinPurchaseChannel = "web_checkout" | "store_iap";

export interface StartedCoinPurchase {
  readonly reference: string;
  readonly purchaseChannel: CoinPurchaseChannel;
  readonly authorizationUrl?: string;
}

export interface VerifiedCoinPurchase {
  readonly status: "succeeded" | "pending" | "failed";
  readonly coins: number;
}

export interface CoinTransferQuote {
  readonly coins: number;
  readonly feeCoins: number;
  readonly netCoins: number;
  readonly feePercent: number;
  readonly feeBasisPoints: number;
}

export interface CoinTransferReceipt {
  readonly transferId: ID;
  readonly coins: number;
  readonly feeCoins: number;
  readonly netCoins: number;
  readonly balance: number;
}

export type TipTargetType = "post" | "clip" | "live";

export interface SendTipInput {
  readonly targetType: TipTargetType;
  readonly targetId: ID;
  readonly coins: number;
}

export interface TipReceipt {
  readonly tipId: ID;
  readonly coins: number;
  readonly balance: number;
}

export type ConversationMemberRole = "owner" | "admin" | "member";

export interface ConversationMember {
  readonly user: UserSummary;
  readonly role: ConversationMemberRole;
}

export interface GroupConversationDetails {
  readonly conversation: Conversation;
  readonly members: readonly ConversationMember[];
}

export interface NewGroupConversationInput {
  readonly encryptedAttributes: string;
  readonly photoMediaId?: ID;
  readonly memberIds: readonly ID[];
}

export interface NewChannelInput {
  readonly name: string;
  readonly description?: string;
  readonly photoMediaId?: ID;
}

export interface ConversationSettingsUpdate {
  readonly name?: string;
  readonly encryptedAttributes?: string;
  readonly photoMediaId?: ID | null;
  readonly disappearingMessagesSeconds?: number | null;
  readonly onlyAdminsCanMentionAll?: boolean;
}

export interface OutgoingVoiceNote {
  readonly kind: "voice";
  readonly mediaId: ID;
  readonly durationSeconds: number;
}

export type RealtimeServerEvent =
  | { readonly type: "message.created"; readonly message: Message }
  | { readonly type: "message.updated"; readonly message: Message }
  | { readonly type: "conversation.updated"; readonly conversation: Conversation }
  | { readonly type: "typing"; readonly conversationId: ID; readonly user: UserSummary; readonly isTyping: boolean }
  | {
      readonly type: "reaction";
      readonly conversationId: ID;
      readonly messageId: ID;
      readonly reactions: readonly MessageReactionSummary[];
    }
  | { readonly type: "pong" };

export interface UpdateSoundInput {
  readonly title?: string;
  readonly allowReuse?: boolean;
}

export interface CoinConversionQuote {
  readonly coins: number;
  readonly valuePerCoin: import("./money.type").Money;
  readonly cash: import("./money.type").Money;
  readonly minimumPayout: import("./money.type").Money;
  readonly conversionFee: import("./money.type").Money;
  readonly held: import("./money.type").Money;
  readonly netPayable: import("./money.type").Money;
}

export interface CoinConversionReceipt {
  readonly coins: number;
  readonly cash: import("./money.type").Money;
  readonly earnedCoinsRemaining: number;
  readonly minimumPayout: import("./money.type").Money;
}
