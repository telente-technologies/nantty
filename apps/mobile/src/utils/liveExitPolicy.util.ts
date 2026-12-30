import type { GuestSlotState } from "@/types/liveStage.type";

export function shouldRequireLiveExitConfirmation(isHost: boolean, sessionStatus: string | undefined, allowNavigationAfterEnd: boolean): boolean {
  return isHost && sessionStatus === "live" && !allowNavigationAfterEnd;
}

export function shouldRequireGuestLiveExitConfirmation(isHost: boolean, hasJoined: boolean, stageRole: string | undefined, guestState: GuestSlotState | undefined, sessionStatus: string | undefined): boolean {
  const occupiesStage = guestState === "joining" || guestState === "onStage" || guestState === "reconnecting";
  return !isHost && hasJoined && stageRole === "guest" && occupiesStage && sessionStatus === "live";
}
