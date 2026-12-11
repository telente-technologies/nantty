"use client";

import { useCallback, useEffect, useRef, useState } from "react";

export type CameraBackground = "none" | "blur" | "studio" | "concert" | "desk";
const BACKGROUNDS: readonly CameraBackground[] = ["none", "blur", "studio", "concert", "desk"];
const IMAGES: Record<Exclude<CameraBackground, "none" | "blur">, string> = {
  studio: "/photos/talkHostStudio.webp",
  concert: "/photos/musicConcertNeon.webp",
  desk: "/photos/deskStreamSetup.webp",
};

export function useCameraBackground(liveId: string, camera: MediaStreamTrack | null, onTrack: (track: MediaStreamTrack) => void) {
  const active = useRef<import("livekit-client").LocalVideoTrack | null>(null);
  const [choice, setChoice] = useState<CameraBackground>("none");
  const [supported, setSupported] = useState(false);
  const [ready, setReady] = useState(false);
  const [busy, setBusy] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    try {
      const saved = sessionStorage.getItem(`live-background:${liveId}`);
      if (saved && BACKGROUNDS.includes(saved as CameraBackground)) setChoice(saved as CameraBackground);
    } catch { /* Storage may be disabled. */ }
    void import("@livekit/track-processors").then(({ supportsBackgroundProcessors }) => {
      if (!cancelled) setSupported(supportsBackgroundProcessors());
    }).catch(() => {
      if (!cancelled) setSupported(false);
    }).finally(() => {
      if (!cancelled) setReady(true);
    });
    return () => { cancelled = true; };
  }, [liveId]);

  const choose = useCallback((value: CameraBackground) => {
    setError(null);
    setChoice(value);
    try { sessionStorage.setItem(`live-background:${liveId}`, value); } catch { /* Storage may be disabled. */ }
  }, [liveId]);

  useEffect(() => () => {
    if (active.current) void active.current.stopProcessor().catch(() => undefined);
    active.current = null;
  }, []);

  useEffect(() => {
    if (!ready) return;
    let cancelled = false;
    if (!camera) {
      if (active.current) void active.current.stopProcessor().catch(() => undefined);
      active.current = null;
      setBusy(false);
      return;
    }
    if (choice === "none" || !supported) {
      onTrack(camera);
      if (active.current) void active.current.stopProcessor().catch(() => undefined);
      active.current = null;
      if (choice !== "none") setError("Background effects are not supported in this browser. Try a recent Chrome or Edge.");
      setBusy(false);
      return;
    }
    setBusy(true);
    void (async () => {
      let local: import("livekit-client").LocalVideoTrack | null = null;
      try {
        const [{ LocalVideoTrack }, { BackgroundProcessor }] = await Promise.all([import("livekit-client"), import("@livekit/track-processors")]);
        if (cancelled) return;
        local = new LocalVideoTrack(camera, undefined, true);
        const processor = choice === "blur"
          ? BackgroundProcessor({ mode: "background-blur", blurRadius: 12 })
          : BackgroundProcessor({ mode: "virtual-background", imagePath: IMAGES[choice] });
        await local.setProcessor(processor);
        if (!cancelled) {
          const previous = active.current;
          active.current = local;
          onTrack(local.mediaStreamTrack);
          local = null;
          if (previous) void previous.stopProcessor().catch(() => undefined);
          setError(null);
        }
      } catch {
        if (!cancelled) setError("Could not apply this background. Check your connection and try again.");
      } finally {
        if (local) void local.stopProcessor().catch(() => undefined);
        if (!cancelled) setBusy(false);
      }
    })();
    return () => { cancelled = true; };
  }, [camera, choice, onTrack, ready, supported, attempt]);

  return { choice, choose, supported, ready, busy, error, retry: () => setAttempt((value) => value + 1) };
}
