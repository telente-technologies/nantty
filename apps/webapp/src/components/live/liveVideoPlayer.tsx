"use client";

import { createLocalAudioTrack, createLocalVideoTrack, Track, type Participant, type RemoteParticipant, type RemoteTrack, type Room } from "livekit-client";
import { useEffect, useLayoutEffect, useRef, useState } from "react";

import styles from "@/components/live/liveRoom.module.css";
import { MediaImage } from "@/components/ui/media";
import { LiveGuestTiles } from "@/components/live/liveGuestTiles";
import { LiveCaptureNotice } from "@/components/live/liveCaptureNotice";
import stageStyles from "@/components/live/liveStagePanel.module.css";
import { WebappRequestError } from "@/services/clientApi.service";
import { liveStageService } from "@/services/liveStage.service";
import { liveService } from "@/services/webActions.service";
import type { LiveStage } from "@/types/liveStage.type";
import { canUseWebRtc, isBlockedUriForHost, liveVideoStateMessage, readUrlHost, stateAfterRoomDisconnect, type LiveVideoState } from "@/utils/liveRoom.util";
import { approvedGuestSlot, guestGrantAllowsPublish } from "@/utils/liveStage.util";
import { changeGuestMedia } from "@/utils/liveGuestMedia.util";
import { disposeLiveRoom } from "@/utils/liveRoomCleanup.util";
import { capturePolicyReloadNotice } from "@/utils/liveCapturePolicy.util";

export interface LiveVideoPlayerProps {
  readonly liveId: string;
  readonly hostId: string;
  readonly coverUrl: string | null;
  readonly isSignedIn: boolean;
  readonly isOwnLive: boolean;
  readonly onRoomClosed: () => void;
  readonly guestSlot: string | null;
  readonly isLeavingStage: boolean;
  readonly userId: string | null;
  readonly stage: LiveStage | null;
  readonly refreshStage: () => void;
  readonly setStage: (stage: LiveStage) => void;
}

const MAX_RETRIES = 5;

export function LiveVideoPlayer({ liveId, hostId, coverUrl, isSignedIn, isOwnLive, onRoomClosed, guestSlot, isLeavingStage, userId, stage, refreshStage, setStage }: LiveVideoPlayerProps) {
  const videoRef = useRef<HTMLVideoElement>(null);
  const audioRef = useRef<HTMLAudioElement>(null);
  const roomRef = useRef<Room | null>(null);
  const onRoomClosedRef = useRef(onRoomClosed);
  const guestSlotRef = useRef(guestSlot);
  const isLeavingStageRef = useRef(isLeavingStage);
  const stageRef = useRef(stage);
  const refreshStageRef = useRef(refreshStage);
  const mediaBusyRef = useRef(false);
  const pendingCaptures = useRef(new Map<MediaStreamTrack, "audio" | "video">());
  const stopPendingCaptures = (kind?: "audio" | "video") => {
    for (const [track, source] of pendingCaptures.current) {
      if (!kind || kind === source) {
        track.stop();
        pendingCaptures.current.delete(track);
      }
    }
  };
  useLayoutEffect(() => {
    guestSlotRef.current = guestSlot;
    isLeavingStageRef.current = isLeavingStage;
    stageRef.current = stage;
    refreshStageRef.current = refreshStage;
  }, [guestSlot, isLeavingStage, stage, refreshStage]);
  const [connectedRoom, setConnectedRoom] = useState<Room | null>(null);
  const [canPublish, setCanPublish] = useState(false);
  const [micOn, setMicOn] = useState(false);
  const [cameraOn, setCameraOn] = useState(false);
  const [mediaError, setMediaError] = useState<string | null>(null);
  const gate: LiveVideoState | null = isOwnLive ? "ownLive" : isSignedIn ? null : "signedOut";
  const [connectionState, setState] = useState<LiveVideoState>("connecting");
  const state = gate ?? connectionState;
  const [isMuted, setIsMuted] = useState(true);

  useEffect(() => {
    onRoomClosedRef.current = onRoomClosed;
  });

  useEffect(() => {
    if (isOwnLive || !isSignedIn) return undefined;
    let isCancelled = false;
    let attempt = 0;
    let retryTimer: ReturnType<typeof setTimeout> | undefined;
    let isBlockedByPolicy = false;
    let mediaHost = "";
    let reports = Promise.resolve();
    const report = (connected: boolean) => {
      if (!guestSlot) return;
      reports = reports.then(() => liveStageService.connection(liveId, connected)).then(() => undefined).catch(() => undefined);
    };
    const noticePolicyBlock = (event: SecurityPolicyViolationEvent) => {
      if (!mediaHost || !isBlockedUriForHost(event.blockedURI, mediaHost)) return;
      isBlockedByPolicy = true;
      clearTimeout(retryTimer);
      const current = roomRef.current;
      roomRef.current = null;
      stopPendingCaptures();
      disposeLiveRoom(current);
      setConnectedRoom(null);
      setCanPublish(false);
      setMicOn(false);
      setCameraOn(false);
      setState("unavailable");
    };
    document.addEventListener("securitypolicyviolation", noticePolicyBlock);

    const connect = async () => {
      const client = await import("livekit-client");
      if (isCancelled) return;
      if (!canUseWebRtc(window as unknown as { RTCPeerConnection?: unknown })) return setState("blocked");
      const { Room, RoomEvent, Track, ParticipantKind } = client;
      const isStreamer = (participant: Participant) => participant.identity === hostId || participant.kind === ParticipantKind.INGRESS;
      const attachTrack = (track: RemoteTrack, participant: RemoteParticipant) => {
        if (!isStreamer(participant)) return;
        if (track.kind === Track.Kind.Video && videoRef.current) {
          track.attach(videoRef.current);
          setState("playing");
        }
        if (track.kind === Track.Kind.Audio && audioRef.current) track.attach(audioRef.current);
      };
      const room = new Room({ adaptiveStream: true, dynacast: false });
      roomRef.current = room;
      room
        .on(RoomEvent.TrackSubscribed, (track, _publication, participant) => attachTrack(track, participant))
        .on(RoomEvent.TrackUnsubscribed, (track, _publication, participant) => {
          track.detach();
          if (track.kind === Track.Kind.Video && isStreamer(participant)) setState("waiting");
        })
        .on(RoomEvent.TrackMuted, (publication, participant) => {
          if (publication.kind === Track.Kind.Video && isStreamer(participant)) setState("waiting");
        })
        .on(RoomEvent.TrackUnmuted, (publication, participant) => {
          if (publication.kind === Track.Kind.Video && isStreamer(participant)) setState("playing");
        })
        .on(RoomEvent.Reconnecting, () => {
          if (guestSlot) {
            report(false);
            scheduleRetry();
          } else setState("reconnecting");
        })
        .on(RoomEvent.Reconnected, () => setState(videoRef.current?.srcObject ? "playing" : "waiting"))
        .on(RoomEvent.Disconnected, (reason) => {
          if (isCancelled || roomRef.current !== room) return;
          const next = stateAfterRoomDisconnect(reason);
          if (next === "ended") onRoomClosedRef.current();
          if (guestSlot) report(false);
          if (next !== "retry") {
            roomRef.current = null;
            disposeLiveRoom(room);
            setConnectedRoom(null);
            setCanPublish(false);
            setMicOn(false);
            setCameraOn(false);
            if (guestSlot) refreshStageRef.current();
            return setState(next);
          }
          scheduleRetry();
        });
      try {
        if (guestSlot) {
          const currentStage = await liveStageService.fetch(liveId);
          if (isCancelled) return;
          if (approvedGuestSlot(currentStage, userId) !== guestSlot || guestSlotRef.current !== guestSlot) {
            refreshStageRef.current();
            roomRef.current = null;
            disposeLiveRoom(room);
            return setState("unavailable");
          }
        }
        const grant = await liveService.issueMediaToken(liveId);
        if (isCancelled) return;
        if (guestSlot && !guestGrantAllowsPublish(grant, guestSlot)) {
          refreshStageRef.current();
          roomRef.current = null;
          disposeLiveRoom(room);
          return setState("unavailable");
        }
        mediaHost = readUrlHost(grant.url);
        await room.connect(grant.url, grant.token, { autoSubscribe: true });
        if (isCancelled || (guestSlot && guestSlotRef.current !== guestSlot)) return disposeLiveRoom(room);
        if (guestSlot) {
          const currentStage = await liveStageService.mute(liveId, "me", { audio: true, video: true });
          if (isCancelled || guestSlotRef.current !== guestSlot || approvedGuestSlot(currentStage, userId) !== guestSlot) {
            if (roomRef.current === room) roomRef.current = null;
            disposeLiveRoom(room);
            refreshStageRef.current();
            return;
          }
          refreshStageRef.current();
        }
        attempt = 0;
        setConnectedRoom(room);
        setCanPublish(guestGrantAllowsPublish(grant, guestSlot));
        report(true);
        setState("waiting");
        for (const participant of room.remoteParticipants.values()) {
          for (const publication of participant.trackPublications.values()) {
            if (publication.track) attachTrack(publication.track, participant);
          }
        }
      } catch (error) {
        if (isCancelled) return;
        if (error instanceof WebappRequestError && error.status > 0 && error.status < 500) {
          roomRef.current = null;
          disposeLiveRoom(room);
          if (error.code === "LIVE_NOT_ACTIVE") onRoomClosedRef.current();
          setState(error.code === "LIVE_NOT_ACTIVE" ? "ended" : error.code === "LIVE_VIDEO_MOCK_PREVIEW" ? "mockPreview" : "unavailable");
          return;
        }
        scheduleRetry();
      }
    };

    const scheduleRetry = () => {
      if (isBlockedByPolicy) return;
      setConnectedRoom(null);
      setCanPublish(false);
      setMicOn(false);
      setCameraOn(false);
      const previous = roomRef.current;
      roomRef.current = null;
      disposeLiveRoom(previous);
      if (attempt >= MAX_RETRIES) return setState("blocked");
      setState("reconnecting");
      retryTimer = setTimeout(() => void connect(), Math.min(15_000, 1_000 * 2 ** attempt));
      attempt += 1;
    };

    void connect();
    return () => {
      isCancelled = true;
      document.removeEventListener("securitypolicyviolation", noticePolicyBlock);
      clearTimeout(retryTimer);
      const room = roomRef.current;
      roomRef.current = null;
      setConnectedRoom(null);
      setCanPublish(false);
      setMicOn(false);
      setCameraOn(false);
      stopPendingCaptures();
      disposeLiveRoom(room);
    };
  }, [liveId, hostId, isSignedIn, isOwnLive, guestSlot, userId]);

  useEffect(() => {
    const streamer = stage?.streamers.find((entry) => entry.slotId === guestSlot);
    const room = roomRef.current;
    if (!room || !streamer) return;
    if (streamer.audioMuted) stopPendingCaptures("audio");
    if (streamer.videoMuted) stopPendingCaptures("video");
    if (streamer.audioMuted && micOn) {
      const track = room.localParticipant.getTrackPublication(Track.Source.Microphone)?.track;
      if (track) {
        track.stop();
        void room.localParticipant.unpublishTrack(track, true).catch(() => undefined).then(() => setMicOn(false));
      }
    }
    if (streamer.videoMuted && cameraOn) {
      const track = room.localParticipant.getTrackPublication(Track.Source.Camera)?.track;
      if (track) {
        track.stop();
        void room.localParticipant.unpublishTrack(track, true).catch(() => undefined).then(() => setCameraOn(false));
      }
    }
  }, [stage, guestSlot, micOn, cameraOn]);

  useEffect(() => {
    if (!isLeavingStage) return;
    stopPendingCaptures();
    const room = roomRef.current;
    if (!room) return;
    for (const source of [Track.Source.Microphone, Track.Source.Camera]) {
      const track = room.localParticipant.getTrackPublication(source)?.track;
      if (!track) continue;
      track.stop();
      void room.localParticipant.unpublishTrack(track, true).catch(() => undefined);
    }
    setMicOn(false);
    setCameraOn(false);
  }, [isLeavingStage]);

  const toggleMedia = async (kind: "audio" | "video") => {
    const room = roomRef.current;
    const slot = guestSlotRef.current;
    if (!room || !slot || !canPublish || isLeavingStageRef.current) return;
    const enabled = kind === "audio" ? !micOn : !cameraOn;
    if (enabled && mediaBusyRef.current) return;
    const policyNotice = enabled ? capturePolicyReloadNotice(document, kind) : null;
    if (policyNotice) {
      setMediaError(policyNotice);
      return;
    }
    if (enabled) mediaBusyRef.current = true;
    if (!enabled) {
      const source = kind === "audio" ? Track.Source.Microphone : Track.Source.Camera;
      const track = room.localParticipant.getTrackPublication(source)?.track;
      track?.stop();
      if (track) void room.localParticipant.unpublishTrack(track, true).catch(() => undefined);
      if (kind === "audio") setMicOn(false);
      else setCameraOn(false);
    }
    setMediaError(null);
    try {
      const applied = await changeGuestMedia({
        slot, userId, enabled,
        isCurrent: () => guestSlotRef.current === slot && roomRef.current === room,
        fetchStage: () => liveStageService.fetch(liveId),
        updateMute: () => liveStageService.mute(liveId, "me", kind === "audio" ? { audio: !enabled } : { video: !enabled }),
        apply: async () => {
          if (!enabled) return undefined;
          const track = kind === "audio" ? await createLocalAudioTrack() : await createLocalVideoTrack();
          const capture = track.mediaStreamTrack;
          pendingCaptures.current.set(capture, kind);
          if (isLeavingStageRef.current || guestSlotRef.current !== slot || roomRef.current !== room) {
            pendingCaptures.current.delete(capture);
            track.stop();
            return undefined;
          }
          try {
            const fresh = await liveStageService.fetch(liveId);
            const streamer = fresh.streamers.find((entry) => entry.slotId === slot && entry.user.id === userId);
            const latest = stageRef.current?.streamers.find((entry) => entry.slotId === slot && entry.user.id === userId);
            if (capture.readyState === "ended" || isLeavingStageRef.current || guestSlotRef.current !== slot || roomRef.current !== room || approvedGuestSlot(fresh, userId) !== slot || !streamer || !latest || (kind === "audio" ? streamer.audioMuted || latest.audioMuted : streamer.videoMuted || latest.videoMuted)) {
              track.stop();
              refreshStageRef.current();
              return undefined;
            }
            return await room.localParticipant.publishTrack(track);
          } catch (error) {
            track.stop();
            throw error;
          } finally {
            pendingCaptures.current.delete(capture);
          }
        },
        setStage: (next) => {
          stageRef.current = next;
          setStage(next);
        },
      });
      if (!applied) {
        refreshStageRef.current();
        return;
      }
      if (kind === "audio") setMicOn(enabled && !!room.localParticipant.getTrackPublication(Track.Source.Microphone));
      else setCameraOn(enabled && !!room.localParticipant.getTrackPublication(Track.Source.Camera));
      refreshStageRef.current();
    } catch {
      if (enabled && roomRef.current === room && guestSlotRef.current === slot) {
        void liveStageService.mute(liveId, "me", kind === "audio" ? { audio: true } : { video: true }).catch(() => undefined);
      }
      setMediaError("Could not change media. Check your permissions and stage access, then try again. Reload this page if you navigated here from another page.");
      refreshStageRef.current();
    } finally {
      if (enabled) mediaBusyRef.current = false;
    }
  };

  const toggleSound = () => {
    const audio = audioRef.current;
    if (!audio) return;
    const nextMuted = !isMuted;
    audio.muted = nextMuted;
    setIsMuted(nextMuted);
    if (!nextMuted) void roomRef.current?.startAudio().then(() => audio.play()).catch(() => undefined);
  };

  const message = liveVideoStateMessage(state);
  return (
    <>
      {state === "playing" || state === "reconnecting" ? null : <MediaImage src={coverUrl} alt="" sizes="(max-width: 1024px) 100vw, 720px" />}
      <video ref={videoRef} className={styles.video} hidden={state !== "playing" && state !== "reconnecting"} autoPlay muted playsInline aria-label="Live video" />
      <audio ref={audioRef} autoPlay muted />
      <LiveGuestTiles room={connectedRoom} stage={stage} muted={isMuted} />
      {state === "connecting" ? <span className={styles.videoNotice} role="status">Loading the live video…</span> : null}
      {message ? <span className={styles.videoNotice} role="status">{message}</span> : null}
      {connectedRoom ? (
        <button type="button" className={styles.soundButton} aria-pressed={!isMuted} onClick={toggleSound}>
          {isMuted ? "Tap to unmute" : "Mute"}
        </button>
      ) : null}
      {canPublish && guestSlot ? <div className={stageStyles.mediaControls}>
        <button type="button" aria-pressed={micOn} onClick={() => void toggleMedia("audio")}>{micOn ? "Turn mic off" : "Turn mic on"}</button>
        <button type="button" aria-pressed={cameraOn} onClick={() => void toggleMedia("video")}>{cameraOn ? "Turn camera off" : "Turn camera on"}</button>
      </div> : null}
      {mediaError ? <LiveCaptureNotice className={styles.videoNotice} message={mediaError} onReload={() => window.location.reload()} /> : null}
    </>
  );
}
