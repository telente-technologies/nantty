"use client";

import Link from "next/link";
import { useState, type ReactNode } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";

import { requireAuthThen } from "@/components/auth/authPrompt.store";
import { AppIcon } from "@/components/ui/appIcon";
import { CopyrightIcon, DownloadIcon, EyeIcon, FlagIcon, LinkIcon, MoreIcon, ReplyActionIcon, SendActionIcon } from "@/components/ui/icons";
import { usePopoverMenu } from "@/components/ui/popoverMenu.hook";
import sheetStyles from "@/components/ui/popoverMenu.module.css";
import { showToast } from "@/components/ui/toast";
import type { ReportTargetType, ShareReferenceKind } from "@/services/webActions.service";
import type { DownloadTarget, Post } from "@/types";
import { buildAbsoluteSiteUrl } from "@/utils/seoPaths.util";
import { postNotificationMuteLabel } from "@/utils/postNotificationMute.util";
import { sendPostFeedbackAndHide } from "@/services/feeds.service";

import styles from "./contentActionsMenu.module.css";
import { CopyrightClaimDialog } from "@/components/copyright/copyrightClaimDialog";

import { useBrandedMediaDownload } from "./brandedMediaDownload.hook";
import { MediaDownloadProgress } from "./mediaDownloadProgress";
import { ReportDialog } from "./reportDialog";
import { ShareToChatDialog } from "./shareToChatDialog";
import { PostAuthorActionsDialog } from "./postAuthorActionsDialog";
import { ModalDialog } from "@/components/ui/modalDialog";
import { ReplySettingsDialog } from "@/components/feed/thread/replySettingsControl";

interface ContentActionsMenuProps {
  readonly shareKind: ShareReferenceKind | null;
  readonly reportTargetType: ReportTargetType;
  readonly targetId: string;
  readonly canonicalPath: string;
  readonly isOwnContent?: boolean;
  readonly triggerClassName?: string;
  readonly onReport?: () => void;
  readonly soundId?: string | null;
  readonly downloadTarget?: DownloadTarget | null;
  readonly pinAction?: { readonly isPinned: boolean; readonly onTogglePin: () => void; readonly disabled?: boolean };
  readonly notificationMuteAction?: { readonly isMuted: boolean; readonly onToggle: () => void };
  readonly promoteHref?: string | null;
  readonly extraDangerActions?: readonly { readonly label: string; readonly icon: ReactNode; readonly onSelect: () => void }[];
  readonly author?: { readonly id: string; readonly username: string; readonly isFollowing: boolean };
  readonly interactions?: { readonly likes: number; readonly reposts: number; readonly comments: number; readonly views: number };
  readonly replySettingsPost?: Post;
  readonly onEditFeedPost?: () => void;
}

type CopyrightDialogTarget = { readonly targetType: "post" | "clip" | "live" | "sound"; readonly targetId: string };

export function ContentActionsMenu({ shareKind, reportTargetType, targetId, canonicalPath, isOwnContent = false, triggerClassName, onReport, soundId, downloadTarget = null, pinAction, notificationMuteAction, promoteHref = null, extraDangerActions = [], author, interactions, replySettingsPost, onEditFeedPost }: ContentActionsMenuProps) {
  const queryClient = useQueryClient();
  const { activeDownload, startDownload, cancelDownload } = useBrandedMediaDownload();
  const { isOpen: menuIsOpen, close: menuClose, containerRef: menuContainerRef, triggerRef: menuTriggerRef, menuRef: menuMenuRef, triggerProps: menuTriggerProps, menuProps: menuMenuProps } = usePopoverMenu();
  const [copyrightTarget, setCopyrightTarget] = useState<CopyrightDialogTarget | null>(null);
  const canClaimCopyright = reportTargetType === "post" || reportTargetType === "clip" || reportTargetType === "live";
  const canTuneFeed = reportTargetType === "post" || reportTargetType === "clip";
  const openCopyrightClaim = (target: CopyrightDialogTarget) => requireAuthThen(() => setCopyrightTarget(target), "Sign in to file a copyright claim.");
  const [openDialog, setOpenDialog] = useState<"share" | "report" | "author" | "interactions" | "replySettings" | null>(null);
  const [reportInitialReason, setReportInitialReason] = useState<string | undefined>(undefined);
  const feedbackMutation = useMutation({
    mutationFn: () => sendPostFeedbackAndHide(queryClient, targetId, "notInterested"),
    onSuccess: () => showToast({ text: "We'll show fewer similar posts." }),
    onError: () => showToast({ text: "Couldn't update your feed. Try again.", tone: "error" }),
  });
  function chooseAction(action: () => void) {
    menuClose(true);
    action();
  }

  async function copyLinkToClipboard() {
    try {
      await navigator.clipboard.writeText(buildAbsoluteSiteUrl(canonicalPath));
      showToast({ text: "Link copied" });
    } catch {
      showToast({ text: "Couldn't copy the link", tone: "error" });
    }
  }

  return (
    <div className={styles.container} ref={menuContainerRef}>
      <button type="button" className={triggerClassName ?? styles.trigger} aria-label="More options" ref={menuTriggerRef} {...menuTriggerProps}>
        <MoreIcon size={20} />
      </button>
      {menuIsOpen ? <div className={sheetStyles.scrim} aria-hidden="true" onPointerDown={() => menuClose()} /> : null}
      {menuIsOpen ? (
        <div className={[styles.menu, sheetStyles.sheet].join(" ")} aria-label="More options" ref={menuMenuRef} {...menuMenuProps}>
          {!isOwnContent && canTuneFeed ? <>
            <button type="button" role="menuitem" className={styles.item} disabled={feedbackMutation.isPending} onClick={() => chooseAction(() => requireAuthThen(() => feedbackMutation.mutate(), "Sign in to tune your feed."))}>
              <span>{feedbackMutation.isPending ? "Updating feed…" : "Not interested in this post"}</span>
            </button>
            <button type="button" role="menuitem" className={[styles.item, styles.itemDanger].join(" ")} disabled={feedbackMutation.isPending} onClick={() => chooseAction(() => requireAuthThen(() => { setReportInitialReason("spam"); setOpenDialog("report"); }, "Sign in to report content."))}><FlagIcon size={18} /><span>Mark as spam</span></button>
            {interactions ? <button type="button" role="menuitem" className={styles.item} onClick={() => chooseAction(() => setOpenDialog("interactions"))}><EyeIcon size={18} /><span>View post interactions</span></button> : null}
            {author ? <button type="button" role="menuitem" className={styles.item} onClick={() => chooseAction(() => requireAuthThen(() => setOpenDialog("author"), "Sign in to manage this account."))}><span>@{author.username}</span><span aria-hidden="true">›</span></button> : null}
          </> : null}
          {shareKind ? (
            <button type="button" role="menuitem" className={styles.item} onClick={() => chooseAction(() => requireAuthThen(() => setOpenDialog("share"), "Sign in to send this in a chat."))}>
              <SendActionIcon size={18} aria-hidden="true" />
              <span>Send in chat</span>
            </button>
          ) : null}
          <button type="button" role="menuitem" className={styles.item} onClick={() => chooseAction(() => void copyLinkToClipboard())}>
            <LinkIcon size={18} aria-hidden="true" />
            <span>Copy link</span>
          </button>
          {downloadTarget ? (
            <button type="button" role="menuitem" className={styles.item} onClick={() => chooseAction(() => requireAuthThen(() => void startDownload(downloadTarget), "Sign in to download."))}>
              <DownloadIcon size={18} aria-hidden="true" />
              <span>Download</span>
            </button>
          ) : null}
          {isOwnContent && promoteHref ? (
            <Link href={promoteHref} role="menuitem" className={styles.item} onClick={() => menuClose(true)}>
              <AppIcon name="rocketLaunch16" size={18} />
              <span>Promote this post</span>
            </Link>
          ) : null}
          {isOwnContent && pinAction ? (
            <button type="button" role="menuitem" className={styles.item} onClick={() => chooseAction(pinAction.onTogglePin)} disabled={pinAction.disabled}>
              <AppIcon name="pushPin24" size={18} />
              <span>{pinAction.isPinned ? "Unpin from profile" : "Pin to profile"}</span>
            </button>
          ) : null}
          {isOwnContent && replySettingsPost ? (
            <button type="button" role="menuitem" className={styles.item} onClick={() => chooseAction(() => setOpenDialog("replySettings"))}>
              <ReplyActionIcon size={18} aria-hidden="true" />
              <span>Edit reply settings</span>
            </button>
          ) : null}
          {isOwnContent && onEditFeedPost ? <button type="button" role="menuitem" className={styles.item} onClick={() => chooseAction(onEditFeedPost)}><span>Edit post</span></button> : null}
          {notificationMuteAction ? (
            <button type="button" role="menuitem" className={styles.item} onClick={() => chooseAction(notificationMuteAction.onToggle)}>
              <AppIcon name={notificationMuteAction.isMuted ? "bell24" : "bellSlash24"} size={18} />
              <span>{postNotificationMuteLabel(notificationMuteAction.isMuted)}</span>
            </button>
          ) : null}
          {extraDangerActions.map((action) => (
            <button key={action.label} type="button" role="menuitem" className={[styles.item, styles.itemDanger].join(" ")} onClick={() => chooseAction(action.onSelect)}>
              {action.icon}
              <span>{action.label}</span>
            </button>
          ))}
          {isOwnContent ? null : (
            <button type="button" role="menuitem" className={[styles.item, styles.itemDanger].join(" ")} disabled={feedbackMutation.isPending} onClick={() => chooseAction(() => requireAuthThen(onReport ?? (() => { setReportInitialReason(undefined); setOpenDialog("report"); }), "Sign in to report content."))}>
              <FlagIcon size={18} aria-hidden="true" />
              <span>Report</span>
            </button>
          )}
          {isOwnContent || !canClaimCopyright ? null : (
            <button type="button" role="menuitem" className={[styles.item, styles.itemDanger].join(" ")} onClick={() => chooseAction(() => openCopyrightClaim({ targetType: reportTargetType as "post" | "clip" | "live", targetId }))}>
              <CopyrightIcon size={18} aria-hidden="true" />
              <span>Report copyright</span>
            </button>
          )}
          {isOwnContent || !soundId ? null : (
            <button type="button" role="menuitem" className={[styles.item, styles.itemDanger].join(" ")} onClick={() => chooseAction(() => openCopyrightClaim({ targetType: "sound", targetId: soundId }))}>
              <CopyrightIcon size={18} aria-hidden="true" />
              <span>Report the sound for copyright</span>
            </button>
          )}
        </div>
      ) : null}
      {shareKind ? <ShareToChatDialog isOpen={openDialog === "share"} onClose={() => setOpenDialog(null)} kind={shareKind} referenceId={targetId} /> : null}
      {copyrightTarget ? <CopyrightClaimDialog isOpen onClose={() => setCopyrightTarget(null)} targetType={copyrightTarget.targetType} targetId={copyrightTarget.targetId} /> : null}
      {activeDownload ? <MediaDownloadProgress download={activeDownload} onCancel={cancelDownload} /> : null}
      <ReportDialog key={`${reportTargetType}-${targetId}-${reportInitialReason ?? "default"}`} isOpen={openDialog === "report"} onClose={() => { setOpenDialog(null); setReportInitialReason(undefined); }} targetType={reportTargetType} targetId={targetId} initialReason={reportInitialReason} onSubmitted={(reason) => { if (reason === "spam" && canTuneFeed) feedbackMutation.mutate(); }} />
      {author ? <PostAuthorActionsDialog key={`${author.id}-${author.isFollowing}`} isOpen={openDialog === "author"} onClose={() => setOpenDialog(null)} accountId={author.id} username={author.username} isFollowing={author.isFollowing} /> : null}
      {isOwnContent && replySettingsPost ? <ReplySettingsDialog post={replySettingsPost} isOpen={openDialog === "replySettings"} onClose={() => setOpenDialog(null)} /> : null}
      <ModalDialog isOpen={openDialog === "interactions"} onClose={() => setOpenDialog(null)} title="Post interactions" description="Available engagement details">
        <div className={styles.interactionCounts}>
          <p>Likes · {interactions?.likes.toLocaleString()}</p><p>Reposts · {interactions?.reposts.toLocaleString()}</p><p>Comments · {interactions?.comments.toLocaleString()}</p><p>Views · {interactions?.views.toLocaleString()}</p>
        </div>
      </ModalDialog>
    </div>
  );
}
