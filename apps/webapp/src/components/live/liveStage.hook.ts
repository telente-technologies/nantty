"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRealtimeEvents } from "@nantty/web-kit/src/realtime/realtimeHooks";
import { useEffect, useLayoutEffect, useRef, useState } from "react";

import { liveStageService } from "@/services/liveStage.service";
import { webappRealtime } from "@/services/realtime/webappRealtime.service";
import type { LiveStage } from "@/types/liveStage.type";
import { applyStageEvent, approvedGuestSlot } from "@/utils/liveStage.util";
import { createLivePresence } from "@/utils/livePresence.util";
import { stagePollingInterval } from "@/utils/liveStagePolling.util";

const presence = createLivePresence({ join: liveStageService.joinLive, leaveStage: liveStageService.leave, leaveLive: liveStageService.leaveLive });

export function useLiveStage(liveId: string, userId: string | null, enabled: boolean, isHost: boolean, isRealtime = false) {
  const queryClient = useQueryClient();
  const key = ["live-stage", liveId, userId] as const;
  const query = useQuery({ queryKey: key, queryFn: () => liveStageService.fetch(liveId), enabled: enabled && !!userId, refetchInterval: stagePollingInterval(enabled && !!userId, isRealtime), retry: false });
  const refreshTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  useEffect(() => () => {
    if (refreshTimer.current !== null) clearTimeout(refreshTimer.current);
    refreshTimer.current = null;
  }, [liveId, userId, enabled]);
  const [leaving, setLeaving] = useState(false);
  const stage = query.isError ? null : query.data ?? null;
  const slot = leaving ? null : approvedGuestSlot(stage, userId);
  const slotRef = useRef(slot);
  const guestForExitRef = useRef(false);
  useLayoutEffect(() => { slotRef.current = slot; }, [slot]);
  useLayoutEffect(() => {
    if (stage) guestForExitRef.current = !!approvedGuestSlot(stage, userId);
  }, [stage, userId]);
  const mutation = useMutation({
    mutationFn: (action: () => Promise<LiveStage>) => action(),
    onMutate: () => queryClient.cancelQueries({ queryKey: key }),
    onSuccess: (next) => queryClient.setQueryData(key, next),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: key }),
  });
  useRealtimeEvents(webappRealtime, (event) => {
    if (event.liveId === liveId && (event.type === "stage.updated" || event.type.startsWith("guest."))) {
      void queryClient.cancelQueries({ queryKey: key }).then(() => {
        queryClient.setQueryData<LiveStage>(key, (current) => applyStageEvent(current, event, liveId, userId));
        if (refreshTimer.current === null) refreshTimer.current = setTimeout(() => {
          refreshTimer.current = null;
          void queryClient.invalidateQueries({ queryKey: key });
        }, 500);
      });
    }
  }, enabled && !!userId);

  useEffect(() => {
    if (!enabled || !userId || isHost) return;
    const release = presence.acquire(`${liveId}:${userId}`, liveId);
    return () => {
      release(guestForExitRef.current);
    };
  }, [liveId, userId, enabled, isHost]);

  const run = (action: () => Promise<LiveStage>) => mutation.mutate(action);
  const leave = (expectedSlot: string) => {
    if (slotRef.current !== expectedSlot) return;
    slotRef.current = null;
    setLeaving(true);
    mutation.mutate(() => liveStageService.leave(liveId), { onSettled: () => setLeaving(false) });
  };
  return { stage, slot, mayBeOnStage: !!approvedGuestSlot(query.data, userId), isError: query.isError, isPending: mutation.isPending, error: mutation.error, run, leave, refresh: () => void query.refetch(), setStage: (next: LiveStage) => queryClient.setQueryData(key, next) };
}
