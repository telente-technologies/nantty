import type { RevenueRules } from "@/types/creator.type";

export const formatShareBps = (basisPoints: number) =>
  `${(basisPoints / 100).toLocaleString("en-GB", { maximumFractionDigits: 2 })}%`;

const contentTypeLabels: Readonly<Record<string, string>> = {
  original: "Original content",
  ai_generated: "AI-generated content",
};

function contentTypeLabel(contentType: string): string {
  return contentTypeLabels[contentType] ?? contentType.split("_").map((part) => part.charAt(0).toUpperCase() + part.slice(1)).join(" ");
}

export function adRevenueBreakdown(policy: RevenueRules["adRevenuePolicy"]) {
  return policy.rules.map((rule) => ({
    key: rule.contentType,
    label: contentTypeLabel(rule.contentType),
    calculation: `${formatShareBps(policy.baseShareBasisPoints)} × ${formatShareBps(rule.multiplierBasisPoints)} multiplier`,
    effectiveShare: formatShareBps(rule.effectiveShareBasisPoints),
  }));
}

export function isAdRevenuePolicy(value: unknown): value is RevenueRules["adRevenuePolicy"] {
  if (!value || typeof value !== "object" ||
      !("baseShareBasisPoints" in value) || !Number.isSafeInteger(value.baseShareBasisPoints) ||
      Number(value.baseShareBasisPoints) < 0 || Number(value.baseShareBasisPoints) > 10_000 ||
      !("calculationNote" in value) || typeof value.calculationNote !== "string" ||
      !("rules" in value) || !Array.isArray(value.rules) || value.rules.length > 64) return false;

  const base = Number(value.baseShareBasisPoints);
  const seen = new Set<string>();
  for (const rule of value.rules) {
    if (!rule || typeof rule !== "object" ||
        typeof rule.contentType !== "string" || !/^[a-z][a-z0-9_]{0,63}$/.test(rule.contentType) ||
        seen.has(rule.contentType) ||
        !Number.isSafeInteger(rule.multiplierBasisPoints) ||
        rule.multiplierBasisPoints < 0 || rule.multiplierBasisPoints > 30_000 ||
        !Number.isSafeInteger(rule.effectiveShareBasisPoints) ||
        rule.effectiveShareBasisPoints !== Math.min(10_000, Math.floor(base * rule.multiplierBasisPoints / 10_000))) return false;
    seen.add(rule.contentType);
  }
  return true;
}
