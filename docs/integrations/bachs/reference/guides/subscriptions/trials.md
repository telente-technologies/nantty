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

# Offer a free trial

> Give customers a free period before their first charge. The card is saved at checkout and charged when the trial ends.

In this guide you'll add a free trial to a product, start a trialing subscription, and manage the trial (extend or end it) on an existing subscription. A trial lets a customer use your product before the first charge: their card is saved at checkout, but nothing is billed until the trial ends.

## Before you start

* A **sandbox API key** (`sk_sandbox_...`). See [API keys and authentication](https://docs.bachs.io/authentication.md).
* Familiarity with [selling a subscription](https://docs.bachs.io/guides/subscriptions/overview.md): a trial is a recurring product with a trial window.

## Steps

**1. Add a trial to the product**

A trial is a property of the **product**: a `trial_period` duration alongside the recurring `billing_cycle`. Set it when you create the product.

```bash Create a product with a 14-day trial theme={"dark"}
curl https://sandbox-api.bachs.io/v1/products \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Pro plan",
    "price": { "price_type": "fixed", "amount": "10.00", "currency": "USD" },
    "billing_cycle": { "interval": "month", "frequency": 1 },
    "trial_period":  { "interval": "day",   "frequency": 14 }
  }'
```

`trial_period` is a duration: `{ "interval": "day", "frequency": 14 }` is 14 days. It's only meaningful on a recurring product (one with a `billing_cycle`); it does nothing on a one-time product.

**2. Start the trial (check the customer out)**

There's no separate trial call. When a customer completes a [checkout](https://docs.bachs.io/guides/checkout/checkout-sessions.md) for a product that has a `trial_period`, Bachs saves their card **without charging it**, creates the subscription in `trialing`, and schedules the first charge for the end of the trial.

```json Subscription created in trial theme={"dark"}
{
  "id": "sub_1a2b3c4d5e6f",
  "status": "trialing",
  "trial_end": "2026-07-27T12:00:00Z",
  "current_period_end": "2026-07-27T12:00:00Z",
  "next_billed_at": "2026-07-27T12:00:00Z"
}
```

When the trial ends, Bachs bills the first cycle off-session using the saved card, the subscription moves to `active`, and normal renewals begin. If the customer cancels before the trial ends, they're never charged.

**3. Extend or end a trial (optional)**

Manage a trial on an existing subscription through a single field, `trial_end`, on [Update a subscription](https://docs.bachs.io/api-reference/subscriptions/object.md). A trial change stands alone; don't combine it with other changes in the same request.

```bash Extend the trial theme={"dark"}
curl -X PATCH https://sandbox-api.bachs.io/v1/subscriptions/sub_1a2b3c4d5e6f \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{ "trial_end": "2026-08-10T12:00:00Z" }'
```

```bash End the trial now theme={"dark"}
curl -X PATCH https://sandbox-api.bachs.io/v1/subscriptions/sub_1a2b3c4d5e6f \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{ "trial_end": "2026-07-13T12:00:00Z" }'
```

* A **future** `trial_end` extends (or starts) the trial and postpones billing. This works even on an `active` subscription, which becomes `trialing`. On an `active` subscription, the trial must end after `current_period_end`, the end of the period the customer has already paid for. The trial end starts a new billed period, so a trial ending sooner would charge them twice for the same days. Such a request returns `400` with `SUBSCRIPTION_TRIAL_ENDS_IN_PAID_PERIOD`.
* A `trial_end` of **now or the past** ends the trial immediately: the subscription becomes `active`, a fresh billing cycle starts, and Bachs charges the first cycle right away.

> [!WARNING]
>
> Ending a trial is only valid while the subscription is `trialing`. Sending a past `trial_end` on a subscription that isn't trialing returns `400`.

## What you'll receive

* **Trial started:** `customer.subscription.created` with `status: "trialing"`.
* **Trial added, extended, or ended:** `customer.subscription.updated`.
* **Trial ends and the first cycle is billed:** `invoice.paid`, or `invoice.payment_failed` if the saved card fails (which starts [payment recovery](https://docs.bachs.io/guides/subscriptions/failed-payments.md)).

Treat these webhooks as the source of truth for granting and revoking access. See [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md).

## Next steps

* [Live demo](https://snapkit.bachs.io): buy the 14-day trial on the demo storefront and watch the subscription start as `trialing`.
* [Sell a subscription](https://docs.bachs.io/guides/subscriptions/overview.md): the full recurring flow a trial sits on top of.
* [The subscription object](https://docs.bachs.io/api-reference/subscriptions/object.md): the `trialing` status and `trial_end` field.
* [Recover failed payments](https://docs.bachs.io/guides/subscriptions/failed-payments.md): what happens if the first charge fails.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.