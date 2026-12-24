"use strict";

const { test } = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const dockerfile = fs.readFileSync(__dirname + "/Dockerfile", "utf8");

test("build accepts public origins used by generated security headers", () => {
  for (const key of ["NEXT_PUBLIC_API_URL", "NEXT_PUBLIC_WEBAPP_URL", "NEXT_PUBLIC_DEVELOPER_PORTAL_URL", "STUDIO_API_URL", "STUDIO_LIVEKIT_URL", "STUDIO_REALTIME_URL", "STUDIO_WHIP_CONNECT_ORIGINS"]) {
    assert.match(dockerfile, new RegExp("^ARG " + key + "$", "m"));
  }
});

test("runtime credentials are never Docker build arguments", () => {
  assert.doesNotMatch(dockerfile, /^ARG .*?(?:SECRET|TOKEN|PASSWORD)/mi);
});
