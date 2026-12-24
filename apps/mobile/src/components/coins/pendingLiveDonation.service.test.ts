const mockValues = new Map<string, string>();
jest.mock("expo-crypto", () => ({
  CryptoDigestAlgorithm: { SHA256: "sha256" },
  digestStringAsync: async (_algorithm: string, value: string) => value,
}));
jest.mock("@/utils/secureStorage.util", () => ({
  secureStorage: {
    get: async (key: string) => mockValues.get(key) ?? null,
    set: async (key: string, value: string) => { mockValues.set(key, value); },
    remove: async (key: string) => { mockValues.delete(key); },
  },
}));

import { clearPendingLiveDonation, readPendingLiveDonation, savePendingLiveDonation } from "./pendingLiveDonation.service";

describe("pending live donations", () => {
  beforeEach(() => mockValues.clear());

  it("restores the same request per account until cleared", async () => {
    const attempt = { accountId: "alice", liveId: "live-1", coins: 50, note: "", idempotencyKey: "donation-key-1" };
    await savePendingLiveDonation(attempt);
    await expect(readPendingLiveDonation("alice")).resolves.toEqual(attempt);
    await expect(readPendingLiveDonation("bob")).resolves.toBeNull();
    await expect(clearPendingLiveDonation("alice", "different-key")).rejects.toThrow();
    await clearPendingLiveDonation("alice", attempt.idempotencyKey);
    await expect(readPendingLiveDonation("alice")).resolves.toBeNull();
  });

  it("rejects invalid saved requests", async () => {
    mockValues.set("nantty.pendingLiveDonation.v1.alice", JSON.stringify({ accountId: "alice", coins: -1 }));
    await expect(readPendingLiveDonation("alice")).rejects.toThrow();
  });
});
