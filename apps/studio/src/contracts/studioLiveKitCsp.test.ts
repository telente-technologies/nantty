import assert from "node:assert/strict";
import { test } from "node:test";

test("Studio CSP permits the configured public LiveKit WebSocket and HTTPS origins", async () => {
  const saved = { NODE_ENV: process.env.NODE_ENV, STUDIO_LIVEKIT_URL: process.env.STUDIO_LIVEKIT_URL };
  Object.assign(process.env, { NODE_ENV: "production", STUDIO_LIVEKIT_URL: "wss://media.staging.example.com:8443/rtc" });
  try {
    const { default: config } = await import("../../next.config");
    const headers = await config.headers!();
    const csp = headers[0]!.headers.find((header) => header.key === "Content-Security-Policy")!.value;
    const connect = csp.split("; ").find((directive) => directive.startsWith("connect-src "))!.split(" ");
    assert.ok(connect.includes("wss://media.staging.example.com:8443"));
    assert.ok(connect.includes("https://media.staging.example.com:8443"));
    assert.ok(!connect.includes("*"));
    assert.ok(!connect.some((source) => source.includes("localhost") || source.includes("/rtc")));
  } finally {
    for (const [key, value] of Object.entries(saved)) {
      if (value === undefined) delete process.env[key];
      else process.env[key] = value;
    }
  }
});
