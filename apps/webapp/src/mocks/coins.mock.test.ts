import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { ApiError } from "@/errors/api.error";

import { coinsMocks } from "./coins.mock";

const transferRoute = coinsMocks.find((route) => route.method === "POST" && route.path === "/api/v1/coins/transfers");
const callTransfer = (body: unknown) => {
  assert.ok(transferRoute);
  return transferRoute.handler({ params: {}, query: new URLSearchParams(), body });
};

describe("coin transfer mocks", () => {
  it("rejects missing and malformed reviewed fees as validation errors", () => {
    for (const body of [
      { recipientUserId: "00000000-0000-4000-8000-000000000001", coins: 10 },
      { recipientUserId: "00000000-0000-4000-8000-000000000001", coins: 10, expectedFeeBasisPoints: 200.5 },
      { recipientUserId: "00000000-0000-4000-8000-000000000001", coins: 10, expectedFeeBasisPoints: 10_000 },
    ]) {
      assert.throws(() => callTransfer(body), (error: unknown) => error instanceof ApiError && error.status === 400);
    }
  });

  it("rejects a valid but stale reviewed fee with the conflict contract", () => {
    assert.throws(() => callTransfer({ recipientUserId: "00000000-0000-4000-8000-000000000001", coins: 10, expectedFeeBasisPoints: 2_500 }),
      (error: unknown) => error instanceof ApiError && error.status === 409 && error.code === "COIN_TRANSFER_FEE_CHANGED");
  });
});
