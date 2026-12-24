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

# How subscriptions work

> Recurring billing on top of your products. A subscription is one customer's ongoing relationship with a recurring product.

A **subscription** is the recurring relationship between a customer and one of your [products](https://docs.bachs.io/guides/products/overview.md). It's created when a customer completes a [checkout](https://docs.bachs.io/guides/checkout/checkout-sessions.md) for a product that has a recurring price, and it keeps generating invoices and charges on every renewal until you or the customer end it.

> [!NOTE]
>
> Subscriptions currently bill **USD cards** only. Recurring billing on other rails and currencies is rolling out; the API and objects below don't change when it does.

***

## How subscriptions work

**1. A customer subscribes**

When a customer completes a checkout for a product that has a `billing_cycle`, Bachs creates a `subscription` and bills the first cycle. There is no "create subscription" call; subscriptions always start from a checkout. See [Creating a subscription](#creating-a-subscription).

**2. Bachs renews it automatically**

At the end of each billing period, Bachs advances the subscription to the next cycle, opens an invoice, and charges the customer's saved card off-session. You don't schedule anything.

**3. A failed charge starts recovery**

If a renewal charge fails, the subscription moves to `past_due` and Bachs runs an automated [payment recovery](https://docs.bachs.io/guides/subscriptions/failed-payments.md) flow of retries plus a customer email with a hosted link to update their card.

**4. You react to webhooks**

Every state change emits a webhook: `customer.subscription.created`, `customer.subscription.updated`, `customer.subscription.deleted`, and the `invoice.*` events. Grant and revoke access off these, not off the redirect. See [Subscription webhook events](https://docs.bachs.io/guides/webhooks/overview.md).

***

## Recurring pricing

A subscription is driven entirely by how you price the underlying product. Recurring pricing is set when you [create a product](https://docs.bachs.io/guides/products/overview.md#recurring-pricing):

* **Billing interval**: `day`, `week`, `month`, or `year`.
* **Interval count** (`frequency`), the number of intervals per cycle. `{ "interval": "month", "frequency": 3 }` bills every three months.
* **Currency**: a subscription keeps the currency it was created in at checkout and bills every renewal in that currency. Today that is USD.

A product with a `billing_cycle` is a recurring product; a product without one is one-time.

> [!NOTE]
>
> The billing interval is **fixed once a product is created**. To offer a different cadence (say, a yearly plan next to a monthly one), create a separate product and show both at checkout.

***

## Statuses

A subscription is always in exactly one status.

| Status | Meaning |
| - | - |
| `trialing` | In a free [trial](https://docs.bachs.io/guides/subscriptions/trials.md). No charge has been taken yet; the first charge happens when the trial ends. |
| `active` | Billing normally. The card is charged at the end of each cycle. |
| `past_due` | A renewal charge failed and Bachs is [retrying](https://docs.bachs.io/guides/subscriptions/failed-payments.md). The customer has been emailed a link to update their card. |
| `unpaid` | Recovery was exhausted and your account is set to keep unpaid subscriptions. A later successful payment reactivates it. |
| `canceled` | Terminal. Either you/the customer canceled, or recovery was exhausted and your account is set to cancel. No further charges. |

Transitions you'll observe: `trialing → active` (trial ends), `active → past_due` (charge fails), `past_due → active` (a retry or card update succeeds), `past_due → unpaid | canceled` (recovery exhausted, [configurable](https://docs.bachs.io/guides/subscriptions/failed-payments.md#when-recovery-is-exhausted)), `active → canceled` (cancellation).

`canceled` is terminal; a later payment can't revive it. `unpaid` and `past_due` are both recoverable.

***

## Creating a subscription

Subscriptions are created **through checkout**; there is no `POST /v1/subscriptions`. Any checkout session for a recurring product becomes a subscription checkout automatically.

```bash theme={"dark"}
POST /v1/checkout-sessions
```

```json theme={"dark"}
{
  "product_cart": [{ "product_id": "prod_abc123", "quantity": 1 }],
  "customer": { "email": "customer@example.com" },
  "billing_currency": "USD",
  "success_url": "https://example.com/thanks"
}
```

If `prod_abc123` has a `billing_cycle`, completing this checkout creates the subscription and bills cycle one. Bachs collects the card during checkout and reuses it for every renewal. See [Checkout Sessions](https://docs.bachs.io/guides/checkout/checkout-sessions.md#recurring-products).

You can click through this flow right now: the Pro and Team plans on the [live demo](https://snapkit.bachs.io) start real sandbox subscriptions through the overlay checkout.

> [card] [Managing subscriptions](https://docs.bachs.io/guides/subscriptions/manage.md)
>
> Change the plan, move a trial, or cancel, using the API.

***

## The subscription object

```json theme={"dark"}
{
  "id": "sub_1a2b3c4d5e6f",
  "customer": {
    "customer_id": "cust_xyz789",
    "email": "customer@example.com",
    "name": "Ngozi Okafor"
  },
  "payment_method_id": "pm_7h8i9j0k",
  "status": "active",
  "collection_method": "charge_automatically",
  "currency": "USD",
  "amount": "10.00",
  "billing_cycle": { "interval": "month", "frequency": 1 },
  "quantity": 1,
  "current_period_start": "2026-07-13T12:00:00Z",
  "current_period_end": "2026-08-13T12:00:00Z",
  "previously_billed_at": "2026-07-13T12:00:00Z",
  "next_billed_at": "2026-08-13T12:00:00Z",
  "trial_end": null,
  "cancel_at_period_end": false,
  "canceled_at": null,
  "created_at": "2026-07-13T12:00:00Z",
  "product": { "id": "prod_abc123", "name": "Pro plan", "billing_cycle": { "interval": "month", "frequency": 1 } },
  "items": [
    {
      "id": "il_11aa22bb",
      "status": "active",
      "quantity": 1,
      "recurring": true,
      "price_type": "fixed",
      "unit_amount": "10.00",
      "currency": "USD",
      "previously_billed_at": "2026-07-13T12:00:00Z",
      "next_billed_at": "2026-08-13T12:00:00Z"
    }
  ],
  "metadata": { "plan": "pro" }
}
```

* **Money is a string** at the currency's precision (`"10.00"`), always paired with `currency`.
* **Dates are ISO-8601 UTC.**
* `previously_billed_at` is the start of the period that was last billed; `next_billed_at` is the next scheduled charge.
* IDs are prefixed: `sub_` (subscription), `inv_` (invoice), `il_` (line item), `pm_` (payment method), `cust_` (customer), `prod_`/`price_` (catalog).

***

## Next steps

> [card] [Managing subscriptions](https://docs.bachs.io/guides/subscriptions/manage.md)
>
> Change plans, move a trial, or cancel, using the API.

> [card] [Proration](https://docs.bachs.io/guides/subscriptions/proration.md)
>
> How the price difference is settled when a subscription changes mid-cycle.

> [card] [Payment recovery](https://docs.bachs.io/guides/subscriptions/failed-payments.md)
>
> How Bachs retries failed renewals and what happens when retries run out.

> [card] [Trials](https://docs.bachs.io/guides/subscriptions/trials.md)
>
> Offer a free period before the first charge.

> [card] [Customer portal](https://docs.bachs.io/guides/customer-portal/overview.md)
>
> A hosted page where customers cancel, switch plans, and update their card themselves.

***

## FAQ

> [accordion] What's the difference between a subscription and a product?
>
> A product is the thing you sell: name, pricing, currency. A subscription is one specific customer's ongoing relationship with that product. Bachs treats one-time and recurring purchases as the same kind of object (both are products); the only difference is whether the price has a `billing_cycle`.

> [accordion] When is a customer actually charged?
>
> The first charge happens at checkout, or when the [trial](https://docs.bachs.io/guides/subscriptions/trials.md) ends if one is configured. After that, the card is charged at the end of every billing cycle. If a renewal charge fails, the subscription moves to `past_due` and enters [payment recovery](https://docs.bachs.io/guides/subscriptions/failed-payments.md).

> [accordion] Can I change the price of an existing subscription?
>
> A subscription locks in the amount it was created with, so existing subscribers aren't surprised by catalog changes. Editing a product's price only affects **new** subscriptions. To move an existing subscriber to different pricing, [change the plan](https://docs.bachs.io/guides/subscriptions/manage.md#change-the-plan) on their subscription.

> [accordion] How do I know when something changes?
>
> Every change emits a [webhook](https://docs.bachs.io/guides/webhooks/overview.md). Treat webhooks as the source of truth for granting and revoking access; redirects can be lost if the customer closes the tab.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.