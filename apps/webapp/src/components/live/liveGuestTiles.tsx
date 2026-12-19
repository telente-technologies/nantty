"use client";

import { RoomEvent, Track, type Room, type Track as MediaTrack } from "livekit-client";
import { useEffect, useRef, useState } from "react";

import styles from "@/components/live/liveStagePanel.module.css";
import type { LiveStage } from "@/types/liveStage.type";

function Media({ track, muted }: { readonly track: MediaTrack; readonly muted: boolean }) {
  const ref = useRef<HTMLVideoElement | HTMLAudioElement>(null);
  useEffect(() => {
    const element = ref.current;
    if (!element) return;
    track.attach(element);
    return () => { track.detach(element); };
  }, [track]);
  return track.kind === Track.Kind.Video
    ? <video ref={ref as React.RefObject<HTMLVideoElement>} autoPlay playsInline muted />
    : <audio ref={ref as React.RefObject<HTMLAudioElement>} autoPlay muted={muted} />;
}

export function LiveGuestTiles({ room, stage, muted }: { readonly room: Room | null; readonly stage: LiveStage | null; readonly muted: boolean }) {
  const [, setRevision] = useState(0);
  useEffect(() => {
    if (!room) return;
    const update = () => setRevision((value) => value + 1);
    room.on(RoomEvent.TrackSubscribed, update).on(RoomEvent.TrackUnsubscribed, update)
      .on(RoomEvent.TrackMuted, update).on(RoomEvent.TrackUnmuted, update)
      .on(RoomEvent.LocalTrackPublished, update).on(RoomEvent.LocalTrackUnpublished, update)
      .on(RoomEvent.ParticipantConnected, update).on(RoomEvent.ParticipantDisconnected, update);
    return () => {
      room.off(RoomEvent.TrackSubscribed, update).off(RoomEvent.TrackUnsubscribed, update)
        .off(RoomEvent.TrackMuted, update).off(RoomEvent.TrackUnmuted, update)
        .off(RoomEvent.LocalTrackPublished, update).off(RoomEvent.LocalTrackUnpublished, update)
        .off(RoomEvent.ParticipantConnected, update).off(RoomEvent.ParticipantDisconnected, update);
    };
  }, [room]);
  if (!room || !stage) return null;
  return <div className={styles.tiles}>{stage.streamers.filter((streamer) => streamer.role === "guest").map((streamer) => {
    const participant = streamer.user.id === room.localParticipant.identity ? room.localParticipant : room.remoteParticipants.get(streamer.user.id);
    const tracks = participant ? [...participant.trackPublications.values()].filter((publication) => publication.track && !publication.isMuted) : [];
    return <div key={streamer.slotId} className={styles.tile}>
      <span>{streamer.user.name}</span>
      {tracks.map((publication) => publication.track ? <Media key={publication.trackSid} track={publication.track} muted={muted || participant === room.localParticipant} /> : null)}
    </div>;
  })}</div>;
}
