export interface HostedCheckoutSession {
  readonly checkoutUrl?: string | null;
  readonly authorizationUrl?: string | null;
  readonly reference: string;
}

export type HostedCheckoutOutcome = "redirected" | "blocked";

export const hostedCheckoutOrigins: readonly string[] = [
  "https://checkout.bachs.io",
  "https://sandbox-checkout.bachs.io",
  "https://checkout.flutterwave.com",
  "https://checkout-testing.flutterwave.com",
];

export function readHostedCheckoutUrl(session: HostedCheckoutSession, origin: string): string | null {
  const raw = session.checkoutUrl || session.authorizationUrl || "";
  if (!raw || raw.startsWith("//")) return null;
  if (/[\\\u0000-\u001f\u007f]/.test(raw)) return null;
  if (raw.startsWith("/") && !raw.startsWith("//")) return raw;
  try {
    const url = new URL(raw, origin);
    if (url.username || url.password) return null;
    if (url.origin === origin) return url.toString();
    return hostedCheckoutOrigins.includes(url.origin) ? url.toString() : null;
  } catch {
    return null;
  }
}

export function openHostedCheckout(session: HostedCheckoutSession): HostedCheckoutOutcome {
  const url = readHostedCheckoutUrl(session, window.location.origin);
  if (!url) return "blocked";
  window.location.assign(url);
  return "redirected";
}
