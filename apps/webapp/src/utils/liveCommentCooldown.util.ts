import { WebappRequestError } from "@/services/clientApi.service";

export function readCommentCooldownDeadline(nextCommentAt?: string, now = Date.now()): number {
  const serverDeadline = nextCommentAt ? Date.parse(nextCommentAt) : Number.NaN;
  return Number.isFinite(serverDeadline) && serverDeadline > now ? serverDeadline : now + 5000;
}

export function readCommentRetryDeadline(error: unknown, now = Date.now()): number | null {
  if (!(error instanceof WebappRequestError) || error.status !== 429) return null;
  const detailSeconds = Number(error.details?.retryAfterSeconds);
  const headerSeconds = Number(error.retryAfterSeconds);
  const retrySeconds = Math.max(
    Number.isFinite(detailSeconds) && detailSeconds > 0 ? detailSeconds : 0,
    Number.isFinite(headerSeconds) && headerSeconds > 0 ? headerSeconds : 0,
  );
  return now + (retrySeconds || 5) * 1000;
}

export function remainingCommentCooldownSeconds(deadline: number | null, now = Date.now()): number {
  return deadline === null ? 0 : Math.max(0, Math.ceil((deadline - now) / 1000));
}

export function createPendingLiveComment(text: string, now = Date.now()) {
  return { text, queuedAt: now };
}

export function canReplayLiveComment(queuedAt: number, deadline: number | null, ended: boolean, now = Date.now()): boolean {
  return !ended && now >= queuedAt && now - queuedAt < 30_000 && (deadline === null || deadline <= now);
}

export function commentCooldownKey(liveId: string, userId: string): string {
  return `live-comment-cooldown:${JSON.stringify([liveId, userId])}`;
}

export function readStoredCommentCooldown(storage: Pick<Storage, "getItem" | "removeItem">, key: string, now = Date.now()): number | null {
  try {
    const saved = Number(storage.getItem(key));
    if (Number.isFinite(saved) && saved > now) return saved;
    storage.removeItem(key);
  } catch {
    return null;
  }
  return null;
}
