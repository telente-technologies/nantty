import { resolve } from "node:path";
import type { NextConfig } from "next";

const isDevelopmentBuild = process.env.NODE_ENV === "development";
const isCloudflareStaticExport = process.env.NANTTY_CLOUDFLARE_STATIC_EXPORT === "1";

function readApiOriginForConnectSource(): string {
  const configuredApiUrl = process.env.NEXT_PUBLIC_API_URL ?? (isDevelopmentBuild ? "http://localhost:3000" : "");
  try {
    return configuredApiUrl ? new URL(configuredApiUrl).origin : "";
  } catch {
    return "";
  }
}

function buildContentSecurityPolicyHeaderValue(): string {
  const directives: Record<string, string[]> = {
    "default-src": ["'self'"],
    "script-src": ["'self'", "'unsafe-inline'", ...(isDevelopmentBuild ? ["'unsafe-eval'"] : [])],
    "style-src": ["'self'", "'unsafe-inline'"],
    "img-src": ["'self'", "data:", "blob:"],
    "font-src": ["'self'"],
    "connect-src": ["'self'", readApiOriginForConnectSource(), ...(isDevelopmentBuild ? ["ws:"] : [])].filter(Boolean),
    "media-src": ["'self'"],
    "object-src": ["'none'"],
    "base-uri": ["'self'"],
    "form-action": ["'self'"],
    "frame-ancestors": ["'none'"],
    "manifest-src": ["'self'"],
    "worker-src": ["'self'", "blob:"],
  };
  return Object.entries(directives)
    .map(([directiveName, sources]) => `${directiveName} ${sources.join(" ")}`)
    .join("; ");
}

const securityHeaders = [
  { key: "Content-Security-Policy", value: buildContentSecurityPolicyHeaderValue() },
  { key: "Strict-Transport-Security", value: "max-age=63072000; includeSubDomains; preload" },
  { key: "X-Content-Type-Options", value: "nosniff" },
  { key: "X-Frame-Options", value: "DENY" },
  { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
  { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=(), payment=()" },
];

const nextConfig: NextConfig = {
  ...(process.env.NANTTY_NEXT_STANDALONE === "1" && process.env.NANTTY_CLOUDFLARE_STATIC_EXPORT !== "1" && process.env.NANTTY_CLOUDFLARE_PRELAUNCH !== "1"
    ? { output: "standalone" as const, outputFileTracingRoot: resolve(process.cwd(), "../..") }
    : {}),
  ...(isCloudflareStaticExport ? { output: "export" as const } : {}),
  experimental: { authInterrupts: true },
  reactStrictMode: true,
  poweredByHeader: false,
  transpilePackages: ["@nantty/web-kit"],
  images: {
    formats: ["image/avif", "image/webp"],
    ...(isCloudflareStaticExport ? { unoptimized: true } : {}),
  },
  ...(isCloudflareStaticExport
    ? {
        turbopack: {
          // The locale API client must not enter a static prelaunch bundle.
          // Alias only this build; normal server-rendered builds keep the real
          // API-backed service.
          resolveAlias: {
            "@/lib/visitorLocale.service": "./src/lib/visitorLocale.static.service.ts",
            "@/components/errors/errorExperience.provider": "./src/components/errors/errorExperience.static.provider.tsx",
          },
        },
      }
    : {}),
  // Static hosts cannot apply Next's runtime headers(); the Cloudflare artifact
  // includes an explicit static-host header file instead.
  ...(!isCloudflareStaticExport
    ? {
        async headers() {
          return [{ source: "/:path*", headers: securityHeaders }];
        },
      }
    : {}),
};

export default nextConfig;
