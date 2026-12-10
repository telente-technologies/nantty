import { describe, expect, it } from "vitest";

import { resolveUpstreamRouteForRequest } from "../src/routes/upstream.routes.js";

describe("retired live-gifting routes", () => {
  it.each([
    ["GET", "/api/v1/battles/battle_1"],
    ["POST", "/api/v1/battles/battle_1/coins"],
    ["GET", "/api/v1/gifts"],
    ["POST", "/api/v1/live/gifts"],
    ["POST", "/api/v1/spaces/space_1/gifts"],
    ["GET", "/api/v1/creators/me/analytics/gifts/streams/live_1"],
  ])("does not route %s %s", (method, path) => {
    expect(resolveUpstreamRouteForRequest(method, path)).toBeUndefined();
  });
});
