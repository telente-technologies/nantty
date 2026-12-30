"use strict";

const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const assert = require("node:assert/strict");
const { createRequire } = require("node:module");

const store = path.resolve("node_modules/.pnpm");
const consumers = fs.readdirSync(store)
  .map(entry => path.join(store, entry, "node_modules/simple-plist/package.json"))
  .filter(file => fs.existsSync(file));
assert.ok(consumers.length, "Expected simple-plist in the installed dependency graph");

for (const manifest of consumers) {
  const load = createRequire(manifest);
  const plist = load("plist");
  const consumer = load("./");
  const value = { name: "Nantty", enabled: true, count: 3 };
  assert.deepEqual(plist.parse(plist.build(value)), value);
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "plist-compat-"));
  try {
    const file = path.join(dir, "Info.plist");
    consumer.writeFileSync(file, value);
    assert.deepEqual(consumer.readFileSync(file), value);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}
