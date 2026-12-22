import assert from "node:assert/strict";
import test from "node:test";

import { parseCoinConversionIntent } from "./coinConversionIntent.util";

test("restores the exact conversion request and key", () => {
  const intent = { coins: 200, cashMinor: 200_000, key: "coin-conversion-12345678" };
  assert.deepEqual(parseCoinConversionIntent(JSON.stringify(intent)), intent);
  assert.equal(parseCoinConversionIntent(null), null);
});

test("rejects corrupt or unsafe saved conversions", () => {
  for (const value of ["", "null", "{}", '{"coins":0,"cashMinor":100,"key":"valid-key"}',
    '{"coins":2,"cashMinor":-1,"key":"valid-key"}', '{"coins":2,"cashMinor":100,"key":"bad"}']) {
    assert.throws(() => parseCoinConversionIntent(value));
  }
});

import { isConfirmableConversionQuote } from "./coinConversionIntent.util";

test("conversion confirmation requires matching amount, currency and minimum", () => {
  const money = { amountMinor: 100, currency: "NGN" };
  const quote = { coins: 2, cash: money, netPayable: money, minimumPayout: money };
  assert.equal(isConfirmableConversionQuote(2, quote), true);
  assert.equal(isConfirmableConversionQuote(3, quote), false);
  assert.equal(isConfirmableConversionQuote(2, { ...quote, netPayable: { ...money, currency: "USD" } }), false);
  assert.equal(isConfirmableConversionQuote(2, { ...quote, minimumPayout: { ...money, amountMinor: 101 } }), false);
  assert.equal(isConfirmableConversionQuote(2, { ...quote, cash: { ...money, amountMinor: NaN } }), false);
});
