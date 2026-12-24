import { liveKitConnectOrigins } from "./liveKitCsp.util";
import assert from "node:assert/strict";
import { test } from "node:test";

test("Studio CSP permits the configured public LiveKit WebSocket and HTTPS origins", async () => {
  const environmentKeys = ["NODE_ENV", "STUDIO_LIVEKIT_URL", "STUDIO_API_URL", "STUDIO_REALTIME_URL", "STUDIO_WHIP_CONNECT_ORIGINS"] as const;
  const saved = Object.fromEntries(environmentKeys.map((key) => [key, process.env[key]]));
  Object.assign(process.env, {
    NODE_ENV: "production",
    STUDIO_LIVEKIT_URL: "wss://media.staging.example.com:8443/rtc",
    STUDIO_API_URL: "",
    STUDIO_REALTIME_URL: "",
    STUDIO_WHIP_CONNECT_ORIGINS: "",
  });
  try {
    const { default: config } = await import("../../next.config");
    const headers = await config.headers!();
    const csp = headers[0]!.headers.find((header) => header.key === "Content-Security-Policy")!.value;
    const connectDirective = csp.split("; ").find((directive) => directive.startsWith("connect-src "))!;
    const connectSources = connectDirective.slice("connect-src ".length).split(" ");
    assert.deepEqual(connectSources, [
      "'self'",
      "https://cdn.jsdelivr.net",
      "https://storage.googleapis.com",
      "wss://media.staging.example.com:8443",
      "https://media.staging.example.com:8443",
    ]);
  } finally {
    for (const [key, value] of Object.entries(saved)) {
      if (value === undefined) delete process.env[key];
      else process.env[key] = value;
    }
  }
});

test("LiveKit CSP origins reject non-WebSocket protocols and credentials", () => {
  assert.deepEqual(liveKitConnectOrigins("ws://localhost:7880/path", true), ["ws://localhost:7880", "http://localhost:7880"]);
  assert.deepEqual(liveKitConnectOrigins("wss://media.staging.example.com:8443/rtc", false), ["wss://media.staging.example.com:8443", "https://media.staging.example.com:8443"]);
  assert.deepEqual(liveKitConnectOrigins("ws://media.example.com", false), []);
  assert.deepEqual(liveKitConnectOrigins("http://media.example.com", true), []);
  assert.deepEqual(liveKitConnectOrigins("wss://user:secret@media.example.com", false), []);
  assert.deepEqual(liveKitConnectOrigins("not a URL", false), []);
});
