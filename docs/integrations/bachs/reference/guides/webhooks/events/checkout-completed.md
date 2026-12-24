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

# checkout.completed

> Occurs when a customer finishes a checkout session, whether or not a payment was collected.

Sent when a checkout session finishes successfully: payment, setup, and subscription checkouts all fire it. Use it as the single "the customer is done" signal, then check `data.payment_status` to see whether a payment was actually collected.

> [!NOTE]
>
> A free checkout (a `$0` cart, or a `setup`-mode checkout that only saves a payment method) also fires `checkout.completed`, with `data.payment_status` set to `no_payment_required`. No charge is created and no `collection.succeeded` event is sent for it. `checkout.completed` is the only signal you'll get.

> [!NOTE]
>
> `data.customer_details` is additive. If you already branch on `data.customer === null`, that behavior is unchanged: a checkout with no customer record behind it still sends `customer: null`, exactly as before. What's new is that a checkout with no customer record behind it, such as a payment link with a fixed price or one created with `customer_creation: if_required`, now carries the buyer's identity on `customer_details`, where before it sent nothing at all.

## Your metadata comes back

`data.metadata` holds the `metadata` you set when you created the checkout session, so you can match the event to your own order. It comes back on every kind of checkout, including a direct charge on a connected account made with `X-Account-Id`. On that event the top-level `account` is the connected account.

```json Event theme={"dark"}
{
  "id": "evt_7f6e5d4c3b2a1908",
  "type": "checkout.completed",
  "created_at": "2026-07-20T09:15:00.000000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "checkout_id": "chk_6R7s8T9u0V1w2X3y",
    "status": "completed",
    "mode": "payment",
    "payment_status": "paid",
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
    "customer_details": {
      "email": "jane@example.com",
      "name": "Jane Doe"
    },
    "charge": {
      "id": "ch_1a2b3c4d5e6f",
      "organization_id": "acct_7KpQ2mNv4XbR9dLc",
      "customer_id": "cust_1a2b3c4d5e6f",
      "amount": "19.00",
      "currency": "USD",
      "settlement_currency": "USD",
      "settlement_amount": "18.62",
      "status": "succeeded",
      "metadata": {},
      "created_at": "2026-07-20T09:14:40Z",
      "updated_at": "2026-07-20T09:15:00Z"
    },
    "subscription": null,
    "success_url": "https://example.com/success",
    "cancel_url": "https://example.com/cancel",
    "metadata": {
      "order_id": "ORD-12345"
    },
    "completed_at": "2026-07-20T09:15:00.000000+00:00",
    "expires_at": "2026-07-20T10:14:00.000000+00:00",
    "created_at": "2026-07-20T09:14:00.000000+00:00"
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `checkout.completed`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

The account the checkout belongs to: your own, or on a platform, the connected account's.

**data.checkout\_id** `string`

The checkout session that completed.

**data.status** `string`

Always `completed`.

**data.mode** `string`

The checkout's mode: `payment`, `setup`, or `subscription`.

**data.payment\_status** `string`

Whether a payment was collected at checkout. `paid` when a charge was made, `no_payment_required` when nothing was due, which covers a free (\$0) checkout, a `setup`-mode checkout, or a subscription on a free trial (billed at trial end).

**data.amount** `string`

The checkout amount, as a decimal string. `"0"` for a free checkout.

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

The customer record for this checkout, or `null` when none backs it, such as a checkout created with `customer_creation: if_required` or a payment link with a fixed price. See [`customer` vs `customer_details`](https://docs.bachs.io/api-reference/checkout-sessions/object#customer-vs-customer-details) for the full matrix.

**data.customer\_details** `object | null`

What the buyer supplied: `{ email, name }`. Present whenever an identity was collected, whether or not it produced a customer record. `null` only when no identity was collected at all.

**data.charge** `object | null`

The resulting charge, in the same shape as `GET /v1/payments/charges/{charge_id}`. `null` for a free checkout, since no charge is created when nothing is collected.

**data.subscription** `object | null`

`{ subscription_id }` for a `subscription`-mode checkout. `null` for `payment` and `setup` modes.

**data.success\_url** `string | null`

Where the customer was redirected after completing.

**data.cancel\_url** `string | null`

Where the customer would have been redirected had they canceled.

**data.metadata** `object`

The `metadata` you set when you created the checkout, including on a direct charge on a connected account.

**data.completed\_at** `string`

When the checkout completed, in UTC.

**data.expires\_at** `string | null`

The checkout's original expiry time, in UTC.

**data.created\_at** `string`

When the checkout session was created, in UTC.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.