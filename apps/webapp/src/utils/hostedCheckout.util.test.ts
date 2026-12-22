import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { readHostedCheckoutUrl } from "./hostedCheckout.util";

const origin = "https://nantty.com";

describe("readHostedCheckoutUrl", () => {
  it("prefers the provider-neutral checkoutUrl and allows configured provider origins", () => {
    assert.equal(readHostedCheckoutUrl({ checkoutUrl: "https://checkout.flutterwave.com/v3/hosted/pay/abc", authorizationUrl: "https://checkout-testing.flutterwave.com/x", reference: "r" }, origin), "https://checkout.flutterwave.com/v3/hosted/pay/abc");
    assert.equal(readHostedCheckoutUrl({ authorizationUrl: "https://checkout-testing.flutterwave.com/x", reference: "r" }, origin), "https://checkout-testing.flutterwave.com/x");
  });

  it("allows Bachs checkout in live and sandbox", () => {
    for (const originUrl of ["https://checkout.bachs.io", "https://sandbox-checkout.bachs.io"]) {
      const checkoutUrl = originUrl + "/session/example";
      assert.equal(readHostedCheckoutUrl({ checkoutUrl, reference: "r" }, origin), checkoutUrl);
    }
  });

  it("allows same-origin demo pages", () => {
    assert.equal(readHostedCheckoutUrl({ checkoutUrl: "/pay/demo?reference=r", reference: "r" }, origin), "/pay/demo?reference=r");
  });

  it("blocks other hosts, plain http, protocol-relative and script links", () => {
    for (const checkoutUrl of ["https://checkout.bachs.io:444/pay", "https://user@checkout.bachs.io/pay", "//checkout.bachs.io/pay", "https://evil.example/pay", "http://checkout.flutterwave.com/x", "//evil.example/pay", "javascript:alert(1)", "/\\evil.example/pay", "https://checkout.flutterwave.com.evil.example/x", ""]) {
      assert.equal(readHostedCheckoutUrl({ checkoutUrl, reference: "r" }, origin), null, checkoutUrl);
    }
  });
});
