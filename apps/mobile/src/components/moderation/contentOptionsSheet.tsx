import { useNavigation } from "@react-navigation/native";
import { useQueryClient } from "@tanstack/react-query";
import * as Clipboard from "expo-clipboard";
import type { ReactNode } from "react";
import { useRef, useState } from "react";
import { Share, View } from "react-native";

import { Link24Icon, RocketLaunch24Icon, EyeClosed20Icon, EyeSlash24Icon, ShareFat24Icon, Warning20Icon } from "@/components/icons";
import { ActionSheet } from "@/components/ui/actionSheet";
import { BottomSheet } from "@/components/ui/bottomSheet";
import { Text } from "@/components/ui/text";
import { AuthorActionsSheet } from "./authorActionsSheet";
import { sendFeedFeedbackAndHidePost, type FeedFeedbackType } from "@/services/feed/feedFeedback.service";
import type { ReportTargetType } from "@/services/moderation/reports.service";
import { useAuthStore } from "@/store/auth.store";
import { showToast } from "@/store/toast.store";
import type { ID } from "@/types";
import { requireAuthAfterClosingModal } from "@/utils/requireAuth.util";

import { ReportSheet, type ReportTarget } from "./reportSheet";

export interface ContentOptionsTarget {
  readonly targetType: Extract<ReportTargetType, "post" | "clip" | "live" | "user" | "product" | "store">;
  readonly targetId: ID;
  readonly authorId?: ID | null;
  readonly authorUsername?: string;
  readonly isFollowingAuthor?: boolean;
  readonly interactions?: { readonly likes: number; readonly reposts: number; readonly comments: number; readonly views: number };
  readonly shareUrl?: string;
}

export interface ContentOptionsSheetProps {
  readonly target: ContentOptionsTarget | null;
  readonly onClose: () => void;
  readonly onContentHidden?: (targetId: ID) => void;
  readonly additionalActions?: readonly { readonly label: string; readonly icon: ReactNode; readonly onPress: () => void; readonly destructive?: boolean }[];
  readonly onReport?: () => void;
}

type NavigatorWithRouteNames = {
  getState: () => { routeNames?: readonly string[] } | undefined;
  navigate: (name: string, params?: object) => void;
};

export const PROMOTE_POST_ROUTE_NAME = "PromotePost";

export function openPromotePostScreenIfAvailable(navigation: NavigatorWithRouteNames, postId: ID) {
  let current: NavigatorWithRouteNames | undefined = navigation;
  const routeNames = current.getState()?.routeNames ?? [];
  if (!routeNames.includes(PROMOTE_POST_ROUTE_NAME)) {
    const parent = (navigation as unknown as { getParent?: () => NavigatorWithRouteNames | undefined }).getParent?.();
    current = parent?.getState()?.routeNames?.includes(PROMOTE_POST_ROUTE_NAME) ? parent : undefined;
  }
  if (!current) return false;
  current.navigate(PROMOTE_POST_ROUTE_NAME, { postId });
  return true;
}

export function ContentOptionsSheet({ target, onClose, onContentHidden, additionalActions = [], onReport }: ContentOptionsSheetProps) {
  const navigation = useNavigation() as unknown as NavigatorWithRouteNames;
  const queryClient = useQueryClient();
  const signedInUserId = useAuthStore((state) => state.user?.id ?? null);
  const [reportTarget, setReportTarget] = useState<ReportTarget | null>(null);
  const [authorActionsOpen, setAuthorActionsOpen] = useState(false);
  const [interactionsOpen, setInteractionsOpen] = useState(false);
  const [feedbackPending, setFeedbackPending] = useState(false);
  const feedbackInFlight = useRef(false);
  const [held, setHeld] = useState<ContentOptionsTarget | null>(null);

  const isOwnContent = !!target?.authorId && target.authorId === signedInUserId;
  const canGiveFeedFeedback = !!target && !isOwnContent && (target.targetType === "post" || target.targetType === "clip");
  const canPromote = !!target && isOwnContent && target.targetType === "post";
  const canClaimCopyright = !!target && (target.targetType === "post" || target.targetType === "clip" || target.targetType === "live");

  const hideContentAndSendFeedback = (type: FeedFeedbackType, targetId = target?.targetId) => {
    if (!targetId || feedbackInFlight.current) return;
    feedbackInFlight.current = true;
    setFeedbackPending(true);
    sendFeedFeedbackAndHidePost(queryClient, targetId, type).then(() => {
      onContentHidden?.(targetId);
      showToast(type === "not_interested" ? "We'll show fewer similar posts." : "Post hidden.");
    }).catch(() => showToast("Couldn't update your feed. Try again.", { tone: "error" })).finally(() => {
      feedbackInFlight.current = false;
      setFeedbackPending(false);
    });
  };

  const selectFeedback = (type: FeedFeedbackType) => {
    const targetId = target?.targetId;
    if (requireAuthAfterClosingModal(onClose, () => hideContentAndSendFeedback(type, targetId), "tune your feed")) onClose();
  };

  const openReportSheetForTarget = (initialReason?: ReportTarget["initialReason"]) => {
    if (!target) return;
    setHeld(target);
    const nextReportTarget: ReportTarget = { targetType: target.targetType, targetId: target.targetId, ...(initialReason ? { initialReason } : {}) };
    requireAuthAfterClosingModal(onClose, onReport ?? (() => setReportTarget(nextReportTarget)), "report");
    onClose();
  };

  const shareLinkToContent = () => {
    if (!target?.shareUrl) return;
    onClose();
    Share.share({ message: target.shareUrl }).catch(() => undefined);
  };

  const copyLinkToContent = () => {
    if (!target?.shareUrl) return;
    Clipboard.setStringAsync(target.shareUrl)
      .then(() => showToast("Link copied", { tone: "success" }))
      .catch(() => undefined);
  };

  const promoteOwnPost = () => {
    if (!target) return;
    onClose();
    openPromotePostScreenIfAvailable(navigation, target.targetId);
  };

  const noun = target?.targetType === "clip" ? "clip" : "post";

  return (
    <>
      <ActionSheet
        visible={!!target}
        onClose={onClose}
        closeBeforeSelect={false}
        options={[
          ...(canPromote ? [{ label: "Promote post", icon: <RocketLaunch24Icon />, onPress: promoteOwnPost }] : []),
          ...(target?.shareUrl ? [{ label: "Copy link", icon: <Link24Icon />, onPress: copyLinkToContent }] : []),
          ...additionalActions.map((action) => ({ label: action.label, icon: action.icon, ...(action.destructive ? { destructive: true } : {}), onPress: () => { onClose(); action.onPress(); } })),
          ...(canGiveFeedFeedback
            ? [
                { label: feedbackPending ? "Updating feed…" : "Not interested in this post", detail: `See fewer ${noun}s like this`, icon: <EyeClosed20Icon />, disabled: feedbackPending, onPress: () => selectFeedback("not_interested") },
                ...(target?.interactions ? [{ label: "View post interactions", detail: "Likes, reposts, comments and views", icon: <EyeClosed20Icon />, onPress: () => { setHeld(target); onClose(); setInteractionsOpen(true); } }] : []),
                { label: `Hide this ${noun}`, icon: <EyeSlash24Icon />, disabled: feedbackPending, onPress: () => selectFeedback("hide") },
              ]
            : []),
          ...(!isOwnContent && target?.authorId ? [{ label: `@${target.authorUsername ?? "author"}`, detail: "Follow, Lists, mute or block", icon: <Warning20Icon />, onPress: () => { setHeld(target); requireAuthAfterClosingModal(onClose, () => { onClose(); setAuthorActionsOpen(true); }, "manage this account"); } }] : []),
          ...(target?.shareUrl ? [{ label: "Share via…", icon: <ShareFat24Icon />, onPress: shareLinkToContent }] : []),
          ...(!isOwnContent ? [{ label: "Report", detail: "Let us know what's wrong", icon: <Warning20Icon />, destructive: true, disabled: feedbackPending, onPress: () => openReportSheetForTarget() }] : []),
          ...(!isOwnContent && canGiveFeedFeedback ? [{ label: "Mark as spam", detail: "Report as spam and see fewer similar posts", icon: <Warning20Icon />, destructive: true, disabled: feedbackPending, onPress: () => openReportSheetForTarget("spam") }] : []),
          ...(!isOwnContent && canClaimCopyright ? [{ label: "Report copyright", icon: <Warning20Icon />, destructive: true, onPress: () => openReportSheetForTarget("intellectual_property") }] : []),
        ]}
      />
      <ReportSheet key={`${reportTarget?.targetType ?? "none"}-${reportTarget?.targetId ?? "none"}-${reportTarget?.initialReason ?? "default"}`} target={reportTarget} onClose={() => setReportTarget(null)} onSubmitted={(reason, submittedTarget) => {
        if (reason === "spam" && (submittedTarget.targetType === "post" || submittedTarget.targetType === "clip")) hideContentAndSendFeedback("not_interested", submittedTarget.targetId);
      }} />
      <AuthorActionsSheet key={`${held?.authorId ?? "none"}-${held?.isFollowingAuthor ?? false}`} accountId={authorActionsOpen ? held?.authorId ?? null : null} username={held?.authorUsername} isFollowing={held?.isFollowingAuthor} onClose={() => setAuthorActionsOpen(false)} />
      <BottomSheet visible={interactionsOpen} onClose={() => setInteractionsOpen(false)} title="Post interactions" subtitle="Available engagement details">
        <View style={{ paddingHorizontal: 20, paddingBottom: 20, gap: 12 }}>
          {held?.interactions ? <>
            <Text size={15}>Likes · {held.interactions.likes.toLocaleString()}</Text>
            <Text size={15}>Reposts · {held.interactions.reposts.toLocaleString()}</Text>
            <Text size={15}>Comments · {held.interactions.comments.toLocaleString()}</Text>
            <Text size={15}>Views · {held.interactions.views.toLocaleString()}</Text>
          </> : <Text size={14}>Interaction details are unavailable.</Text>}
        </View>
      </BottomSheet>
    </>
  );
}
