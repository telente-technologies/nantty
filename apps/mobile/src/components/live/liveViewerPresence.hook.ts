import { useEffect, useRef } from "react";

import { ApiError } from "@/errors/api.error";
import { liveGuestsService } from "@/services/live/liveGuests.service";
import { liveService } from "@/services/live/live.service";
import { showToast } from "@/store/toast.store";

export function useLiveViewerPresence(liveId: string, hasJoined: boolean, isHost: boolean, isGuestOnLiveStage: boolean, refetchSession: () => unknown) {
  const refetchRef = useRef(refetchSession);
  const guestStages = useRef(new Map<string, boolean>());
  useEffect(() => {
    refetchRef.current = refetchSession;
    guestStages.current.set(liveId, isGuestOnLiveStage);
  }, [liveId, isGuestOnLiveStage, refetchSession]);

  useEffect(() => {
    if (!hasJoined || isHost) return;
    const stages = guestStages.current;
    liveService.joinLiveSession(liveId).catch((error: unknown) => {
      if (error instanceof ApiError && (error.code === "LIVE_NOT_ACTIVE" || error.code === "LIVE_NOT_FOUND")) {
        void refetchRef.current();
        return;
      }
      showToast("Couldn't join this live. Try again.", { tone: "error" });
    });
    return () => {
      if (stages.get(liveId)) liveGuestsService.leaveStage(liveId).catch(() => undefined);
      stages.delete(liveId);
      liveService.leaveLiveSession(liveId).catch(() => undefined);
    };
  }, [hasJoined, isHost, liveId]);
}
