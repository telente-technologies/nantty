import assert from "node:assert/strict";
import test from "node:test";
import { parseLiveDonationIntent } from "./liveDonationIntent.util";

test("restores only valid donation requests", () => {
  assert.deepEqual(parseLiveDonationIntent('{"coins":50,"key":"coin-donation_12345678"}'), { coins: 50, key: "coin-donation_12345678" });
  assert.equal(parseLiveDonationIntent(null), null);
  for (const value of [ "broken", "{}", '{"coins":-1,"key":"coin-donation_12345678"}', '{"coins":50,"key":"bad"}']) {
    assert.throws(() => parseLiveDonationIntent(value));
  }
});
