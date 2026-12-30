import type { DecidedAd, SponsoredPlacementView } from "../../../interfaces/adDecisions.interface.js";
import type { HandlerContext } from "../../../types/handlerContext.type.js";
import type { MediaView, PostView } from "../../posts/models/post.model.js";
import { buildPostViews } from "../../posts/services/postView.service.js";
import { postRepository } from "../../posts/repositories/post.repository.js";
import { accountControlsRepository } from "../../accountControls/repositories/accountControls.repository.js";
import { blockRepository } from "../../blocks/repositories/block.repository.js";

const organicPostsBeforeFirstAd = 3;
const minimumOrganicPostsForAd = 4;

function placementLabel(label: string): SponsoredPlacementView["label"] {
  if (label === "Promoted" || label === "Boosted") return label;
  return "Sponsored";
}

export function toSponsoredPlacement(ad: DecidedAd): SponsoredPlacementView {
  const creative = ad.creative;
  return {
    campaignId: ad.adId, label: placementLabel(ad.label), advertiserName: creative.identity.name,
    ...(creative.callToAction === "" ? {} : { ctaLabel: creative.callToAction }),
    ...(creative.destination.url === null ? {} : { ctaUrl: creative.destination.url }),
    adType: creative.type, impressionToken: ad.impressionToken, destination: creative.destination, mediaClickable: creative.mediaClickable,
    ...(ad.clickLinks === null ? {} : { clickLinks: ad.clickLinks }),
    ...(creative.cards === undefined ? {} : { cards: creative.cards }),
    ...(creative.app === undefined ? {} : { app: creative.app }),
    ...(creative.promoted === undefined ? {} : { promoted: creative.promoted }),
  };
}

export function buildSponsoredPostView(ad: DecidedAd, now: Date): PostView {
  const creative = ad.creative;
  const media: MediaView[] = creative.media.map((item) => ({
    id: item.id, type: item.kind === "video" ? "video" : "image", url: item.url, posterUrl: item.posterUrl, hlsUrl: null, width: item.width, height: item.height,
    ...(item.durationSeconds === null ? {} : { durationSeconds: item.durationSeconds }), blurhash: null, status: "ready",
  }));
  return {
    id: `ad-${ad.adId}`, kind: "post", author: { id: creative.source.id, name: creative.identity.name, username: creative.identity.handle, avatarUrl: creative.identity.avatarUrl, verified: creative.identity.verifiedBusiness, isCreator: false }, postedAs: null,
    createdAt: now.toISOString(), text: creative.primaryText, media, likes: 0, comments: 0, reposts: 0, reposted: false, views: 0, liked: false, bookmarked: false, isSaved: false, saveCount: 0,
    isFollowingAuthor: false, shares: 0, durationSeconds: null, friendsLiked: null, products: [], sponsored: toSponsoredPlacement(ad), topics: [], location: null, slideshow: null,
    subscriberOnly: false, viewerHasAccess: true, resharedFrom: null, resharedFromUnavailable: false, isQuote: false, quotes: 0, replyPolicy: "off", commentAudience: "everyone", viewerCanReply: false,
    viewerCanDownload: false, replyRestriction: null, sensitive: null, isAiGenerated: false, isPinned: false, pinnedAt: null, pinnedCommentId: null, viewerNotificationsMuted: false, mentions: [], linkPreview: null, taggedUsers: [], taggedUsersCount: 0, look: null,
  };
}

export function advertiserAccountIdForAd(ad: DecidedAd, sourcePostAuthorId: string | null): string | null {
  if (sourcePostAuthorId !== null) return sourcePostAuthorId;
  if (ad.creative.promoted?.kind === "profile" && ad.creative.promoted.id !== "") return ad.creative.promoted.id;
  if ((ad.creative.source.type === "profile" || ad.creative.source.type === "account") && ad.creative.source.id !== "") return ad.creative.source.id;
  return null;
}

export function advertiserStoreIdForAd(ad: DecidedAd): string | null {
  if (ad.creative.promoted?.kind === "store" && ad.creative.promoted.id !== "") return ad.creative.promoted.id;
  if (ad.creative.source.type === "store" && ad.creative.source.id !== "") return ad.creative.source.id;
  if (ad.creative.destination.type === "store" && ad.creative.destination.targetId) return ad.creative.destination.targetId;
  return null;
}

async function resolveAdvertiserAccountId(context: HandlerContext, ad: DecidedAd, sourcePostAuthorId: string | null): Promise<string | null> {
  const accountId = advertiserAccountIdForAd(ad, sourcePostAuthorId);
  if (accountId !== null) return accountId;
  const storeId = advertiserStoreIdForAd(ad);
  if (storeId === null) return null;
  if (context.storeOwners === undefined) throw new Error("Store owner directory unavailable");
  const ownerId = await context.storeOwners.ownerAccountId(storeId);
  if (ownerId === null) throw new Error("Store owner could not be resolved");
  return ownerId;
}

async function viewerExcludesAdvertiser(context: HandlerContext, viewerId: string, ad: DecidedAd, sourcePostAuthorId: string | null): Promise<boolean> {
  const advertiserId = await resolveAdvertiserAccountId(context, ad, sourcePostAuthorId);
  // A store ad with no resolvable owner cannot be checked against the viewer's
  // block/mute controls. Fail closed rather than inserting it without that check.
  if (advertiserId === null) return advertiserStoreIdForAd(ad) !== null;
  if (advertiserId === viewerId) return false;
  const db = context.database.client;
  const [blocked, muted] = await Promise.all([blockRepository.eitherDirection(db, viewerId, advertiserId), accountControlsRepository.isMuted(db, viewerId, advertiserId)]);
  return blocked || muted;
}

async function viewForAd(context: HandlerContext, viewerId: string, ad: DecidedAd, now: Date): Promise<PostView | null> {
  if (ad.creative.source.type !== "post" || ad.creative.source.id === "") {
    if (await viewerExcludesAdvertiser(context, viewerId, ad, null)) return null;
    return buildSponsoredPostView(ad, now);
  }
  const row = await postRepository.findById(context.database.client, ad.creative.source.id);
  if (row === null) return null;
  if (await viewerExcludesAdvertiser(context, viewerId, ad, row.authorId)) return null;
  const [view] = await buildPostViews(context, viewerId, [row]);
  return view === undefined ? null : { ...view, sponsored: toSponsoredPlacement(ad) };
}

export async function insertSponsoredPost(context: HandlerContext, request: { readonly viewerId: string | undefined; readonly views: readonly PostView[]; readonly surface: "feed" | "clips"; readonly pageIndex: number; readonly country: string | null; readonly topics: readonly string[] }): Promise<PostView[]> {
  const views = [...request.views];
  if (request.viewerId === undefined || context.ads === undefined || views.length < minimumOrganicPostsForAd) return views;
  const now = context.clock.now();
  const premiumAdFree = await context.premium.isPremium(request.viewerId).catch(() => false);
  if (premiumAdFree) return views;
  const ad = await context.ads.decide({
    userId: request.viewerId, sessionId: `${request.surface}:${request.viewerId}:${now.toISOString().slice(0, 10)}`, slotKind: request.surface === "clips" ? "clipBetween" : "feedPost",
    neighbourContentIds: views.slice(organicPostsBeforeFirstAd - 1, organicPostsBeforeFirstAd + 1).map((view) => view.id), slotsSinceLastAd: request.pageIndex === 0 ? organicPostsBeforeFirstAd : views.length,
    slotIndex: request.pageIndex * (views.length + 1) + organicPostsBeforeFirstAd, viewer: { country: request.country, topics: request.topics, premiumAdFree },
  });
  if (ad === null) return views;
  const sponsored = await viewForAd(context, request.viewerId, ad, now).catch(() => null);
  if (sponsored === null || views.some((view) => view.id === sponsored.id)) return views;
  views.splice(organicPostsBeforeFirstAd, 0, sponsored);
  return views;
}
