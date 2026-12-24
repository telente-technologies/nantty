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

# collection.underpaid

> Occurs when a crypto payment arrives for less than the amount due.

Sent when a crypto payment arrives for less than the charge amount. The customer can send the rest to complete the payment. A bank transfer for less than the amount due does not send this event. The transfer is refused and the money goes back to the customer, so there is nothing for you to refund. The checkout stays unpaid, and the customer cannot send only the balance: they need to pay the full amount in one transfer.

```json Event theme={"dark"}
{
  "id": "evt_6d5c4b3a2f1e0d9c8b7a6f5e4d3c2b1a",
  "type": "collection.underpaid",
  "created_at": "2026-02-22T17:10:00.000000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "charge_id": "ch_1a2b3c4d5e6f",
    "reference": "order_1042",
    "checkout_id": "chk_6R7s8T9u0V1w2X3y",
    "amount_paid": "50000.00",
    "amount_expected": "75000.00",
    "amount_remaining": "25000.00",
    "currency": "NGN",
    "status": "UNDERPAID",
    "metadata": {}
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`.

**type** `string`

Always `collection.underpaid`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

Your account's ID.

**data.charge\_id** `string`

The underpaid charge's ID.

**data.reference** `string | null`

Checkout reference, when available.

**data.checkout\_id** `string | null`

The checkout that originated the charge.

**data.amount\_paid** `string`

Amount the customer actually paid, in `data.currency`.

**data.amount\_expected** `string`

Amount that was due.

**data.amount\_remaining** `string`

The shortfall: `amount_expected` minus `amount_paid`.

**data.currency** `string`

Customer payment currency code.

**data.status** `string`

Always `UNDERPAID`, in uppercase. The payment object returns this state in lowercase, so do not compare the two directly.

**data.metadata** `object`

Public metadata stored with the charge.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.