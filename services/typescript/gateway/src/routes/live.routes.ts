import type { UpstreamRoute } from "./upstream.routes.js";

export const liveRoutes: readonly UpstreamRoute[] = [
  { pathPrefix: "/api/v1/spaces", upstream: "live", authentication: "optional", methods: ["GET"], exactPathOnly: true },
  { pathPrefix: "/api/v1/spaces/*", upstream: "live", authentication: "optional", methods: ["GET"], exactPathOnly: true },
  { pathPrefix: "/api/v1/spaces", upstream: "live", authentication: "required" },
  { pathPrefix: "/api/v1/lives/suggested", upstream: "live", authentication: "required" },
  { pathPrefix: "/api/v1/lives", upstream: "live", authentication: "optional", methods: ["GET"], exactPathOnly: true },
  { pathPrefix: "/api/v1/lives/*/analytics", upstream: "live", authentication: "required", methods: ["GET"], exactPathOnly: true },
  { pathPrefix: "/api/v1/lives/*", upstream: "live", authentication: "optional", methods: ["GET"], exactPathOnly: true },
  { pathPrefix: "/api/v1/lives", upstream: "live", authentication: "required" },
  { pathPrefix: "/api/v1/overlay-scenes/", upstream: "live", authentication: "optional", methods: ["GET"] },
];
