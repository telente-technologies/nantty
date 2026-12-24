import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { isLiveHost } from "@/utils/liveHostAccess.util";

describe("live host access", () => {
  it("requires a known matching host and signed-in viewer", () => {
    assert.equal(isLiveHost("host", "host"), true);
    assert.equal(isLiveHost("viewer", "host"), false);
    assert.equal(isLiveHost("viewer", null), false);
    assert.equal(isLiveHost(null, null), false);
    assert.equal(isLiveHost("", ""), false);
  });
});
