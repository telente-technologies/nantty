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

# collection.failed

> Occurs when a payment attempt fails. The checkout stays open, so the customer can try again.

Sent when a payment attempt fails, for example a declined card. This is not final: the checkout stays open, and the customer can try again or choose another payment method. Bachs sends this event once per payment, for the first failure. Don't cancel the order on it; use [`checkout.expired`](https://docs.bachs.io/guides/webhooks/events/checkout-expired) to learn that a checkout was never paid.

```json Event theme={"dark"}
{
  "id": "evt_87f6f546ba7148ffb1ecaf2a23f11a2f",
  "type": "collection.failed",
  "created_at": "2026-09-22T10:43:11.102Z",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "charge_id": "ch_1a2b3c4d5e6f",
    "checkout_id": "chk_6R7s8T9u0V1w2X3y",
    "reference": "ORD-20260922-1041",
    "status": "FAILED",
    "amount": "75000.00",
    "currency": "NGN",
    "settlement_amount": "73875.00",
    "settlement_currency": "NGN",
    "processing_fee": null,
    "processing_fee_currency": null,
    "fee_bearer": "merchant",
    "product_cart": [
      { "product_id": "prod_1a2b3c", "quantity": 2 }
    ],
    "customer": {
      "id": "cust_xyz789",
      "email": "jane@example.com",
      "name": "Jane Doe"
    },
    "reason": "Payment authorization failed",
    "metadata": {}
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`.

**type** `string`

Always `collection.failed`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

Your account's ID.

**data.charge\_id** `string`

Charge ID for support and reconciliation workflows.

**data.checkout\_id** `string | null`

Checkout that originated the charge, when available.

**data.reference** `string | null`

Checkout reference, when available.

**data.status** `string`

The uppercase terminal state. `FAILED`: the payment was attempted and did not succeed. `EXPIRED`: nobody paid before the charge closed. The payment object returns these states in lowercase, so do not compare the values directly.

**data.amount** `string`

Original charge amount in `data.currency`.

**data.currency** `string`

Customer payment currency code.

**data.settlement\_amount** `string`

What would have been credited to you had the charge succeeded, worked out when the charge was created. A failed charge credits nothing, so do not read this as money you hold.

**data.settlement\_currency** `string`

Settlement currency.

**data.reason** `string | null`

A human-readable reason for the failure, when available.

**data.product\_cart** `array | null`

Products the customer was buying, when a checkout created the charge. Each item contains `product_id`, `quantity`, and `amount` (present only for custom-priced products).

**data.customer** `object`

The customer. `id` is always present and can be `null`, for a guest or for a charge no checkout created. `email` and `name` are included only when a checkout collected them.

**data.processing\_fee** `string | null`

Bachs processing fee in `data.processing_fee_currency`. `null` while the final settlement figure is still open.

**data.processing\_fee\_currency** `string | null`

Currency of `data.processing_fee`. `null` when `processing_fee` is null.

**data.fee\_bearer** `string`

Who absorbs the processing fee, `customer` or `merchant`.

**data.payment\_method\_details** `object | null`

How the money moved. `null` here: no attempt collected anything, so there is no payer to name. See [collection.succeeded](https://docs.bachs.io/guides/webhooks/events/collection-succeeded.md) for the shape it takes when a payment does succeed.

**data.metadata** `object`

Public metadata stored with the charge.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.