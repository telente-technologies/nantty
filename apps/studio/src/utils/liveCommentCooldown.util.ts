import { StudioRequestError } from "@/services/clientApi.service";

const MINIMUM_COMMENT_COOLDOWN_SECONDS = 5;

export function readCommentCooldownDeadline(nextCommentAt?: string, now = Date.now()): number {
  const serverDeadline = nextCommentAt ? Date.parse(nextCommentAt) : Number.NaN;
  return Number.isFinite(serverDeadline) && serverDeadline > now
    ? serverDeadline
    : now + MINIMUM_COMMENT_COOLDOWN_SECONDS * 1000;
}

export function readCommentRetryDeadline(error: unknown, now = Date.now()): number | null {
  if (!(error instanceof StudioRequestError) || error.code !== "SLOW_MODE") return null;
  const detailSeconds = Number(error.details?.retryAfterSeconds);
  const retrySeconds = Number.isFinite(detailSeconds) && detailSeconds > 0 ? detailSeconds : error.retryAfterSeconds;
  return now + Math.max(1, retrySeconds ?? MINIMUM_COMMENT_COOLDOWN_SECONDS) * 1000;
}

export function remainingCommentCooldownSeconds(deadline: number | null, now = Date.now()): number {
  return deadline === null ? 0 : Math.max(0, Math.ceil((deadline - now) / 1000));
}
