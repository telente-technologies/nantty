"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { use, useEffect, useRef, useState } from "react";
import { isLiveVideoSupported } from "@nantty/web-kit";

import { ContentActionsMenu } from "@/components/actions/contentActionsMenu";
import { useFollowUser } from "@/components/follow/useFollowUser.hook";
import { useSession } from "@/components/providers/sessionProvider";
import { LiveAccessLockOverlay } from "@/components/live/liveAccessLockOverlay";
import { LiveChatPanel } from "@/components/live/liveChatPanel";
import { LiveCoinDonationPanel } from "@/components/live/liveCoinDonationPanel";
import { LiveReportDialog } from "@/components/live/liveReportDialog";
import { useLiveRoomRealtime } from "@/components/live/liveRoomRealtime.hook";
import { LiveVideoPlayer } from "@/components/live/liveVideoPlayer";
import { useLiveStage } from "@/components/live/liveStage.hook";
import { LiveStagePanel } from "@/components/live/liveStagePanel";
import { useLiveGuestNavigationGuard } from "@/components/live/useLiveGuestNavigationGuard.hook";
import { LiveSafetyHostBanner, LiveSafetyOverlay } from "@/components/live/liveSafetyNotices";
import styles from "@/components/live/liveRoom.module.css";
import { ErrorState, Skeleton } from "@/components/ui/feedback";
import { Avatar, MediaImage } from "@/components/ui/media";
import { requestConfirmation } from "@/components/ui/confirmDialog";
import { liveService } from "@/services/webActions.service";
import { formatCountWithThousandsSuffix } from "@/utils/formatDate.util";
import { liveRoomBadgeLabel, orderProductsWithPinnedFirst, pollIntervalForLiveStatus, readLiveRoomStatus, shouldShowLiveRoomError } from "@/utils/liveRoom.util";
import type { LiveSessionDetails } from "@/types";
import { describeLiveAccessLock } from "@/utils/liveAccessLock.util";
import { rememberSaleAttribution } from "@/utils/saleAttribution.util";
import { confirmLiveExit } from "@/utils/liveExitConfirmation.util";

function FollowHostButton({ live }: { readonly live: LiveSessionDetails }) {
  const follow = useFollowUser({ userId: live.host.id, username: live.host.username, displayName: live.host.name, initialState: live.isFollowingHost ? "accepted" : "none" });
  return (
    <button type="button" className={styles.followButton} aria-pressed={follow.isActive} disabled={follow.isPending} onClick={follow.toggle}>
      {follow.label}
    </button>
  );
}

export default function LiveRoomPage({ params }: { readonly params: Promise<{ readonly liveId: string }> }) {
  const { liveId } = use(params);
  const router = useRouter();
  const { viewer } = useSession();
  const isRealtimeRef = useRef(false);
  const liveQuery = useQuery({ queryKey: ["live", liveId], queryFn: () => liveService.fetchLiveSession(liveId), retry: false, refetchInterval: (query) => pollIntervalForLiveStatus(query.state.data?.status, isRealtimeRef.current) });
  const isRealtime = useLiveRoomRealtime(liveId, viewer !== null && liveQuery.data !== undefined && readLiveRoomStatus(liveQuery.data.status) !== "ended");
  useEffect(() => {
    isRealtimeRef.current = isRealtime;
  }, [isRealtime]);
  const [isReportOpen, setIsReportOpen] = useState(false);
  const [canPlayLiveVideo, setCanPlayLiveVideo] = useState(true);
  useEffect(() => setCanPlayLiveVideo(isLiveVideoSupported()), []);
  const stagePresenceEnabled = !!liveQuery.data && readLiveRoomStatus(liveQuery.data.status) === "live" && !describeLiveAccessLock(liveQuery.data.access);
  const stageEnabled = stagePresenceEnabled && liveQuery.data?.safety?.state !== "paused";
  const stage = useLiveStage(liveId, viewer?.id ?? null, stagePresenceEnabled, viewer?.id === liveQuery.data?.host.id, isRealtime);
  useLiveGuestNavigationGuard(stagePresenceEnabled && viewer?.id !== liveQuery.data?.host.id && stage.mayBeOnStage, liveId);

  if (liveQuery.isLoading) {
    return (
      <div className={styles.room}>
        <Skeleton height="auto" className={styles.stage} />
        <Skeleton height={420} />
      </div>
    );
  }
  if (shouldShowLiveRoomError(!!liveQuery.data, liveQuery.isError) || !liveQuery.data) return <ErrorState subject="live" description="This live isn't available." error={liveQuery.error} onRetry={() => void liveQuery.refetch()} />;

  const live = liveQuery.data;
  const roomStatus = readLiveRoomStatus(live.status);
  const isLive = roomStatus === "live";
  const products = orderProductsWithPinnedFirst(live.products, live.pinnedProductId);
  const safety = isLive ? live.safety ?? null : null;
  const isPausedForSafety = safety?.state === "paused";
  const isHostView = !!safety?.hostReason || !!safety?.warningMessage;
  const accessLock = describeLiveAccessLock(live.access);
  if (accessLock) {
    return (
      <div className={styles.room}>
        <div className={styles.main}>
          <div className={styles.stage}>
            <MediaImage src={live.coverUrl ?? null} alt="" sizes="(max-width: 1024px) 100vw, 720px" />
            <span className={isLive ? styles.liveBadge : styles.endedBadge}>{liveRoomBadgeLabel(roomStatus)}</span>
            <LiveAccessLockOverlay lock={accessLock} hostId={live.host.id} followButton={<FollowHostButton live={live} />} />
          </div>
          <div className={styles.hostBar}>
            <div className={styles.host}>
              <Avatar name={live.host.name} src={live.host.avatarUrl} size="md" />
              <Link href={`/user/${live.host.id}`} className={styles.hostLink}>
                <span className={styles.hostName}>{live.host.name}</span>
                <span className={styles.liveTitle}>{live.title}</span>
              </Link>
            </div>
          </div>
        </div>
      </div>
    );
  }
  return (
    <div className={styles.room}>
      <div className={styles.main}>
        <div className={styles.stage}>
          {isLive && !canPlayLiveVideo ? (
            <ErrorState variant="compact" error={{ code: "WEBRTC_UNAVAILABLE" }} />
          ) : isLive && !(isPausedForSafety && !isHostView) ? (
            <LiveVideoPlayer
              liveId={live.id}
              hostId={live.host.id}
              coverUrl={live.coverUrl ?? null}
              isSignedIn={!!viewer}
              isOwnLive={viewer?.id === live.host.id}
              onRoomClosed={() => void liveQuery.refetch()}
              guestSlot={stage.slot}
              isLeavingStage={stage.isLeaving}
              userId={viewer?.id ?? null}
              stage={stage.stage}
              refreshStage={stage.refresh}
              setStage={stage.setStage}
            />
          ) : (
            <MediaImage src={live.coverUrl ?? null} alt="" sizes="(max-width: 1024px) 100vw, 720px" />
          )}
          <span className={isLive ? styles.liveBadge : styles.endedBadge}>{liveRoomBadgeLabel(roomStatus)}</span>
          {isLive ? <span className={styles.viewerBadge}>{formatCountWithThousandsSuffix(live.viewers)} watching</span> : null}
          {isPausedForSafety && !isHostView ? <LiveSafetyOverlay message={safety?.viewerMessage} /> : null}
        </div>
        {safety && isHostView ? <LiveSafetyHostBanner liveId={live.id} safety={safety} onAppealed={() => liveQuery.refetch()} /> : null}
        <div className={styles.hostBar}>
          <div className={styles.host}>
            <Avatar name={live.host.name} src={live.host.avatarUrl} size="md" />
            <Link href={`/user/${live.host.id}`} className={styles.hostLink}>
              <span className={styles.hostName}>{live.host.name}</span>
              <span className={styles.liveTitle}>{live.title}</span>
            </Link>
          </div>
          {stageEnabled ? <LiveStagePanel liveId={live.id} userId={viewer?.id ?? null} controller={stage} /> : null}
          <button type="button" onClick={() => void confirmLiveExit(requestConfirmation, viewer?.id === live.host.id, stage.mayBeOnStage, () => router.push("/"))}>Leave live</button>
          {live.isFollowingHost === undefined || viewer?.id === live.host.id ? null : <FollowHostButton live={live} />}
          <ContentActionsMenu shareKind="live" reportTargetType="live" targetId={live.id} canonicalPath={`/live/${live.id}`} onReport={() => setIsReportOpen(true)} />
        </div>
        {products.length > 0 ? (
          <ul className={styles.productStrip} aria-label="Products in this live">
            {products.map((product) => (
              <li key={product.id}>
                <Link href={`/product/${product.id}`} className={styles.productChip} onClick={() => rememberSaleAttribution(product.id, { source: "live", id: live.id })}>
                  <span className={styles.productThumb}>
                    <MediaImage src={product.imageUrl} alt="" sizes="40px" />
                  </span>
                  {product.name}
                  {product.id === live.pinnedProductId ? <span className={styles.pinnedTag}>Pinned</span> : null}
                </Link>
              </li>
            ))}
          </ul>
        ) : null}
      </div>
      <aside className={styles.side}>
        {isLive && live.coinDonationsEnabled === true ? <LiveCoinDonationPanel liveId={live.id} hostName={live.host.name} /> : null}
        <LiveChatPanel key={JSON.stringify([live.id, viewer?.id])} liveId={live.id} isRealtime={isRealtime} ended={roomStatus === "ended"} />
      </aside>
      <LiveReportDialog key={isReportOpen ? "open" : "closed"} isOpen={isReportOpen} onClose={() => setIsReportOpen(false)} liveId={live.id} startedAt={live.startedAt} />
    </div>
  );
}
