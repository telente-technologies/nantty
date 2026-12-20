import type { AdAppInstall, SponsoredPlacement } from "@/types";

import { isHttpsUrl, resolveAdTapAction, selectAppDeepLink, selectAppStoreLink } from "../adDestination.util";

const app: AdAppInstall = {
  appName: "Nantty",
  iosStoreUrl: "https://apps.apple.com/ng/app/nantty/id1",
  androidStoreUrl: "https://play.google.com/store/apps/details?id=com.nantty",
  webFallbackUrl: "https://nantty.example/get",
  iosDeepLink: "nanttyapp://promo",
  androidDeepLink: "",
};
const base: SponsoredPlacement = { campaignId: "ad1", label: "Promoted", advertiserName: "Nantty" };

describe("platform link selection", () => {
  it("shows the iOS link to iOS, Android to Android, the web fallback elsewhere", () => {
    expect(selectAppStoreLink(app, "ios")).toBe(app.iosStoreUrl);
    expect(selectAppStoreLink(app, "android")).toBe(app.androidStoreUrl);
    expect(selectAppStoreLink(app, "web")).toBe(app.webFallbackUrl);
    expect(selectAppStoreLink({ ...app, iosStoreUrl: "" }, "ios")).toBe(app.webFallbackUrl);
    expect(selectAppStoreLink({ ...app, androidStoreUrl: "", webFallbackUrl: "" }, "android")).toBeNull();
  });
  it("only offers a deep link for the matching platform and never a web or script scheme", () => {
    expect(selectAppDeepLink(app, "ios")).toBe("nanttyapp://promo");
    expect(selectAppDeepLink(app, "android")).toBeNull();
    expect(selectAppDeepLink({ ...app, iosDeepLink: "javascript://x" }, "ios")).toBeNull();
    expect(selectAppDeepLink({ ...app, iosDeepLink: "https://evil.example" }, "ios")).toBeNull();
  });
});

describe("tap resolution", () => {
  it("installs go to the store for the platform with the deep link attached", () => {
    const sponsored = { ...base, adType: "app_install" as const, app, destination: { type: "app_store" as const } };
    expect(resolveAdTapAction(sponsored, { kind: "cta" }, "ios")).toEqual({ kind: "install", url: app.iosStoreUrl, deepLink: "nanttyapp://promo" });
    expect(resolveAdTapAction(sponsored, { kind: "cta" }, "android")).toEqual({ kind: "install", url: app.androidStoreUrl, deepLink: null });
  });
  it("promoted posts and internal destinations navigate in app", () => {
    expect(resolveAdTapAction({ ...base, adType: "promoted_post", destination: { type: "post", targetId: "p1" } }, { kind: "media" }, "ios")).toEqual({ kind: "internal", route: "PostDetail", params: { postId: "p1" } });
    expect(resolveAdTapAction({ ...base, destination: { type: "product", targetId: "prod" } }, { kind: "cta" }, "ios")).toEqual({ kind: "internal", route: "ProductDetail", params: { productId: "prod" } });
  });
  it("external links use the signed redirect and never a non-https target", () => {
    const redirect = "https://api.nantty.com/api/v1/ads/r/abc";
    expect(resolveAdTapAction({ ...base, destination: { type: "url", url: "https://shop.example" }, clickLinks: { cta: redirect } }, { kind: "cta" }, "ios")).toEqual({ kind: "external", url: redirect });
    expect(resolveAdTapAction({ ...base, destination: { type: "url", url: "javascript:alert(1)" } }, { kind: "cta" }, "ios")).toEqual({ kind: "none" });
    expect(resolveAdTapAction({ ...base, destination: { type: "url", url: "http://insecure.example" } }, { kind: "cta" }, "ios")).toEqual({ kind: "none" });
  });
  it("rejects malformed or credential-bearing HTTPS destinations and redirects", () => {
    for (const url of ["https://user@evil.example", "https://good.example\\@evil.example", "https:///evil.example", "https://:443", "https://good.example/\npath", "https://good.example:bad"]) {
      expect(isHttpsUrl(url)).toBe(false);
      expect(resolveAdTapAction({ ...base, destination: { type: "url", url } }, { kind: "cta" }, "ios")).toEqual({ kind: "none" });
    }
    expect(isHttpsUrl("https://shop.example/path?item=1")).toBe(true);
    expect(resolveAdTapAction({ ...base, destination: { type: "url", url: "https://shop.example" }, clickLinks: { cta: "https://user@evil.example" } }, { kind: "cta" }, "ios")).toEqual({ kind: "external", url: "https://shop.example" });
  });
  it("carousel cards resolve their own destination and signed link, and out-of-range cards do nothing", () => {
    const sponsored: SponsoredPlacement = {
      ...base,
      adType: "carousel",
      clickLinks: { cards: ["https://api.nantty.com/api/v1/ads/r/c0", "https://api.nantty.com/api/v1/ads/r/c1"] },
      cards: [
        { media: { kind: "image", url: "https://cdn.example/a.jpg" }, headline: "A", destination: { type: "url", url: "https://a.example" } },
        { media: { kind: "image", url: "https://cdn.example/b.jpg" }, headline: "B", destination: { type: "store", targetId: "s1" } },
      ],
    };
    expect(resolveAdTapAction(sponsored, { kind: "card", index: 0 }, "ios")).toEqual({ kind: "external", url: "https://api.nantty.com/api/v1/ads/r/c0" });
    expect(resolveAdTapAction(sponsored, { kind: "card", index: 1 }, "ios")).toEqual({ kind: "internal", route: "Store", params: { storeId: "s1" } });
    expect(resolveAdTapAction(sponsored, { kind: "card", index: 5 }, "ios")).toEqual({ kind: "none" });
  });
  it("legacy campaign links still resolve", () => {
    expect(resolveAdTapAction({ ...base, ctaUrl: "https://nantty.com/products/abc" }, { kind: "cta" }, "ios")).toEqual({ kind: "internal", route: "ProductDetail", params: { productId: "abc" } });
  });
});
