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

# customer.subscription.updated

> Occurs when a subscription changes: a plan change, trial move, payment-method swap, or status transition.

Sent whenever a subscription changes. Key off `status` and the period fields to reconcile access.

```json Event theme={"dark"}
{
  "id": "evt_1a2b3c4d5e6f7g8h",
  "type": "customer.subscription.updated",
  "created_at": "2026-04-27T12:00:00.000000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "subscription_id": "sub_1a2b3c4d5e",
    "customer": {
      "customer_id": "cust_1a2b3c4d5e6f",
      "email": "jane@example.com",
      "name": "Jane Doe",
      "phone_number": "+2348012345678",
      "metadata": {},
      "billing_address": {
        "line1": "40 Yaba Road",
        "line2": null,
        "city": "Lagos",
        "state": "Lagos",
        "postal_code": "101245",
        "country": "NG"
      },
      "created_at": "2026-03-01T12:00:00Z",
      "updated_at": "2026-03-01T12:00:00Z"
    },
    "product_id": "prod_abc123",
    "status": "active",
    "collection_method": "charge_automatically",
    "currency": "USD",
    "amount": "10.00",
    "billing_cycle": { "interval": "month", "frequency": 1 },
    "quantity": 1,
    "current_period_start": "2026-04-01T00:00:00Z",
    "current_period_end": "2026-05-01T00:00:00Z",
    "next_billed_at": "2026-05-01T00:00:00Z",
    "trial_end": null,
    "cancel_at_period_end": false,
    "canceled_at": null,
    "created_at": "2026-03-01T12:00:00Z",
    "items": [],
    "metadata": {}
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `customer.subscription.updated`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

Your account's ID.

**data.subscription\_id** `string`

The subscription's ID.

**data.customer** `object`

The full customer object: `customer_id`, `email`, `name`, `phone_number`, `metadata`, `billing_address`, `created_at`, and `updated_at`.

**data.product\_id** `string`

The product the subscription bills.

**data.status** `string`

Subscription status: `trialing`, `active`, `past_due`, `unpaid`, `canceled`, or `paused`.

**data.collection\_method** `string`

How renewals are collected, e.g. `charge_automatically`.

**data.currency** `string`

The billing currency, as an ISO 4217 code.

**data.amount** `string`

The recurring amount, as a decimal string.

**data.billing\_cycle** `object`

The cadence: `{ interval, frequency }`.

**data.current\_period\_start** `string`

Start of the current billing period, in UTC.

**data.current\_period\_end** `string`

End of the current billing period, in UTC.

**data.next\_billed\_at** `string | null`

When the subscription next renews, in UTC.

**data.trial\_end** `string | null`

When the trial ends, or `null` if not trialing.

**data.cancel\_at\_period\_end** `boolean`

Whether the subscription is set to end at the period end.

**data.canceled\_at** `string | null`

When the subscription was canceled, or `null`.

**data.items** `object[]`

The line items being billed.

**data.metadata** `object`

Your own key-value data on the subscription.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.