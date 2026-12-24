"use client";

import type { RemoteTrack, Room } from "livekit-client";
import { useEffect, useRef, useState } from "react";

import { Button } from "@/components/ui/button";
import { liveSafetyService } from "@/services/liveSafety.service";
import type { ID, StageGuest } from "@/types";

import styles from "./liveSafety.module.css";
import { StageConversationMedia } from "./stageConversationMedia";

export function StageConversation({ liveId, guests }: { readonly liveId: ID; readonly guests: readonly StageGuest[] }) {
  const [enabled, setEnabled] = useState(false);
  const [status, setStatus] = useState<"connecting" | "connected" | "error">("connecting");
  const [audioBlocked, setAudioBlocked] = useState(false);
  const containerRef = useRef<HTMLDivElement>(null);
  const roomRef = useRef<Room | null>(null);
  const mediaRef = useRef<StageConversationMedia | null>(null);
  const guestsRef = useRef(guests);

  useEffect(() => {
    guestsRef.current = guests;
    const room = roomRef.current;
    if (room) mediaRef.current?.sync(room.remoteParticipants.values(), guests);
  }, [guests]);

  useEffect(() => {
    if (!enabled || !containerRef.current) return;
    let cancelled = false;
    let room: Room | null = null;
    const media = new StageConversationMedia(containerRef.current, styles.guestMedia ?? "");
    mediaRef.current = media;
    const sync = () => {
      if (!cancelled && room) media.sync(room.remoteParticipants.values(), guestsRef.current);
    };
    const clear = () => {
      media.clear();
      if (roomRef.current === room) roomRef.current = null;
      if (mediaRef.current === media) mediaRef.current = null;
    };
    const connect = async () => {
      try {
        const [client, grant] = await Promise.all([import("livekit-client"), liveSafetyService.issueStageMonitorToken(liveId)]);
        if (cancelled) return;
        if (grant.canPublish !== false || grant.role !== "viewer") throw new Error("Invalid stage monitor grant.");
        room = new client.Room({ adaptiveStream: true });
        roomRef.current = room;
        room.on(client.RoomEvent.TrackPublished, sync);
        room.on(client.RoomEvent.ParticipantConnected, sync);
        room.on(client.RoomEvent.Reconnected, sync);
        room.on(client.RoomEvent.TrackSubscribed, (track, _publication, participant) => {
          if (!cancelled) media.attach(track, participant.identity, guestsRef.current);
        });
        room.on(client.RoomEvent.TrackUnsubscribed, (track: RemoteTrack) => media.detach(track));
        room.on(client.RoomEvent.Disconnected, () => {
          if (cancelled) return;
          cancelled = true;
          clear();
          setStatus("error");
        });
        await room.connect(grant.url, grant.token, { autoSubscribe: false });
        if (cancelled) {
          void room.disconnect();
          return;
        }
        sync();
        setStatus("connected");
      } catch {
        const wasCancelled = cancelled;
        cancelled = true;
        clear();
        void room?.disconnect();
        if (!wasCancelled) setStatus("error");
      }
    };
    void connect();
    return () => {
      cancelled = true;
      clear();
      void room?.disconnect();
    };
  }, [enabled, liveId]);

  return <div className={styles.reportForm}>
    <h3 className={styles.cardTitle}>Stage conversation</h3>
    <p className={styles.muted}>Connect to hear and see guests. Use headphones to avoid echo; if using OBS, exclude browser audio to avoid duplicating guests.</p>
    {enabled && status === "connecting" ? <p className={styles.muted} role="status">Connecting to guests…</p> : null}
    {enabled && status === "error" ? <p className={styles.error} role="alert">Could not connect to stage media. Disconnect and try again.</p> : null}
    {enabled && status === "connected" ? <Button variant="secondary" size="sm" onClick={() => void roomRef.current?.startAudio().then(() => setAudioBlocked(false)).catch(() => setAudioBlocked(true))}>Enable guest audio</Button> : null}
    {audioBlocked && enabled ? <p className={styles.error} role="alert">Audio could not be enabled. Check your browser audio settings and try again.</p> : null}
    <Button variant="secondary" size="sm" onClick={() => { setStatus("connecting"); setAudioBlocked(false); setEnabled(!enabled); }}>{enabled ? "Disconnect from guests" : "Connect to guests"}</Button>
    <div className={styles.guestMediaGrid} ref={containerRef} />
  </div>;
}
