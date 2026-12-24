import assert from "node:assert/strict";
import { it } from "node:test";
import { createLivePresence } from "./livePresence.util";

it("does not leave during a strict-mode remount and leaves stage before live", async () => {
  const calls: string[] = [];
  const presence = createLivePresence({
    join: async () => { calls.push("join"); },
    leaveStage: async () => { calls.push("stage"); },
    leaveLive: async () => { calls.push("live"); },
  });
  const first = presence.acquire("live:user", "live");
  first(true);
  const second = presence.acquire("live:user", "live");
  await new Promise((resolve) => setImmediate(resolve));
  assert.deepEqual(calls, ["join", "join"]);
  second(true);
  await new Promise((resolve) => setImmediate(resolve));
  assert.deepEqual(calls, ["join", "join", "stage", "live"]);
});

it("leaves only live for a viewer, even if stage teardown fails", async () => {
  const calls: string[] = [];
  const presence = createLivePresence({
    join: async () => { calls.push("join"); },
    leaveStage: async () => { calls.push("stage"); throw new Error("gone"); },
    leaveLive: async () => { calls.push("live"); },
  });
  const viewer = presence.acquire("one:user", "one");
  viewer(false);
  const guest = presence.acquire("two:user", "two");
  guest(true);
  await new Promise((resolve) => setImmediate(resolve));
  assert.deepEqual(calls.filter((call) => call === "stage"), ["stage"]);
  assert.equal(calls.filter((call) => call === "live").length, 2);
});
