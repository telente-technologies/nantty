export function shouldRequireLiveExitConfirmation(isHost: boolean, sessionStatus: string | undefined, allowNavigationAfterEnd: boolean): boolean {
  return isHost && sessionStatus === "live" && !allowNavigationAfterEnd;
}

export function shouldRequireGuestLiveExitConfirmation(isHost: boolean, hasJoined: boolean, stageRole: string | undefined, sessionStatus: string | undefined): boolean {
  return !isHost && hasJoined && stageRole === "guest" && sessionStatus === "live";
}
