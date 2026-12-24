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
