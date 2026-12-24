export function stagePollingInterval(enabled: boolean, isRealtime: boolean): number | false {
  if (!enabled) return false;
  return isRealtime ? 60_000 : 15_000;
}
