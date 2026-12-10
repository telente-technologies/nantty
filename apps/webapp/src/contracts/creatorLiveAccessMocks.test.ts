import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { resolveMockCreatorStatus } from "../mocks/creators.mock";

describe("creator live access mock contract", () => {
  it("does not grant a seller-only or unknown account live access", () => {
    assert.equal(resolveMockCreatorStatus(false).canGoLive, false);
    assert.equal(resolveMockCreatorStatus(undefined).canGoLive, false);
  });

  it("grants live access only to mock accounts explicitly marked as creators", () => {
    assert.equal(resolveMockCreatorStatus(true).canGoLive, true);
  });
});
