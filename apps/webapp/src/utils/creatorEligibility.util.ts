import type { CreatorEligibility, CreatorEligibilityRequirement } from "../types/creator.type";

const maxAge = 24 * 60 * 60 * 1000;
const futureTolerance = 5 * 60 * 1000;
const metrics = new Set(["qualifying_impressions_30d", "real_followers", "verified_followers", "original_posts"]);

// Match the snapshot validity window in the users service.
function fresh(timestamp: string | undefined, now: number): boolean {
  const time = timestamp ? Date.parse(timestamp) : NaN;
  return Number.isFinite(time) && time >= now - maxAge && time <= now + futureTolerance;
}

export function requirementIsAvailable(row: CreatorEligibilityRequirement, data: CreatorEligibility, now: number): boolean {
  if (!row.available) return false;
  if (metrics.has(row.key)) return data.metricsAvailable && fresh(data.metricsAsOf, now) && fresh(row.dataAsOf, now);
  if (row.key === "policy_standing") return data.standingAvailable && fresh(row.dataAsOf, now);
  return true;
}

export function applicationDecision(data: CreatorEligibility, now: number): CreatorEligibility["decision"] {
  if (!data.metricsAvailable || !data.standingAvailable || !fresh(data.metricsAsOf, now) ||
      !data.requirements.some(row => row.key === "policy_standing") ||
      data.requirements.some(row => !requirementIsAvailable(row, data, now))) return "unavailable";
  if (!data.eligible) return data.decision === "not_eligible" ? "not_eligible" : "unavailable";
  return data.decision === "auto_approve" || data.decision === "manual_review" ? data.decision : "unavailable";
}

export function canReapply(date: string | null | undefined, now: number): boolean {
  if (!date) return true;
  const time = Date.parse(date);
  return Number.isFinite(time) && time <= now;
}
