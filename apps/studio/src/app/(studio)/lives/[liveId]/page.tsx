"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { use, useCallback, useEffect, useRef, useState } from "react";

import { Dialog } from "@nantty/web-kit";

import { BrowserBroadcaster } from "@/components/golive/browserBroadcaster";
import { EncoderSetupCard } from "@/components/golive/encoderSetupCard";
import { LiveChatSettingsCard } from "@/components/golive/liveChatSettingsCard";
import { LiveControlColumns } from "@/components/golive/liveControlColumns";
import { StreamHealthPanel } from "@/components/golive/streamHealthPanel";
import { useControlRoomRealtime } from "@/components/live/controlRoomRealtime.hook";
import { LiveEarningsPanel } from "@/components/live/liveEarningsPanel";
import { LiveSafetyPanel } from "@/components/live/liveSafetyPanel";
import { StageGuestsPanel } from "@/components/live/stageGuestsPanel";
import { useSession } from "@/components/providers/sessionProvider";
import { Button } from "@/components/ui/button";
import { StopIconGlyph } from "@/components/ui/icons";
import { RetryButton, SegmentedControl } from "@/components/ui/controls";
import { ErrorState } from "@/components/ui/feedback";
import { ControlRoomSkeleton } from "@/components/ui/pageSkeletons";
import { LIVE_CATEGORY_LABELS } from "@/constants/liveCategories.constant";
import type { PublisherStats } from "@/live/whipPublisher";
import { isNotFoundError, StudioRequestError } from "@/services/clientApi.service";
import { livesService } from "@/services/lives.service";
import { creatorService } from "@/services/creator.service";
import { studioLiveService } from "@/services/studioLive.service";
import type { LiveState } from "@/types";
import { formatCountWithThousandsSuffix, formatTimeSincePosted } from "@/utils/formatDate.util";
import { formatScheduleTime } from "@/utils/schedule.util";
import { readLiveErrorMessage } from "@/utils/liveStoreErrors.util";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { isLiveHost } from "@/utils/liveHostAccess.util";

import styles from "./page.module.css";

const STATE_LABEL: Record<LiveState, string> = { idle: "Ready", connecting: "Connecting", live: "Live", ended: "Ended" };

type BroadcastMode = "browser" | "encoder";

const MODE_OPTIONS = [
  { value: "browser", label: "Camera in browser" },
  { value: "encoder", label: "OBS or encoder" },
] as const;

const isForbidden = (error: unknown) => error instanceof StudioRequestError && error.status === 403;

export default function ControlRoomPage({ params }: { readonly params: Promise<{ readonly liveId: string }> }) {
  const { liveId } = use(params);
  const searchParams = useSearchParams();
  const { viewer } = useSession();
  const viewerId = viewer?.id ?? null;
  const liveKey = ["live", liveId, viewerId] as const;
  const queryClient = useQueryClient();
  const [mode, setMode] = useState<BroadcastMode>(searchParams.get("mode") === "encoder" ? "encoder" : "browser");
  const [endDialogOpen, setEndDialogOpen] = useState(false);
  const [now, setNow] = useState(Date.now);
  const [localStats, setLocalStats] = useState<PublisherStats | null>(null);
  const isRealtimeRef = useRef(false);
  const endingRef = useRef(false);
  const live = useQuery({
    queryKey: liveKey,
    queryFn: () => livesService.fetchLiveById(liveId),
    enabled: viewerId !== null,
    refetchInterval: (query) => query.state.data?.state === "ended" ? false : isRealtimeRef.current ? 30_000 : 5000,
  });
  const isOwner = isLiveHost(viewerId, live.data?.hostId);
  const ended = live.data?.state === "ended";
  const creatorStatus = useQuery({ queryKey: ["creator", "status", viewerId], queryFn: creatorService.fetchStatus, enabled: viewerId !== null, refetchInterval: 30_000 });
  const canHost = creatorStatus.data?.status === "approved" && creatorStatus.data.canGoLive;
  const health = useQuery({
    queryKey: ["stream-health", liveId, viewerId],
    queryFn: () => studioLiveService.fetchStreamHealth(liveId),
    enabled: isOwner && !ended,
    refetchInterval: 4000,
    retry: (count, error) => !isForbidden(error) && count < 2,
  });
  const earnings = useQuery({ queryKey: ["live-earnings", liveId, viewerId], queryFn: () => livesService.fetchLiveEarnings(liveId), enabled: isOwner, refetchInterval: ended ? false : 15000, retry: 1 });
  const analytics = useQuery({ queryKey: ["live-analytics", liveId, viewerId], queryFn: () => livesService.fetchAnalytics(liveId), enabled: ended && isOwner, retry: 1 });

  const isRealtime = useControlRoomRealtime(liveId, isOwner && !ended);
  useEffect(() => {
    isRealtimeRef.current = isRealtime;
  }, [isRealtime]);

  const invalidate = useCallback(() => {
    for (const key of [["live", liveId], ["stream-health", liveId], ["live-stream-key", liveId], ["live-earnings", liveId], ["live-analytics", liveId], ["lives"]]) void queryClient.invalidateQueries({ queryKey: key });
  }, [liveId, queryClient]);

  const startLive = useMutation({ mutationFn: () => livesService.startLive(liveId), onSuccess: invalidate });
  const endLive = useMutation({ mutationFn: () => livesService.endLive(liveId), onSuccess: () => {
    queryClient.setQueryData(liveKey, (current: typeof live.data) => current ? { ...current, state: "ended" } : current);
    setEndDialogOpen(false);
    invalidate();
  } });
  useEffect(() => {
    if (!endDialogOpen) return;
    setNow(Date.now());
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, [endDialogOpen]);

  if (live.isLoading) return <ControlRoomSkeleton label="Loading control room" />;
  if (!live.data || (live.isError && live.data.state !== "ended")) {
    if (isNotFoundError(live.error)) return <ErrorState kind="liveUnavailable" error={live.error} action={<Link href="/lives">Back to Go live</Link>} />;
    return <ErrorState title="We couldn't load this live" error={live.error} action={<RetryButton onRetry={() => live.refetch()} />} />;
  }
  if (!isOwner || isForbidden(health.error)) {
    return <ErrorState title="This live belongs to another creator" description="You can only open the control room for lives you host." action={<Link href="/lives">Back to Go live</Link>} />;
  }

  const session = live.data;
  const started = session.startedAt ? Date.parse(session.startedAt) : NaN;
  const seconds = Number.isFinite(started) ? Math.max(0, Math.floor((now - started) / 1000)) : null;
  const duration = seconds === null ? "Unavailable" : `${Math.floor(seconds / 3600)}:${String(Math.floor(seconds / 60) % 60).padStart(2, "0")}:${String(seconds % 60).padStart(2, "0")}`;
  const isLive = session.state === "live";
  const encoderActive = mode === "browser" && health.data?.ingress?.protocol === "rtmp" && health.data.ingress.status === "publishing";
  const actionError = [startLive, endLive].find((mutation) => mutation.isError)?.error ?? null;

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <div className={styles.headerMain}>
          <Link href={ended ? "/lives/replays" : "/lives"} className={styles.back}>{ended ? "Replays" : "Go live"}</Link>
          <div className={styles.titleRow}>
            <span className={`${styles.stateBadge} ${styles[`state_${session.state}`]}`}>{STATE_LABEL[session.state]}</span>
            <h1 className={styles.title}>{session.title}</h1>
          </div>
          <p className={styles.meta}>
            {session.startedAt ? `Started ${formatTimeSincePosted(session.startedAt)} ago` : session.scheduledAt ? `Scheduled for ${formatScheduleTime(session.scheduledAt)}` : "Not started yet"}
            {" · "}
            {formatCountWithThousandsSuffix(session.viewers)} watching
            {" · "}
            {LIVE_CATEGORY_LABELS[session.category]}
          </p>
        </div>
        <div className={styles.headerActions}>
          {(isLive || session.state === "connecting") ? (
            <Button variant="danger" leadingIcon={<StopIconGlyph size={18} weight="fill" />} onClick={() => { endLive.reset(); setEndDialogOpen(true); }}>End broadcast</Button>
          ) : null}
          {mode === "encoder" && session.state === "idle" ? (
            <Button busy={startLive.isPending} disabled={!canHost} onClick={() => canHost && !startLive.isPending && startLive.mutate()}>Start live</Button>
          ) : null}
          {!ended ? <Link href={`/lives/${session.id}/overlay`} className={styles.secondaryButton}>Edit stream graphics</Link> : null}
        </div>
      </header>

      <Dialog isOpen={endDialogOpen} onClose={() => { if (!endLive.isPending) setEndDialogOpen(false); }} title="End your broadcast?" intent="stop" tone="danger" layout="sheet"
        description={`Viewers will be disconnected and the live cannot be restarted. Duration: ${duration} · ${session.viewers} watching.`}
        errorMessage={endLive.isError ? readLiveErrorMessage(endLive.error) : null}
        actions={[
          { label: "Keep streaming", variant: "secondary", onClick: () => setEndDialogOpen(false), disabled: endLive.isPending, isInitialFocus: true },
          { label: "End broadcast", variant: "danger", onClick: () => {
            if (endingRef.current) return;
            endingRef.current = true;
            endLive.mutate(undefined, { onSettled: () => { endingRef.current = false; } });
          }, busy: endLive.isPending },
        ]} />

      {actionError && !endDialogOpen ? <p className={styles.actionError} role="alert">{readLiveErrorMessage(actionError)}</p> : null}
      {creatorStatus.isError ? <p className={styles.actionError} role="alert">Creator Program access could not be verified. Starting or reconnecting a stream is disabled until status is available.</p> : null}
      {creatorStatus.isSuccess && !canHost && !ended ? <p className={styles.actionError} role="status">Only approved Creator Program members in good standing can start or reconnect a stream. You can still end an active stream.</p> : null}

      <LiveSafetyPanel liveId={session.id} isActive={isLive || session.state === "connecting"} isRealtime={isRealtime} />

      {!ended ? <StreamHealthPanel health={health.data} error={health.error} local={mode === "browser" ? localStats : null} onRetry={() => void health.refetch()} /> : null}

      {!ended ? (
        <section className={styles.card} aria-labelledby="broadcast-heading">
          <div className={styles.cardHead}>
            <h2 className={styles.cardTitle} id="broadcast-heading">How you&apos;re streaming</h2>
            <SegmentedControl label="Streaming method" options={MODE_OPTIONS} value={mode} onChange={setMode} />
          </div>
          {mode === "browser" ? (
            <BrowserBroadcaster liveId={session.id} liveState={session.state} canHost={canHost} onStats={setLocalStats} onLiveChanged={invalidate} onUseEncoder={() => setMode("encoder")} encoderActive={encoderActive} />
          ) : (
            <EncoderSetupCard liveId={session.id} hlsUrl={session.hlsUrl} ended={ended} canHost={canHost} />
          )}
        </section>
      ) : (
        <section className={styles.card}>
          <h2 className={styles.cardTitle}>This live has ended</h2>
          <p className={styles.muted}>Its stream key no longer works. Watch the recording, if you had recording on, in <Link href="/lives/replays">Replays</Link>.</p>
        </section>
      )}

      {ended && (analytics.isError || live.isRefetchError) ? <p className={styles.actionError} role="alert">This live ended, but its recap could not be refreshed. <button type="button" className={styles.secondaryButton} onClick={() => { void live.refetch(); void analytics.refetch(); void earnings.refetch(); }}>Retry</button></p> : null}
      {earnings.isError ? <p className={styles.actionError} role="alert">Donation totals could not be refreshed. <button type="button" className={styles.secondaryButton} onClick={() => void earnings.refetch()}>Retry</button></p> : null}
      <LiveEarningsPanel earnings={earnings.data ?? null} viewers={session.viewers} peakViewers={session.peakViewers} analytics={ended && (analytics.isError || live.isRefetchError || live.isFetching || analytics.isFetching) ? undefined : analytics.data} ended={ended} loading={ended && (live.isFetching || analytics.isFetching || analytics.isPending)} />

      <StageGuestsPanel liveId={session.id} isActive={isLive} isRealtime={isRealtime} />

      <LiveControlColumns liveId={session.id} canPinProducts={Boolean(session.storeId)} ended={ended} isRealtime={isRealtime} />

      {!ended ? <LiveChatSettingsCard liveId={session.id} /> : null}
    </div>
  );
}
