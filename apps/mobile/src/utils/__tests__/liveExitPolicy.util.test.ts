import { describe, expect, it } from "@jest/globals";

import { shouldRequireLiveExitConfirmation } from "@/utils/liveExitPolicy.util";

describe("live host exit policy", () => {
  it("requires confirmation when a host leaves before the server reports the live ended", () => {
    expect(shouldRequireLiveExitConfirmation(true, "live", false)).toBe(true);
    expect(shouldRequireLiveExitConfirmation(true, undefined, false)).toBe(false);
  });

  it("allows viewer exits and normal navigation after the server confirms the live ended", () => {
    expect(shouldRequireLiveExitConfirmation(false, "live", false)).toBe(false);
    expect(shouldRequireLiveExitConfirmation(true, "live", true)).toBe(false);
    expect(shouldRequireLiveExitConfirmation(true, "ended", false)).toBe(false);
  });
});
