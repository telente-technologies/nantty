import { describe, expect, it } from "vitest";
import { clearPendingLiveDonation, readPendingLiveDonation, savePendingLiveDonation } from "./pendingLiveDonation.util";

function storage() {
  const values = new Map<string, string>();
  return { getItem: (key: string) => values.get(key) ?? null, setItem: (key: string, value: string) => { values.set(key, value); }, removeItem: (key: string) => { values.delete(key); } };
}

describe("pending live donations", () => {
  it("retains the same request for a retry and isolates accounts and lives", () => {
    const session = storage();
    const attempt = { coins: 50, idempotencyKey: "donation-key-1" };
    savePendingLiveDonation(session, "alice", "live-1", attempt);
    expect(readPendingLiveDonation(session, "alice", "live-1")).toEqual(attempt);
    expect(readPendingLiveDonation(session, "bob", "live-1")).toBeNull();
    expect(readPendingLiveDonation(session, "alice", "live-2")).toBeNull();
    clearPendingLiveDonation(session, "alice", "live-1");
    expect(readPendingLiveDonation(session, "alice", "live-1")).toBeNull();
  });

  it("rejects invalid stored requests", () => {
    const session = storage();
    savePendingLiveDonation(session, "alice", "live-1", { coins: -1, idempotencyKey: "donation-key-1" });
    expect(() => readPendingLiveDonation(session, "alice", "live-1")).toThrow();
  });
});
