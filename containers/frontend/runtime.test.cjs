"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const path = require("node:path");
const { apps, serverPath, healthPath } = require("./runtime.cjs");

test("supported apps resolve inside the standalone tree", () => {
  assert.equal(new Set(apps).size, 8);
  for (const app of apps) {
    assert.equal(serverPath(app), path.join(__dirname, "apps", app, "server.js"));
    assert.equal(healthPath(app), ["admin", "webapp"].includes(app) ? "/login" : "/");
  }
});

test("rejects missing and untrusted app names", () => {
  for (const app of [undefined, "", "../other", "/tmp/server", "web;echo bad", "__proto__"]) {
    assert.throws(() => serverPath(app), /Invalid frontend application/);
    assert.throws(() => healthPath(app), /Invalid frontend application/);
  }
});
