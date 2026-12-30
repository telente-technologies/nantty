import { beforeEach, describe, expect, it, jest } from "@jest/globals";

jest.mock("@/utils/secureStorage.util", () => ({
  secureStorage: { get: jest.fn(), set: jest.fn(), remove: jest.fn() },
}));
jest.mock("@/services/core/apiClient.service", () => ({
  generateIdempotencyKey: () => "idem_test12345678",
}));

import { secureStorage } from "@/utils/secureStorage.util";
import { beginCoinConversion, clearSettledCoinConversion, matchesConversionReceipt, readPendingCoinConversion } from "./pendingCoinConversion.service";

const get = jest.mocked(secureStorage.get);
const set = jest.mocked(secureStorage.set);
const remove = jest.mocked(secureStorage.remove);
const attempt = {
  accountId: "account-a", idempotencyKey: "idem_test12345678",
  coins: 180, cashMinor: 180000, currency: "NGN" as const,
};

describe("conversion recovery", () => {
  beforeEach(() => {
    jest.resetAllMocks();
    get.mockResolvedValue(null);
  });

  it("persists before submission and restores the same key after restart", async () => {
    await expect(beginCoinConversion("account-a", 180, 180000, "NGN")).resolves.toEqual(attempt);
    expect(set).toHaveBeenCalledTimes(1);
    get.mockResolvedValue(JSON.stringify(attempt));
    await expect(readPendingCoinConversion("account-a")).resolves.toEqual(attempt);
    await expect(beginCoinConversion("account-a", 180, 180000, "NGN")).resolves.toEqual(attempt);
    expect(set).toHaveBeenCalledTimes(1);
  });

  it("blocks replacement of an unresolved operation", async () => {
    get.mockResolvedValue(JSON.stringify(attempt));
    await expect(beginCoinConversion("account-a", 181, 181000, "NGN")).rejects.toThrow("Resolve");
    expect(set).not.toHaveBeenCalled();
    expect(remove).not.toHaveBeenCalled();
  });

  it("fails closed for another account, corrupt storage and storage failures", async () => {
    get.mockResolvedValueOnce(JSON.stringify(attempt));
    await expect(readPendingCoinConversion("account-b")).rejects.toThrow("invalid");
    get.mockResolvedValueOnce("{");
    await expect(beginCoinConversion("account-a", 180, 180000, "NGN")).rejects.toThrow();
    get.mockRejectedValueOnce(new Error("locked"));
    await expect(beginCoinConversion("account-a", 180, 180000, "NGN")).rejects.toThrow("locked");
    expect(set).not.toHaveBeenCalled();
  });

  it("serializes concurrent starts and never removes a different intent", async () => {
    get.mockResolvedValue(JSON.stringify(attempt));
    const results = await Promise.all([
      beginCoinConversion("account-a", 180, 180000, "NGN"),
      beginCoinConversion("account-a", 180, 180000, "NGN"),
    ]);
    expect(results[0]).toEqual(results[1]);
    await expect(clearSettledCoinConversion({ ...attempt, idempotencyKey: "other_key123" })).rejects.toThrow("changed");
    expect(remove).not.toHaveBeenCalled();
    await clearSettledCoinConversion(attempt);
    expect(remove).toHaveBeenCalledTimes(1);
  });

  it("requires an exact receipt amount, currency and coin count", () => {
    expect(matchesConversionReceipt(attempt, { coins: 180, cash: { amountMinor: 180000, currency: "NGN" } })).toBe(true);
    expect(matchesConversionReceipt(attempt, { coins: 180, cash: { amountMinor: 180000, currency: "USD" } })).toBe(false);
    expect(matchesConversionReceipt(attempt, { coins: 181, cash: { amountMinor: 180000, currency: "NGN" } })).toBe(false);
    expect(matchesConversionReceipt(attempt, { coins: 180, cash: { amountMinor: 179000, currency: "NGN" } })).toBe(false);
  });
});
