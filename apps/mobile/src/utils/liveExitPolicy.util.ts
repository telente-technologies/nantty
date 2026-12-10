export function shouldRequireLiveExitConfirmation(isHost: boolean, sessionStatus: string | undefined, allowNavigationAfterEnd: boolean): boolean {
  return isHost && sessionStatus === "live" && !allowNavigationAfterEnd;
}
