import assert from "node:assert/strict";
import { it } from "node:test";

import { adRevenueBreakdown, formatShareBps, isAdRevenuePolicy } from "@/utils/adRevenueBreakdown.util";

it("displays backend effective shares without reconstructing them", () => {
  const rows = adRevenueBreakdown({
    baseShareBasisPoints: 4567,
    rules: [{ contentType: "ai_generated", multiplierBasisPoints: 3000, effectiveShareBasisPoints: 1370 }],
    calculationNote: "",
  });
  assert.deepEqual(rows, [{
    key: "ai_generated", label: "AI-generated content",
    calculation: "45.67% × 30% multiplier", effectiveShare: "13.7%",
  }]);
});

it("preserves zero and capped shares and handles empty rules", () => {
  assert.equal(formatShareBps(0), "0%");
  assert.equal(formatShareBps(10000), "100%");
  assert.deepEqual(adRevenueBreakdown({ baseShareBasisPoints: 0, rules: [], calculationNote: "" }), []);
});

it("accepts versioned categories while rejecting malformed or duplicate policy rules", () => {
  const policy = { baseShareBasisPoints: 8000, rules: [
    { contentType: "original", multiplierBasisPoints: 10000, effectiveShareBasisPoints: 8000 },
    { contentType: "ai_generated", multiplierBasisPoints: 3000, effectiveShareBasisPoints: 2400 },
    { contentType: "licensed_media", multiplierBasisPoints: 5000, effectiveShareBasisPoints: 4000 },
  ], calculationNote: "" };
  assert.equal(isAdRevenuePolicy(policy), true);
  assert.equal(adRevenueBreakdown(policy)[2]?.label, "Licensed Media");
  assert.equal(isAdRevenuePolicy({ ...policy, rules: [{ ...policy.rules[0], contentType: "not-valid!" }] }), false);
  assert.equal(isAdRevenuePolicy({ ...policy, rules: [policy.rules[0], policy.rules[0]] }), false);
});

it("rejects missing and inconsistent policy rates", () => {
  const original = { contentType: "original", multiplierBasisPoints: 15_000, effectiveShareBasisPoints: 10_000 };
  const ai = { contentType: "ai_generated", multiplierBasisPoints: 3_000, effectiveShareBasisPoints: 2_400 };
  const policy = { baseShareBasisPoints: 8_000, rules: [original, ai], calculationNote: "" };
  assert.equal(isAdRevenuePolicy(policy), true);
  for (const invalid of [null, undefined, {}, { ...policy, rules: null },
    { ...policy, rules: [original, original] },
    { ...policy, rules: [original, { ...ai, effectiveShareBasisPoints: 3_000 }] },
    { ...policy, baseShareBasisPoints: NaN },
    { ...policy, rules: [original, { ...ai, multiplierBasisPoints: -1 }] }]) {
    assert.equal(isAdRevenuePolicy(invalid), false);
  }
});
