import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { readHostedCheckoutUrl } from "./hostedCheckout.util";

const origin = "https://nantty.com";

describe("readHostedCheckoutUrl", () => {
  it("prefers the provider-neutral checkoutUrl and allows only the payment providers' hosts", () => {
    assert.equal(readHostedCheckoutUrl({ checkoutUrl: "https://sandbox-checkout.bachs.io/c/abc", authorizationUrl: "https://sandbox-checkout.bachs.io/c/x", reference: "r" }, origin), "https://sandbox-checkout.bachs.io/c/abc");
    assert.equal(readHostedCheckoutUrl({ authorizationUrl: "https://sandbox-checkout.bachs.io/c/x", reference: "r" }, origin), "https://sandbox-checkout.bachs.io/c/x");
  });

  it("allows the documented Bachs hosted checkout hosts", () => {
    assert.equal(readHostedCheckoutUrl({ checkoutUrl: "https://checkout.bachs.io/c/V8xQ2mZpLj9RfTa", reference: "r" }, origin), "https://checkout.bachs.io/c/V8xQ2mZpLj9RfTa");
    assert.equal(readHostedCheckoutUrl({ checkoutUrl: "https://sandbox-checkout.bachs.io/c/SfxP7y-gSkzJsZs", reference: "r" }, origin), "https://sandbox-checkout.bachs.io/c/SfxP7y-gSkzJsZs");
    for (const checkoutUrl of ["http://checkout.bachs.io/c/x", "https://bachs.io/c/x", "https://checkout.bachs.io.evil.example/c/x", "https://evil.checkout.bachs.io/c/x"]) {
      assert.equal(readHostedCheckoutUrl({ checkoutUrl, reference: "r" }, origin), null, checkoutUrl);
    }
  });

  it("allows same-origin demo pages", () => {
    assert.equal(readHostedCheckoutUrl({ checkoutUrl: "/pay/demo?reference=r", reference: "r" }, origin), "/pay/demo?reference=r");
  });

  it("blocks other hosts, plain http, protocol-relative and script links", () => {
    for (const checkoutUrl of ["https://evil.example/pay", "http://checkout.bachs.io/x", "//evil.example/pay", "javascript:alert(1)", "https://checkout.bachs.io.evil.example/x", ""]) {
      assert.equal(readHostedCheckoutUrl({ checkoutUrl, reference: "r" }, origin), null, checkoutUrl);
    }
  });
});
