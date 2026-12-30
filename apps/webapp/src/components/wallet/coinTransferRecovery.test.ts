import assert from "node:assert/strict";
import { it } from "node:test";

import { isTransferAccessFailure } from "./coinTransferRecovery";

it("preserves transfer intent when access or routing fails", () => {
  for (const status of [401, 403, 404]) assert.equal(isTransferAccessFailure({ status }), true);
  assert.equal(isTransferAccessFailure({ status: 402 }), false);
  assert.equal(isTransferAccessFailure(null), false);
});
