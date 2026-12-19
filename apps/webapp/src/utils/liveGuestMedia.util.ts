import type { LiveStage } from "../types/liveStage.type";
import { approvedGuestSlot } from "./liveStage.util";

export async function changeGuestMedia(options: {
  readonly slot: string;
  readonly userId: string | null;
  readonly enabled: boolean;
  readonly isCurrent: () => boolean;
  readonly fetchStage: () => Promise<LiveStage>;
  readonly updateMute: () => Promise<LiveStage>;
  readonly apply: () => Promise<{ readonly track?: { stop: () => void } } | undefined>;
  readonly setStage: (stage: LiveStage) => void;
}): Promise<boolean> {
  if (!options.isCurrent()) return false;
  if (options.enabled) {
    const stage = await options.fetchStage();
    if (!options.isCurrent() || approvedGuestSlot(stage, options.userId) !== options.slot) return false;
  }
  const stage = await options.updateMute();
  if (!options.isCurrent() || approvedGuestSlot(stage, options.userId) !== options.slot) return false;
  options.setStage(stage);
  const publication = await options.apply();
  if (!options.isCurrent()) {
    publication?.track?.stop();
    return false;
  }
  return true;
}
