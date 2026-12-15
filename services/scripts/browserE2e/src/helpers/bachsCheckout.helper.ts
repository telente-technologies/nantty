import type { Page, Route } from "@playwright/test";

import { payCardCheckout } from "../../../apiSmoke/src/fakeBachs.util.js";
import { fakeBachsUrl } from "../environment.js";

const sandboxCheckoutOrigin = "https://sandbox-checkout.bachs.io";

export interface FakeBachsCheckoutHandle {
  readonly references: string[];
}

async function referenceForCheckout(checkoutId: string): Promise<string> {
  const response = await fetch(`${fakeBachsUrl}/__smoke/checkouts/${encodeURIComponent(checkoutId)}`);
  if (response.status !== 200) throw new Error(`fake Bachs checkout ${checkoutId} ${response.status}`);
  return ((await response.json()) as { reference: string }).reference;
}

export async function routeBachsCheckoutToFake(page: Page, returnPath: string, outcome: "successful" | "abandoned" = "successful"): Promise<FakeBachsCheckoutHandle> {
  const handle: FakeBachsCheckoutHandle = { references: [] };
  await page.route(`${sandboxCheckoutOrigin}/**`, async (route: Route) => {
    const checkoutId = decodeURIComponent(new URL(route.request().url()).pathname.split("/").filter(Boolean).at(-1) ?? "");
    const reference = await referenceForCheckout(checkoutId);
    handle.references.push(reference);
    if (outcome === "successful") await payCardCheckout(reference);
    const origin = new URL(page.url()).origin;
    const separator = returnPath.includes("?") ? "&" : "?";
    const query = outcome === "successful" ? `reference=${encodeURIComponent(reference)}&checkout_id=${encodeURIComponent(checkoutId)}` : `reference=${encodeURIComponent(reference)}&status=cancelled`;
    await route.fulfill({ status: 302, headers: { location: `${origin}${returnPath}${separator}${query}` } });
  });
  return handle;
}
