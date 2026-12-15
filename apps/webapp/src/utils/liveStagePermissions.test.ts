import assert from "node:assert/strict";
import { it } from "node:test";

import config from "../../next.config";

it("grants capture only to the live document and leaves other permissions disabled", async () => {
  const routes = await config.headers!();
  const live = routes.find((route) => route.source === "/live/:liveId");
  assert.equal(live?.headers.find((header) => header.key === "Permissions-Policy")?.value, "camera=(self), microphone=(self), geolocation=(), payment=()");
  const baseline = routes.find((route) => route.source.includes("settings/verification|live/"));
  assert.equal(baseline?.headers.find((header) => header.key === "Permissions-Policy")?.value, "camera=(), microphone=(), geolocation=(), payment=()");
});
