---
agent:
  instructions: Use this search API to find relevant content across this site with keywords or natural-language queries, instead of crawling individual pages. Results are returned in Markdown.
  endpoint: https://docs.bachs.io/.well-known/search?q={query}
  method: GET
  documentation: https://developers.cloudflare.com/ai-search/how-to/search-for-agents/
---

> ## Documentation Index
> Fetch the complete documentation index at: https://docs.bachs.io/llms.txt
> Use this file to discover all available pages before exploring further.

> ## Agent Instructions
> Money is always a decimal string at the currency's precision (for example "29.00"), paired with an ISO 4217 currency field. Never use minor units.
> Build against the sandbox first: base URL https://sandbox-api.bachs.io with sk_sandbox_ keys. Production is https://api.bachs.io with sk_live_ keys; going live is a key swap.
> Treat webhooks (for example collection.succeeded) as the source of truth for fulfilment, never client-side events or redirects.
> Subscriptions are created by completing a checkout for a recurring product. There is no direct create-subscription endpoint.
> IDs carry resource prefixes (cust_, prod_, sub_, chk_, inv_, ref_) and timestamps are ISO 8601 UTC.

# Try SnapKit, the live demo

> A fully working storefront on the Bachs sandbox: one-time payments, subscriptions, free trials, pay-what-you-want, and the overlay checkout, all clickable.

[SnapKit](https://snapkit.bachs.io) is a fictional screenshot API built by Bachs to show the whole payment stack working end to end. Every button on its pricing page opens a real Bachs checkout through the [overlay SDK](https://docs.bachs.io/guides/checkout/overlay-checkout.md), against the sandbox, with test cards. Nothing is mocked: sessions are minted by the real API, webhooks fire, subscriptions renew.

No account needed. Pay with the test card shown on the checkout.

[Open the live demo →](https://snapkit.bachs.io)

![The SnapKit storefront: a fictional screenshot API whose every button opens a real Bachs checkout](https://mintcdn.com/bachs/nYYqfllfeaRuQiSg/images/product/demo-storefront.webp?fit=max\&auto=format\&n=nYYqfllfeaRuQiSg\&q=85\&s=4789dc374125fbf8d6459d9e4c4305ea)

## What you can test

Each pricing button demonstrates a different billing model, and each maps to a guide you can build from.

| On the demo | What it demonstrates | Build it yourself |
| - | - | - |
| Starter pack, 1 to 20 | A one-time product bought with `quantity` | [Accept a payment](https://docs.bachs.io/guides/checkout/checkout-sessions.md) |
| Growth pack | The simplest flow: one product, one payment | [Accept a payment](https://docs.bachs.io/guides/checkout/checkout-sessions.md) |
| Pro Unlimited, monthly or annual | A subscription with a 14-day free trial: card saved now, first charge at trial end | [Free trials](https://docs.bachs.io/guides/subscriptions/trials.md) |
| Tip jar | A pay-what-you-want product: the customer picks the amount at checkout | [Create and manage products](https://docs.bachs.io/guides/products/overview.md) |

Two switches change how the buttons behave:

* **Monthly / Annual** swaps which Pro product the button sells, since a billing interval is fixed per product.
* **Overlay / Hosted page** opens the same checkout session in the on-page overlay or as a full-page redirect, so you can compare both integrations on identical sessions.

![The pricing section with the Monthly/Annual and Overlay/Hosted page toggles, three plans, and the one-time credit pack](https://mintcdn.com/bachs/nYYqfllfeaRuQiSg/images/product/demo-pricing.webp?fit=max\&auto=format\&n=nYYqfllfeaRuQiSg\&q=85\&s=107b79e315acb99ce58a353033a32e99)

## How a purchase flows

**1. Check out as yourself, or as a guest**

Your first buy click asks for an email and optional name. Use your real inbox and the checkout greets you, the customer record is yours, and receipts land in your mail. Continue as guest and everything runs under a shared demo customer instead.

![The check out as yourself dialog asking for an email and optional name, with a continue as guest option](https://mintcdn.com/bachs/nYYqfllfeaRuQiSg/images/product/demo-identity.webp?fit=max\&auto=format\&n=nYYqfllfeaRuQiSg\&q=85\&s=a32c5728964354f126463562405b6bde)

**2. Pay with a test card**

The sandbox checkout shows a test-card panel with success and failure cards, so you can simulate any outcome. Use the toggle to open it in the overlay or as the hosted page, whichever you want to feel.

**3. Bachs finishes the job**

The payment settles, webhooks fire, and buying Pro starts a real subscription (`trialing` through the 14-day trial) that renews on schedule.

## How it is built

The demo is a small Next.js app, and its architecture is the one we recommend to every merchant:

1. A single server route holds a **sandbox secret key** and mints checkout sessions for a fixed set of demo products. The browser only ever receives a `checkout_url`; amounts, products, and quantity limits are enforced server-side, behind a rate limit.
2. The page adds `bachs.js` with a script tag, exactly as in the [overlay guide's quick start](https://docs.bachs.io/guides/checkout/overlay-checkout.md#quick-start), and opens sessions with `Bachs.Checkout.open({ checkoutUrl })`.
3. Fulfilment belongs to webhooks, not the browser. The demo's toasts react to client events for UX only, exactly as the [overlay guide](https://docs.bachs.io/guides/checkout/overlay-checkout.md#fulfil-the-order-with-a-webhook) prescribes.

## Next steps

* [Add an overlay checkout](https://docs.bachs.io/guides/checkout/overlay-checkout.md): the SDK the demo is built on.
* [Accept a payment](https://docs.bachs.io/guides/checkout/checkout-sessions.md): the session-create flow behind every button.
* [Sandbox](https://docs.bachs.io/integrate/sandbox.md): the environment the whole demo runs in.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.