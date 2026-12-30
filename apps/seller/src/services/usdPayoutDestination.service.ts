import type { PayoutDocumentLink } from "@/types/payoutOnboarding.type";

export type UsdPayoutDestinationStatus = { readonly currency: string; readonly status: string; readonly accountLast4?: string };
type Send = <Payload>(path: string, options: { method: "POST"; headers?: Record<string, string> }) => Promise<Payload>;

export function refreshUsdPayoutDestination(send: Send) {
  return send<UsdPayoutDestinationStatus>("/payments/payout-onboarding/me/payout-destinations/refresh", { method: "POST" });
}

export async function createUsdPayoutDestinationLink(send: Send, withStepUp: <Result>(action: (token: string) => Promise<Result>) => Promise<Result>) {
  const link = await withStepUp((token) => send<PayoutDocumentLink>("/payments/payout-onboarding/me/payout-destination-link", { method: "POST", headers: { "X-Step-Up-Token": token } }));
  const parsed = new URL(link.url);
  if (parsed.protocol !== "https:" || parsed.username || parsed.password || !(parsed.hostname === "bachs.io" || parsed.hostname.endsWith(".bachs.io"))) throw new Error("The secure bank setup link is invalid.");
  return parsed.href;
}
