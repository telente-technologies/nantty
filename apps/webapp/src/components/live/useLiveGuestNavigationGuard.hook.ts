"use client";

import { useEffect } from "react";

import { installLiveGuestNavigationGuard } from "@/utils/liveGuestNavigation.util";

export function useLiveGuestNavigationGuard(enabled: boolean, liveId: string) {
  useEffect(() => {
    if (!enabled) return;
    return installLiveGuestNavigationGuard(window);
  }, [enabled, liveId]);
}
