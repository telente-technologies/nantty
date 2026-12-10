import { describe, expect, it } from "vitest";

import { resolveUpstreamRouteForRequest } from "../src/routes/upstream.routes.js";

const creatorId = "0192a4f0-0000-7000-8000-000000000001";

describe("creator money routes", () => {
  it("sends the creator program, subscriptions, tips and affiliates to go-money", () => {
    const signedIn: readonly [string, string][] = [
      ["GET", "/api/v1/creators/me"], ["GET", "/api/v1/creators/dashboard"], ["GET", "/api/v1/creators/earnings"], ["POST", "/api/v1/creators/earnings/convert"],
      ["GET", "/api/v1/creators/revenue-rules"], ["GET", "/api/v1/creators/affiliations"], ["POST", "/api/v1/creators/affiliations"], ["DELETE", "/api/v1/creators/affiliations/a1"],
      ["GET", "/api/v1/creators/me/affiliated-products"], ["GET", "/api/v1/creators/me/subscription-plans"], ["PATCH", "/api/v1/creators/me/subscription-plans/p1"],
      ["GET", "/api/v1/creators/me/subscribers"], [`POST`, `/api/v1/creators/${creatorId}/subscriptions`], ["GET", "/api/v1/creator-subscriptions"],
      ["POST", "/api/v1/creator-subscriptions/verify"], ["POST", "/api/v1/creator-subscriptions/s1/cancel"], ["GET", "/api/v1/subscriptions/s1"], ["POST", "/api/v1/tips"],
      ["GET", "/api/v1/seller/affiliates/overview"], ["PUT", "/api/v1/seller/affiliates/product-commissions/p1"], ["GET", "/api/v1/verification/plans"], ["GET", "/api/v1/verification/discounts"],
      ["POST", "/api/v1/verification/subscription/cancel"], [`POST`, `/api/v1/creators/${creatorId}/subscriptions/store`],
      ["POST", "/api/v1/creator-subscriptions/store-receipts"], ["GET", "/api/v1/creators/me/subscription-plans/price-tiers"],
      ["GET", "/api/v1/creators/brand-deals"], ["POST", "/api/v1/creators/brand-deals"], ["DELETE", "/api/v1/creators/brand-deals/d1"],
      ["GET", "/api/v1/creators/me/affiliate-catalog"], ["GET", "/api/v1/creators/me/affiliate-promotions"], ["GET", "/api/v1/creators/me/affiliate-earnings"],
      ["POST", "/api/v1/creators/me/affiliate-links"],
      ["GET", "/api/v1/creators/me/live-donations/live_1"],
    ];
    for (const [method, path] of signedIn) {
      expect(resolveUpstreamRouteForRequest(method, path), `${method} ${path}`).toMatchObject({ upstream: "money", authentication: "required" });
    }
  });

  it("passes signed app store notifications to go-money with the raw body", () => {
    for (const store of ["apple_iap", "google_play"]) {
      expect(resolveUpstreamRouteForRequest("POST", `/webhooks/store-notifications/${store}`)).toMatchObject({ upstream: "money", authentication: "optional", rawBodyPassthrough: true });
    }
  });

  it("lets anyone record an affiliate link click but never lists links anonymously", () => {
    expect(resolveUpstreamRouteForRequest("POST", "/api/v1/affiliate-links/l1/clicks")).toMatchObject({ upstream: "money", authentication: "optional" });
    expect(resolveUpstreamRouteForRequest("GET", "/api/v1/affiliate-links/l1/clicks")).toBeUndefined();
    expect(resolveUpstreamRouteForRequest("DELETE", "/api/v1/creators/me/affiliate-links")).toBeUndefined();
  });

  it("keeps public plans anonymous and leaves identity and live routes alone", () => {
    expect(resolveUpstreamRouteForRequest("GET", `/api/v1/creators/${creatorId}/subscription-plans`)).toMatchObject({ upstream: "money", authentication: "optional" });
    expect(resolveUpstreamRouteForRequest("GET", "/api/v1/creators/eligibility")).toMatchObject({ upstream: "identity" });
    expect(resolveUpstreamRouteForRequest("GET", "/api/v1/verification/me")).toMatchObject({ upstream: "identity" });
    expect(resolveUpstreamRouteForRequest("GET", "/api/v1/creators/me/analytics/gifts/streams/l1")).toBeUndefined();
  });
});
