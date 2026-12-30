import { test } from "node:test";
import assert from "node:assert/strict";
import type { CreatorEligibility } from "../types/creator.type";
import { applicationDecision, canReapply, requirementIsAvailable } from "./creatorEligibility.util";

const now = Date.parse("2026-12-24T12:00:00Z");
const timestamp = new Date(now).toISOString();
const data: CreatorEligibility = {
  eligible: true, decision: "manual_review", decisionNote: "Review required",
  metricsAvailable: true, standingAvailable: true, metricsAsOf: timestamp,
  requirements: [
    { key: "real_followers", label: "Followers", currentValue: 120, requiredValue: 100, remaining: 0, met: true, available: true, source: "analytics", dataAsOf: timestamp },
    { key: "policy_standing", label: "Standing", currentValue: 90, requiredValue: 90, remaining: 0, met: true, available: true, source: "moderation", dataAsOf: timestamp },
  ],
};
test("preserves server review and approval decisions", () => {
  assert.equal(applicationDecision(data, now), "manual_review");
  assert.equal(applicationDecision({ ...data, decision: "auto_approve" }, now), "auto_approve");
});
test("rejects stale, future and missing snapshots", () => {
  assert.equal(applicationDecision(data, now + 86_400_001), "unavailable");
  assert.equal(applicationDecision(data, now - 300_001), "unavailable");
  assert.equal(applicationDecision({ ...data, metricsAsOf: undefined }, now), "unavailable");
  assert.equal(applicationDecision({ ...data, standingAvailable: false }, now), "unavailable");
  assert.equal(requirementIsAvailable({ ...data.requirements[0]!, available: false }, data, now), false);
});
test("respects rejection and reapplication dates", () => {
  assert.equal(applicationDecision({ ...data, eligible: false, decision: "not_eligible" }, now), "not_eligible");
  assert.equal(canReapply(new Date(now + 1).toISOString(), now), false);
  assert.equal(canReapply(timestamp, now), true);
  assert.equal(canReapply("invalid", now), false);
});

test("rejects individual stale metric snapshots even when the aggregate is fresh", () => {
  const row = { ...data.requirements[0]!, dataAsOf: new Date(now - 86_400_001).toISOString() };
  assert.equal(requirementIsAvailable(row, data, now), false);
  assert.equal(applicationDecision({ ...data, requirements: [row, data.requirements[1]!] }, now), "unavailable");
});
