import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { LocalVideoTrack } from "livekit-client";
import type { TrackReference } from "@livekit/react-native";

import { bindLiveCameraEffects, detectLiveCameraEffectsSupport, liveCameraEffectsSupportMessage, type LiveCameraBackground, type LiveCameraEffectsBinding, type LiveCameraEffectsSupport } from "@/services/live/liveCameraEffects.service";

export interface LiveCameraBackgroundState {
  readonly choice: LiveCameraBackground;
  readonly support: LiveCameraEffectsSupport;
  readonly supportMessage: string | null;
  readonly busy: boolean;
  readonly error: string | null;
  readonly hasCamera: boolean;
  readonly choose: (background: LiveCameraBackground) => void;
  readonly retry: () => void;
}

const APPLY_ERROR = "Couldn't apply this background. Try again or choose another one.";

export function useLiveCameraBackground(cameraTrackRef: TrackReference | undefined): LiveCameraBackgroundState {
  const support = useMemo(detectLiveCameraEffectsSupport, []);
  const [choice, setChoice] = useState<LiveCameraBackground>("none");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [attempt, setAttempt] = useState(0);
  const bound = useRef<{ readonly trackId: string; readonly binding: LiveCameraEffectsBinding } | null>(null);
  const mediaTrack = (cameraTrackRef?.publication.track as LocalVideoTrack | undefined)?.mediaStreamTrack;
  const mediaTrackId = mediaTrack?.id;
  const latestMediaTrack = useRef(mediaTrack);
  useEffect(() => {
    latestMediaTrack.current = mediaTrack;
  });

  useEffect(() => {
    const track = latestMediaTrack.current;
    if (support !== "supported" || !track || track.id !== mediaTrackId || (choice === "none" && bound.current?.trackId !== track.id)) {
      setBusy(false);
      return undefined;
    }
    let cancelled = false;
    setBusy(true);
    void (async () => {
      try {
        let current = bound.current;
        if (current?.trackId !== track.id) {
          current = { trackId: track.id, binding: await bindLiveCameraEffects(track) };
          bound.current = current;
        }
        if (cancelled) return;
        current.binding.apply(choice);
        setError(null);
      } catch {
        if (!cancelled) setError(APPLY_ERROR);
      } finally {
        if (!cancelled) setBusy(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [support, mediaTrackId, choice, attempt]);

  const choose = useCallback((background: LiveCameraBackground) => {
    setError(null);
    setChoice(background);
  }, []);

  return {
    choice,
    support,
    supportMessage: liveCameraEffectsSupportMessage(support),
    busy,
    error,
    hasCamera: mediaTrackId !== undefined,
    choose,
    retry: () => setAttempt((value) => value + 1),
  };
}
