import assert from "node:assert/strict";
import test from "node:test";

import { resolveClipStartId } from "./clipStartSelection.util";

test("a hidden or unavailable starting clip falls back to normal playback", () => {
  assert.equal(resolveClipStartId([{ id: "next" }], "hidden"), null);
  assert.equal(resolveClipStartId([], "pending"), null);
});

test("a requested clip becomes active only when it is present", () => {
  assert.equal(resolveClipStartId([{ id: "first" }, { id: "requested" }], "requested"), "requested");
  assert.equal(resolveClipStartId([{ id: "first" }], null), null);
});
