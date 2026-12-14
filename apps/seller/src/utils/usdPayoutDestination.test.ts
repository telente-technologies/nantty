import assert from "node:assert/strict";
import { test } from "node:test";

import { createUsdPayoutDestinationLink, refreshUsdPayoutDestination } from "../services/usdPayoutDestination.service";

test("seller destination enrollment uses step-up, validates the link, and refreshes approval", async () => {
  const requests: { path: string; options: { method: "POST"; headers?: Record<string, string> } }[] = [];
  let link = "https://connect.bachs.io/setup";
  const send = async <Payload>(path: string, options: { method: "POST"; headers?: Record<string, string> }): Promise<Payload> => {
    requests.push({ path, options });
    const body = path.endsWith("/refresh")
      ? { currency: "USD", status: "approved", accountLast4: "1234" }
      : { url: link };
    return body as Payload;
  };
  const url = await createUsdPayoutDestinationLink(send, (action) => action("single-use-proof"));
  assert.equal(url, "https://connect.bachs.io/setup");
  assert.equal(requests[0]?.path, "/payments/payout-onboarding/me/payout-destination-link");
  assert.equal(requests[0]?.options.headers?.["X-Step-Up-Token"], "single-use-proof");
  assert.deepEqual(await refreshUsdPayoutDestination(send), { currency: "USD", status: "approved", accountLast4: "1234" });
  assert.equal(requests[1]?.path, "/payments/payout-onboarding/me/payout-destinations/refresh");
  link = "https://bachs.io.attacker.example/";
  await assert.rejects(createUsdPayoutDestinationLink(send, (action) => action("another-proof")), /secure bank setup link is invalid/);
});
