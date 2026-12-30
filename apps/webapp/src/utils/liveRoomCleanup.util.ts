import type { Room } from "livekit-client";

export function disposeLiveRoom(room: Room | null | undefined): void {
  if (!room) return;
  room.removeAllListeners();
  for (const publication of room.localParticipant.trackPublications.values()) publication.track?.stop();
  void room.disconnect().catch(() => undefined);
}
