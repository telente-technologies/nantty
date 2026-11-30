import { resolveMockCreatorStatus } from "./creators.mock";
import { demoFanAccount, me, mockSession, suspendedDemoAccount } from "./fixtures.mock";
import { resolveMockApiRequest } from "./index";

describe("creator live access mock contract", () => {
  it("does not grant a seller-only or unknown account live access", () => {
    expect(resolveMockCreatorStatus(false).canGoLive).toBe(false);
    expect(resolveMockCreatorStatus(undefined).canGoLive).toBe(false);
  });

  it("grants live access only to mock accounts explicitly marked as creators", () => {
    expect(resolveMockCreatorStatus(true).canGoLive).toBe(true);
  });

  it("keeps the demo seller eligible only when its separate Creator Program fixture is approved", async () => {
    const originalUserId = mockSession.signedInUserId;
    try {
      mockSession.signedInUserId = me.id;
      await expect(resolveMockApiRequest("GET", "/api/v1/creators/me", undefined)).resolves.toMatchObject({ status: "approved", canGoLive: true });
      mockSession.signedInUserId = demoFanAccount.id;
      await expect(resolveMockApiRequest("GET", "/api/v1/creators/me", undefined)).resolves.toMatchObject({ status: "none", canGoLive: false });
      await expect(resolveMockApiRequest("POST", "/api/v1/lives", { title: "Fan live", category: "justChatting" })).rejects.toMatchObject({ status: 403, code: "CREATOR_PROGRAM_REQUIRED" });
      mockSession.signedInUserId = suspendedDemoAccount.id;
      await expect(resolveMockApiRequest("GET", "/api/v1/creators/me", undefined)).resolves.toMatchObject({ status: "none", canGoLive: false });
    } finally {
      mockSession.signedInUserId = originalUserId;
    }
  });
});
