import assert from "node:assert/strict";
import { it } from "node:test";

import { adRevenueBreakdown, formatShareBps } from "@/utils/adRevenueBreakdown.util";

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
