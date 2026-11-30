export function shouldRequireLiveExitConfirmation(isHost: boolean, sessionStatus: string | undefined, allowNavigationAfterEnd: boolean): boolean {
  return isHost && sessionStatus !== "ended" && !allowNavigationAfterEnd;
}
