const { test } = require("node:test");
const assert = require("node:assert/strict");
const { validateOrigins } = require("./public-origins.cjs");

test("portal builds require explicit secure origins", () => {
  const env = {
    NEXT_PUBLIC_SITE_URL: "https://developers.example.test",
    NEXT_PUBLIC_DOCS_SITE_URL: "https://docs.example.test",
    NEXT_PUBLIC_SANDBOX_PORTAL_URL: "https://sandbox.example.test",
    NEXT_PUBLIC_NANTTY_WEB_URL: "https://web.example.test",
  };
  assert.doesNotThrow(() => validateOrigins("developer", env));
  for (const value of [undefined, "http://example.test", "https://user@example.test", "https://example.test/path", "https://example.test/?query=1"]) {
    assert.throws(() => validateOrigins("developer", { ...env, NEXT_PUBLIC_SITE_URL: value }));
  }
  assert.throws(() => validateOrigins("sandbox", env));
  assert.doesNotThrow(() => validateOrigins("web", {}));
});
