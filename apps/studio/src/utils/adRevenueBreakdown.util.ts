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
