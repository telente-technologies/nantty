import { resolve } from "node:path";
import type { NextConfig } from "next";

const securityHeaders = [
  { key: "Strict-Transport-Security", value: "max-age=63072000; includeSubDomains; preload" },
  { key: "X-Content-Type-Options", value: "nosniff" },
  { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
  { key: "X-Frame-Options", value: "DENY" },
  { key: "Cross-Origin-Opener-Policy", value: "same-origin" },
  { key: "Cross-Origin-Resource-Policy", value: "same-origin" },
  { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=(), payment=()" },
];

const apiHeaders = [
  { key: "Cache-Control", value: "no-store" },
  { key: "Content-Security-Policy", value: "default-src 'none'; frame-ancestors 'none'" },
];

const config: NextConfig = {
  ...(process.env.NANTTY_NEXT_STANDALONE === "1" && process.env.NANTTY_CLOUDFLARE_STATIC_EXPORT !== "1" && process.env.NANTTY_CLOUDFLARE_PRELAUNCH !== "1"
    ? { output: "standalone" as const, outputFileTracingRoot: resolve(process.cwd(), "../..") }
    : {}),
  reactStrictMode: true,
  poweredByHeader: false,
  transpilePackages: ["@nantty/web-kit"],
  async headers() {
    return [
      { source: "/:path*", headers: securityHeaders },
      { source: "/api/:path*", headers: apiHeaders },
    ];
  },
};

export default config;
