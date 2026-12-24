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

# checkout.expired

> Occurs when an open checkout session lapses past its expiry without the customer completing it.

Sent when a checkout session was never completed and its expiry time has passed. Use it to release held inventory, mark an order as abandoned, or send a recovery email.

> [!NOTE]
>
> Expiry is not always final. A payment that was already on its way, such as a bank transfer, can still complete the checkout after this event, and [`checkout.completed`](https://docs.bachs.io/guides/webhooks/events/checkout-completed) follows. Keep the order so a late payment can still fulfil it.

```json Event theme={"dark"}
{
  "id": "evt_5c4b3a2f1e0d9c8b7a6f5e4d3c2b1a09",
  "type": "checkout.expired",
  "created_at": "2026-07-20T10:14:00.000000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "checkout_id": "chk_6R7s8T9u0V1w2X3y",
    "status": "expired",
    "mode": "payment",
    "payment_status": null,
    "amount": "19.00",
    "subtotal": "19.00",
    "discount": null,
    "currency": "USD",
    "reference": "order_1042",
    "customer": {
      "customer_id": "cust_1a2b3c4d5e6f",
      "email": "jane@example.com",
      "name": "Jane Doe",
      "phone_number": null,
      "metadata": {},
      "billing_address": {
        "line1": "40 Yaba Road",
        "line2": null,
        "city": "Lagos",
        "state": "Lagos",
        "postal_code": "101245",
        "country": "NG"
      },
      "created_at": "2026-06-01T12:00:00Z",
      "updated_at": "2026-06-01T12:00:00Z"
    },
    "charge": null,
    "subscription": null,
    "success_url": "https://example.com/success",
    "cancel_url": "https://example.com/cancel",
    "metadata": {
      "order_id": "ORD-12345"
    },
    "completed_at": null,
    "expires_at": "2026-07-20T10:14:00.000000+00:00",
    "created_at": "2026-07-20T09:14:00.000000+00:00"
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `checkout.expired`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

The account the checkout belongs to: your own, or on a platform, the connected account's.

**data.checkout\_id** `string`

The checkout session that expired.

**data.status** `string`

Always `expired`.

**data.mode** `string`

The checkout's mode: `payment`, `setup`, or `subscription`.

**data.payment\_status** `null`

Always `null`. An expired checkout never collected payment.

**data.amount** `string`

The amount the checkout would have collected, as a decimal string.

**data.subtotal** `string`

The amount before any discount, as a decimal string. The same as `data.amount` when the checkout has no discount.

**data.discount** `object | null`

The discount on the checkout, or `null` when there is none. `data.subtotal` minus `data.discount.amount_off` is `data.amount`.

**data.discount.discount\_id** `string`

The discount (`discount_...`) that was applied.

**data.discount.promo\_code\_id** `string | null`

The promo code the customer entered, or `null` when you applied the discount yourself.

**data.discount.code** `string | null`

The code the customer entered, or `null` when you applied the discount yourself.

**data.discount.name** `string`

The discount's name.

**data.discount.amount\_off** `string`

How much the discount took off, as a decimal string in `data.currency`.

**data.currency** `string | null`

The checkout currency code.

**data.reference** `string | null`

Checkout reference you supplied, when available.

**data.customer** `object | null`

The customer attached to the checkout, or `null` if none was attached.

**data.charge** `null`

Always `null`. An expired checkout has no charge.

**data.subscription** `null`

Always `null`. An expired checkout never started a subscription.

**data.success\_url** `string | null`

Where the customer would have been redirected on success.

**data.cancel\_url** `string | null`

Where the customer would have been redirected had they canceled.

**data.metadata** `object`

Public metadata stored on the checkout.

**data.completed\_at** `null`

Always `null`. The checkout was never completed.

**data.expires\_at** `string`

When the checkout's expiry lapsed, in UTC.

**data.created\_at** `string`

When the checkout session was created, in UTC.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.