import type { RevenueRules } from "@/types/creator.type";

export const formatShareBps = (basisPoints: number) =>
  `${(basisPoints / 100).toLocaleString("en-GB", { maximumFractionDigits: 2 })}%`;

export function adRevenueBreakdown(policy: RevenueRules["adRevenuePolicy"]) {
  return policy.rules.map((rule) => ({
    key: rule.contentType,
    label: rule.contentType === "ai_generated" ? "AI-generated content" : "Original content",
    calculation: `${formatShareBps(policy.baseShareBasisPoints)} × ${formatShareBps(rule.multiplierBasisPoints)} multiplier`,
    effectiveShare: formatShareBps(rule.effectiveShareBasisPoints),
  }));
}

export function isAdRevenuePolicy(value: unknown): value is RevenueRules["adRevenuePolicy"] {
  if (!value || typeof value !== "object" ||
      !("baseShareBasisPoints" in value) || !Number.isSafeInteger(value.baseShareBasisPoints) ||
      Number(value.baseShareBasisPoints) < 0 || Number(value.baseShareBasisPoints) > 10_000 ||
      !("calculationNote" in value) || typeof value.calculationNote !== "string" ||
      !("rules" in value) || !Array.isArray(value.rules) || value.rules.length !== 2) return false;

  const base = Number(value.baseShareBasisPoints);
  const seen = new Set<string>();
  for (const rule of value.rules) {
    if (!rule || typeof rule !== "object" ||
        (rule.contentType !== "original" && rule.contentType !== "ai_generated") ||
        seen.has(rule.contentType) ||
        !Number.isSafeInteger(rule.multiplierBasisPoints) ||
        rule.multiplierBasisPoints < 0 || rule.multiplierBasisPoints > 30_000 ||
        !Number.isSafeInteger(rule.effectiveShareBasisPoints) ||
        rule.effectiveShareBasisPoints !== Math.min(10_000, Math.floor(base * rule.multiplierBasisPoints / 10_000))) return false;
    seen.add(rule.contentType);
  }
  return true;
}
