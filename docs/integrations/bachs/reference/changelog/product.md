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

# Product updates

> New features and improvements to Bachs.

**Week of Dec 14, 2026**

## Cards in GBP, EUR, CAD and AUD

International cards now take GBP, EUR, CAD and AUD as well as USD. On a checkout priced in USD with Adaptive Pricing on, your customer can pay by card in any of the four. Your price is converted into their currency, and you are paid in USD. The card fee is 5% + 0.40, in the currency your customer pays in.

You can also price a product in GBP, EUR, CAD or AUD. Your customer then pays in that currency, by card.

[Card payments in GBP, EUR, CAD and AUD](https://docs.bachs.io/guides/checkout/any-currency-checkout.md#card-payments-in-gbp-eur-cad-and-aud)

## Pay with OPay has its own switch

Pay with OPay now has its own switch in **Settings > Checkouts**. You can turn it off and keep NGN bank transfer on.

[Pay with OPay](https://docs.bachs.io/guides/payments/payment-method-support.md#currency-support)

**Week of Nov 16, 2026**

## Sellers paid in Nigeria give just a name

A connected account that is only paid out, or only gets transfers, now gives a name and a bank account in its own name. No email and no address. A company gives its legal name. Paying a seller in Nigeria never needed more.

Paying a seller to mobile money, or to a bank outside Nigeria, is now a switch you turn on for that account: international payouts. It asks a person for their email and address, and a company for its address. You can turn it on for every new account in your Connect setup. Sellers who could already be paid abroad keep it on.

[International payouts](https://docs.bachs.io/connect/reference/fields.md#capabilities)

**Week of Nov 9, 2026**

## Create and onboard sub accounts from the dashboard

You can now create a connected account, send its onboarding link and watch it go live, all from the dashboard. Pick the capabilities it needs, and each one shows how many details it adds. The account's page moves from Waiting for the seller, to Checking, to Live. If a check fails, it says why.

[Onboarding](https://docs.bachs.io/connect/onboarding.md)

## Let your sellers see their money

A connected account can now have its own dashboard, at connect.bachs.io, with your name, logo and colour. The person behind it logs in with a code sent to their email. No password. They see their balance, payments and payouts. You decide what they may change: payout schedule, manual payouts, payout account and refunds.

[Give an account a dashboard](https://docs.bachs.io/connect/seller-dashboard.md)

## Sellers give only what they need to

A connected account now owes only what its capabilities need. A seller who is only paid out gives a name, an email, a street address and a bank account in their own name. Each capability goes live as soon as its checks pass, so a seller who is only paid out can be ready in minutes.

[What an account owes](https://docs.bachs.io/connect/reference/fields.md#what-an-account-owes)

**Week of Oct 19, 2026**

## The official Node.js and Python SDKs

`@bachs/sdk` 2.0.0 is on npm and `bachs` 2.0.0 is on PyPI. Install them on a Node.js 22 or later server with `npm install @bachs/sdk`, or a Python 3.10 or later server with `pip install bachs`. The Node.js package works with both `import` and `require` and has no runtime dependencies. The Python package has a sync client, `Bachs`, and an async client, `AsyncBachs`, for asyncio or trio, with the same methods.

Both SDKs are built on one shared set of foundations, so they behave the same way in every language:

* **Resources:** products, checkout sessions, payments, subscriptions, customer portal sessions, balances, banks, payout destinations, payout quotes and payouts. Connect, customers, refunds and disputes are not in the SDKs yet; use the API for those.
* **The environment comes from the key.** An `sk_sandbox_` key uses the sandbox and an `sk_live_` key uses production. Passing an `environment` that contradicts the key is an error before any request is sent.
* **Writes are sent once.** If a response is lost, the SDK reports the outcome as unknown so you can check before trying again with the same idempotency key.
* **Lists walk themselves.** `listAll` in Node.js and `list_all` in Python iterate over every item, fetching each page as you reach it. `list` returns one page.
* **Two codes, two names.** On an API error, `statusCode` / `status_code` is the HTTP status code and `errorCode` / `error_code` is the Bachs error code from the body.
* **Webhooks** are verified with `webhooks.constructEvent` or `webhooks.construct_event` from the raw body and your framework's request headers.
* **Logging** through a `logger` option in Node.js and the standard `bachs` logger in Python. Keys, bodies, portal URLs and webhook secrets are never logged.
* **Python reads like Python.** Request fields are keyword arguments and responses are typed objects: `bachs.payouts.create(destination="pd_123", amount="50.00")`, then `payout.status`.

The docs have a new [SDKs](https://docs.bachs.io/sdks/overview.md) section, and the checkout, customer portal, subscription, product and webhook guides show each request in Node.js and Python next to cURL.

2.0.0 is the version to install. Earlier 1.x builds on both registries predate this announcement, and 0.0.1 on each is an empty placeholder. If a lockfile has any of them, see [Upgrade from 1.x to 2.0](https://docs.bachs.io/sdks/versioning.md#upgrade-from-1-x-to-2-0).

[Node.js SDK](https://docs.bachs.io/sdks/node.md) · [Python SDK](https://docs.bachs.io/sdks/python.md) · [All SDKs](https://docs.bachs.io/sdks/overview.md) · Source on GitHub: [Node.js](https://github.com/bachsdev/bachs-node), [Python](https://github.com/bachsdev/bachs-python)

**Week of Oct 5, 2026**

## Global Payouts

Move revenue from your Bachs balance to your own bank accounts and mobile money wallets across more countries. Global Payouts is available to all Bachs users.

Bank payouts support NGN, GHS, KES, TZS, UGX, GBP, USD, CAD and EUR. Mobile money payouts are available in Ghana, Kenya and Tanzania, alongside supported USDT and USDC wallet payouts.

The method depends on your destination:

* Local bank transfers in Nigeria, Ghana, Kenya, Tanzania and Uganda.
* Faster Payments in the UK, ACH, Wire or RTP in the US, EFT or Interac in Canada, and SEPA in supported Eurozone countries.
* Mobile money in GHS, KES and TZS, and stablecoin payouts on supported networks.

If you collect revenue in dollars and operate elsewhere, you can choose where that revenue arrives. Save multiple bank accounts or wallets belonging to you, then choose an approved destination for each payout. Connected accounts can also withdraw their own balances to their own approved destinations.

International bank and mobile money payouts use your available USD balance. When the destination currency differs, review the conversion quote, payout fee and total debit before confirming. Account verification, destination approval and sufficient available funds are required.

[Get started with Global Payouts](https://docs.bachs.io/guides/payouts/global-payouts.md) · [Supported currencies and payout methods](https://docs.bachs.io/for-you/supported-currencies.md#withdrawals)

## We warn you when a webhook endpoint keeps failing

If every delivery to one of your webhook endpoints fails for 24 hours, we now email your account owner and admins. The email names the endpoint, says when it started failing, and gives the date we will turn it off.

If it is still failing after 72 hours, and at least 48 hours after that email, we turn the endpoint off and email you again. One successful delivery resets the count. Before this, nothing told you an endpoint was failing unless you watched the Events tab.

To turn an endpoint back on, open it under **Webhooks** in the developer portal and click **Enable endpoint**, or send `{ "enabled": true }` to the API. Events from while it was off are not sent on their own, so resend the ones you need. You can also turn an endpoint off yourself with the new **Enabled** switch.

[When an endpoint keeps failing](https://docs.bachs.io/guides/webhooks/overview.md#when-an-endpoint-keeps-failing) · [Retries](https://docs.bachs.io/guides/webhooks/overview.md#retries)

## Fixes and improvements

* NGN virtual account deposits now cost 1% of the amount, down from 1.5%. The cap stays at NGN 300. [Fees](https://docs.bachs.io/for-you/fees.md)
* We now require permission to manage webhooks before a team member can add, edit, enable, disable or delete an endpoint, see or rotate its signing secret, or resend events. The Owner, Super Admin and Developer roles have it by default. Before this, any team member could change your webhooks.

**Week of Sep 21, 2026**

## Virtual accounts

Collect NGN bank transfers through a fixed account number for your business or a connected account. The number does not expire, and each deposit becomes a payment on the account that owns it.

For repeat payments, customers can send money straight from their banking app without starting another checkout. Share the account number and bank name, then track incoming deposits through your integration. If you need a transfer tied to a specific order, continue to use a bank-transfer checkout.

Request the `virtual_accounts` capability and complete the account's returned requirements, including the representative's BVN. Once the capability is active, retrieve or create the number through the API. Each account can hold one virtual account per currency; NGN is the only currency available today.

Your integration receives `collection.succeeded` when a deposit succeeds. Sender details, when supplied by the bank, help you reconcile transfers against your own records.

[Set up a virtual account](https://docs.bachs.io/guides/virtual-accounts/overview.md)

**Week of Sep 14, 2026**

## Let buyers check out without you knowing who they are first

You no longer have to attach a customer when you create a checkout. Leave `customer` out and the hosted page asks the buyer for their email and name before they pay.

By default they do not join your customer directory, so one-time buyers you will never bill again do not clutter it. You still get their email and name, and their purchases still group together in your dashboard, so you can find them when they write in about a refund.

Pass `customer_creation: "always"` when you do want the record. The buyer is matched by email, so someone you already hold lands on their existing record rather than a second one.

```json theme={"dark"}
{ "customer_creation": "always" }
```

You still get the buyer either way. `customer_details` carries their email and name on the checkout object and on the `checkout.completed` webhook, whether or not a record was created. That is new for payment links with a fixed price, which previously gave you no identity at all on completion.

A subscription checkout is the exception: it always creates a customer, because recurring billing needs somewhere durable to keep the card on file for renewal.

[Whether a guest becomes a customer](https://docs.bachs.io/guides/checkout/checkout-sessions.md#whether-a-guest-becomes-a-customer-customer-creation)

**Week of Aug 17, 2026**

## Choose the currencies behind each payment method

You can now decide not only which payment methods a checkout offers, but which currencies each of those methods is offered in. Accept cards in USD without accepting them in NGN, or offer bank transfer in every currency it supports while keeping cards to one.

```json theme={"dark"}
{
  "payment_method_options": {
    "card": { "currencies": ["USD"] },
    "bank_transfer": {}
  }
}
```

Naming a method with no currencies offers it in all of them, and leaving a method out of the list means it is not offered at all.

Before this, a payment method was all or nothing. If you wanted to stop taking cards in one currency, your only option was to switch cards off completely and lose the currencies you did want.

The same setting works on payment links, where it applies to every checkout the link creates.

[Restrict methods and currencies](https://docs.bachs.io/guides/checkout/checkout-sessions.md#restrict-methods-and-currencies)

**Week of Jul 14, 2026**

## Overlay checkout

Your customers can now pay without leaving your site. Drop `bachs.js` on your page and any checkout session opens in a modal overlay: the hosted checkout, with every payment method and currency, on top of your own page.

```html theme={"dark"}
<script src="https://checkout.bachs.io/bachs.js"></script>
<script>
  Bachs.Initialize({ onEvent: (event) => console.log(event.type) });
  Bachs.Checkout.open({ checkoutUrl: checkout_url }); // from your server
</script>
```

![The Bachs overlay checkout open on a merchant page](https://mintcdn.com/bachs/nYYqfllfeaRuQiSg/images/demo/demo-overlay.png?fit=max\&auto=format\&n=nYYqfllfeaRuQiSg\&q=85\&s=6acf9c5a67b40c1b7fdd522a489b39d9)

The SDK emits lifecycle events (`checkout.ready`, `checkout.completed`, `checkout.failed`, and more) so your page can react in real time, and it ships as a plain script tag or the [`@bachs/js`](https://www.npmjs.com/package/@bachs/js) npm package with full TypeScript types. There is no test/live switch to configure: the session URL carries its environment, so going live changes zero client code.

Before this, the only way to take a payment was redirecting the customer to the hosted page.

[Add an overlay checkout](https://docs.bachs.io/guides/checkout/overlay-checkout.md)

## A demo you can click

[snapkit.bachs.io](https://snapkit.bachs.io) is a fictional screenshot API whose pricing page runs entirely on Bachs, in the sandbox. One-time purchases, subscriptions, a 14-day free trial, quantity packs, and pay-what-you-want, each one a real checkout you can complete with a test card. A toggle opens every purchase in the overlay or as the hosted page, and you can check out with your own email to get the receipts.

[Tour the demo](https://docs.bachs.io/demo.md)

## Subscriptions

You can now sell recurring products and manage the subscriptions they create, end to end.

Give any product a `billing_cycle` and it becomes recurring. When a customer completes a checkout for that product, Bachs saves their card, bills the first cycle, and creates a subscription that renews automatically. Add a `trial_period` to defer the first charge.

Each subscription exposes its full lifecycle: its status (`trialing`, `active`, `past_due`, `unpaid`, `canceled`), the current billing period, the next charge date, and the line items being billed. You can:

* **Change the plan** by moving a subscription to a different product.
* **Move or end a trial** by setting `trial_end`.
* **Swap the payment method** and retry collection immediately if the subscription is past due.
* **Cancel** immediately, or at the end of the current period with `cancel_at_period_end`.

Mid-cycle plan changes settle through proration, and every renewal or change is recorded as an invoice you can retrieve.

[Subscriptions overview](https://docs.bachs.io/guides/subscriptions/overview.md) · [Subscriptions API](https://docs.bachs.io/api-reference/subscriptions/object.md)

## Payments: one record for every sale

Every payment a customer makes is now a single **payment** object, whether it is a one-time purchase or a subscription renewal. Each payment carries a `billing_reason` (`purchase`, `subscription_create`, `subscription_cycle`, `subscription_update`) so you always know why it was charged, plus the customer, line items, fees, refunds, and (for subscriptions) the invoice it collected.

[Payments API](https://docs.bachs.io/api-reference/payments/object.md)

## Control your checkout redirects

Checkout sessions now accept a `success_url` for where the customer lands after paying, and honor `cancel_url` when they abandon. You can also set `expires_in_minutes` (1 to 1440) to control how long a session stays open.

[Checkout sessions](https://docs.bachs.io/guides/checkout/checkout-sessions.md)

**Week of Jul 7, 2026**

Webhooks got a real home this week: one clear section in the docs, and an API to manage endpoints without leaving your code.

## Manage webhook endpoints from the API

You can now create and manage webhook endpoints with an API key, not just from the dashboard. Register a URL, choose the events it should receive, rotate its signing secret, and inspect deliveries, all programmatically.

```bash theme={"dark"}
curl https://api.bachs.io/v1/webhooks/endpoints \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Production events",
    "url": "https://api.example.com/webhooks/bachs",
    "event_types": ["collection.succeeded", "collection.failed"]
  }'
```

The response includes the signing secret once, on creation, so you can wire up signature verification straight away. You can also read delivery metrics per endpoint and resend a past event to debug an integration.

Before this, setting up a webhook meant clicking through the dashboard. Now you can script it, provision endpoints per environment, and manage them the same way you manage the rest of your integration. It needs an API key with the `webhooks:read` / `webhooks:write` scopes.

[Webhook endpoint API](https://docs.bachs.io/api-reference/webhooks/object.md) · [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md)

## Webhooks docs, in one place

The webhooks documentation was spread across three sections. It now lives in a single Webhooks area with three parts: **Concepts** (setup, signature verification, replay), **Events** (the payload for every event you can subscribe to), and the **Endpoint API**.

[Webhooks](https://docs.bachs.io/guides/webhooks/overview.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.