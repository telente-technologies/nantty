import type { LiveStage } from "../types/liveStage.type";

const occupyingStates = new Set(["joining", "onStage", "reconnecting"]);

export function approvedGuestSlot(stage: LiveStage | null | undefined, userId: string | null | undefined): string | null {
  if (!stage || stage.myRole !== "guest" || !userId) return null;
  const slot = stage.streamers.find((entry) => entry.user.id === userId && entry.role === "guest" && occupyingStates.has(entry.state));
  return slot?.slotId ?? null;
}

export function guestGrantAllowsPublish(grant: { readonly canPublish: boolean; readonly role: string }, slotId: string | null): boolean {
  return !!slotId && grant.canPublish && grant.role === "guest";
}

export function applyStageEvent(stage: LiveStage | undefined, event: { readonly type: string; readonly [key: string]: unknown }, liveId: string, userId: string | null): LiveStage | undefined {
  if (!stage || event.liveId !== liveId || typeof event.slotId !== "string" || typeof event.userId !== "string") return stage;
  const streamer = stage.streamers.find((entry) => entry.slotId === event.slotId && entry.user.id === event.userId);
  if (!streamer) return stage;
  if (event.type === "guest.removed" || event.type === "guest.left") {
    return { ...stage, myRole: userId === event.userId && stage.myRole === "guest" ? "viewer" : stage.myRole, streamers: stage.streamers.filter((entry) => entry.slotId !== event.slotId) };
  }
  if (event.type === "guest.muted" && typeof event.audioMuted === "boolean" && typeof event.videoMuted === "boolean") {
    return { ...stage, streamers: stage.streamers.map((entry) => entry.slotId === event.slotId ? { ...entry, audioMuted: event.audioMuted as boolean, videoMuted: event.videoMuted as boolean } : entry) };
  }
  return stage;
}
