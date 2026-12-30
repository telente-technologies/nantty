import { describe, expect, it } from "@jest/globals";

import { ApiError } from "@/errors/api.error";

import { coinsMocks } from "./coins.mock";

const transferRoute = coinsMocks.find((route) => route.method === "POST" && route.path === "/api/v1/coins/transfers");
const callTransfer = (body: unknown) => {
  if (!transferRoute) throw new Error("Coin transfer mock is missing");
  return transferRoute.handler({ params: {}, query: new URLSearchParams(), body });
};

const captureError = (operation: () => unknown): ApiError => {
  try {
    operation();
  } catch (error) {
    if (error instanceof ApiError) return error;
    throw error;
  }
  throw new Error("Expected transfer mock to reject the request");
};

describe("coin transfer mocks", () => {
  it("rejects missing and malformed reviewed fees as validation errors", () => {
    for (const body of [
      { recipientUserId: "00000000-0000-4000-8000-000000000001", coins: 10 },
      { recipientUserId: "00000000-0000-4000-8000-000000000001", coins: 10, expectedFeeBasisPoints: 200.5 },
      { recipientUserId: "00000000-0000-4000-8000-000000000001", coins: 10, expectedFeeBasisPoints: 10_000 },
    ]) {
      expect(captureError(() => callTransfer(body)).status).toBe(400);
    }
  });

  it("rejects a valid but stale reviewed fee with the conflict contract", () => {
    const error = captureError(() => callTransfer({ recipientUserId: "00000000-0000-4000-8000-000000000001", coins: 10, expectedFeeBasisPoints: 2_500 }));
    expect(error.status).toBe(409);
    expect(error.code).toBe("COIN_TRANSFER_FEE_CHANGED");
  });
});
