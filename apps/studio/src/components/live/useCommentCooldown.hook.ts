"use client";

import { useCallback, useEffect, useState } from "react";

import { commentCooldownKey, readStoredCommentCooldown, remainingCommentCooldownSeconds } from "@/utils/liveCommentCooldown.util";

type CooldownState = { readonly key: string; readonly deadline: number | null; readonly now: number };

export function useCommentCooldown(liveId: string, userId: string | null) {
  const key = userId ? commentCooldownKey(liveId, userId) : null;
  const [state, setState] = useState<CooldownState | null>(null);

  useEffect(() => {
    if (!key) return;
    const timer = window.setTimeout(() => {
      const now = Date.now();
      let deadline: number | null;
      try {
        deadline = readStoredCommentCooldown(window.sessionStorage, key, now);
      } catch {
        deadline = null;
      }
      setState({ key, deadline, now });
    }, 0);
    return () => window.clearTimeout(timer);
  }, [key]);

  useEffect(() => {
    if (!key || state?.key !== key || state.deadline === null) return;
    const timer = window.setInterval(() => {
      const now = Date.now();
      setState((current) => current?.key === key ? { ...current, now, deadline: current.deadline !== null && current.deadline <= now ? null : current.deadline } : current);
    }, 250);
    return () => window.clearInterval(timer);
  }, [key, state?.key, state?.deadline]);

  const setDeadline = useCallback((deadline: number) => {
    if (!key) return;
    try {
      window.sessionStorage.setItem(key, String(deadline));
    } catch {
      setState({ key, deadline, now: Date.now() });
      return;
    }
    setState({ key, deadline, now: Date.now() });
  }, [key]);

  const current = state?.key === key ? state : null;
  const ready = key !== null && current !== null;
  const deadline = current?.deadline ?? null;
  return { ready, deadline, seconds: current ? remainingCommentCooldownSeconds(deadline, current.now) : 0, setDeadline };
}
