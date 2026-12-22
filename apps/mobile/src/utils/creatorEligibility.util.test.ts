import { describe, expect, it } from "@jest/globals";

import type { CreatorEligibilityRequirement } from "@/types/creator.type";
import { describeCreatorProgress, formatCreatorDataAsOf } from "./creatorEligibility.util";

const requirement: CreatorEligibilityRequirement = {
  key: "real_followers", label: "Real followers", currentValue: 4000,
  requiredValue: 10000, remaining: 6000, met: false, available: true, source: "analytics",
};

describe("creator eligibility presentation", () => {
  it("shows the remaining target and never presents missing data as zero", () => {
    expect(describeCreatorProgress(requirement)).toContain(requirement.remaining.toLocaleString());
    const unavailable = describeCreatorProgress({ ...requirement, available: false });
    expect(unavailable).toContain(requirement.requiredValue.toLocaleString());
    expect(unavailable).not.toContain(requirement.currentValue.toLocaleString());
    expect(describeCreatorProgress({ ...requirement, currentValue: 10000, met: true, remaining: 0 })).not.toContain("to go");
  });

  it("omits invalid or missing freshness timestamps", () => {
    expect(formatCreatorDataAsOf(undefined)).toBeNull();
    expect(formatCreatorDataAsOf("invalid")).toBeNull();
    expect(formatCreatorDataAsOf("2026-12-01T00:00:00Z")).toBeTruthy();
  });
});
