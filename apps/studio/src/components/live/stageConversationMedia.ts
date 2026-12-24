import type { RemoteParticipant, RemoteTrack } from "livekit-client";

import type { StageGuest } from "@/types";

type TrackKey = string | RemoteTrack;

export class StageConversationMedia {
  private readonly tracks = new Map<TrackKey, { track: RemoteTrack; element: HTMLMediaElement; userId: string }>();

  public constructor(private readonly container: HTMLElement, private readonly className: string) {}

  public attach(track: RemoteTrack, userId: string, guests: readonly StageGuest[]): void {
    const guest = guests.find((entry) => entry.role === "guest" && entry.user.id === userId);
    if (!guest) return;
    const key = track.sid ?? track;
    const existing = this.tracks.get(key);
    if (existing?.track === track) return;
    if (existing) this.remove(key);
    const element = track.attach();
    element.autoplay = true;
    element.setAttribute("aria-label", `${guest.user.name || guest.user.username} ${track.kind}`);
    if (track.kind === "video") (element as HTMLVideoElement).playsInline = true;
    element.className = this.className;
    this.container.appendChild(element);
    this.tracks.set(key, { track, element, userId });
  }

  public detach(track: RemoteTrack): void {
    const key = track.sid ?? track;
    if (this.tracks.get(key)?.track === track) this.remove(key);
  }

  public sync(participants: Iterable<RemoteParticipant>, guests: readonly StageGuest[]): void {
    for (const [key, attached] of this.tracks) {
      if (!guests.some((guest) => guest.role === "guest" && guest.user.id === attached.userId)) this.remove(key);
    }
    for (const participant of participants) {
      const isGuest = guests.some((guest) => guest.role === "guest" && guest.user.id === participant.identity);
      for (const publication of participant.trackPublications.values()) {
        if (publication.isDesired !== isGuest) publication.setSubscribed(isGuest);
        if (isGuest && publication.track) this.attach(publication.track, participant.identity, guests);
      }
    }
  }

  public clear(): void {
    for (const key of this.tracks.keys()) this.remove(key);
  }

  private remove(key: TrackKey): void {
    const attached = this.tracks.get(key);
    if (!attached) return;
    attached.track.detach(attached.element);
    attached.element.remove();
    this.tracks.delete(key);
  }
}
