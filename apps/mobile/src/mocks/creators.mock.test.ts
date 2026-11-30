import { resolveMockCreatorStatus } from "./creators.mock";

describe("creator live access mock contract", () => {
  it("does not grant a seller-only or unknown account live access", () => {
    expect(resolveMockCreatorStatus(false).canGoLive).toBe(false);
    expect(resolveMockCreatorStatus(undefined).canGoLive).toBe(false);
  });

  it("grants live access only to mock accounts explicitly marked as creators", () => {
    expect(resolveMockCreatorStatus(true).canGoLive).toBe(true);
  });
});
