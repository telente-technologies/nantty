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

# refund.paid

> Occurs when a refund succeeds and the money has left Bachs on its way back to the customer.

Sent when a refund succeeds: the route that collected the payment has sent the money back to the customer. This is final. Use it to mark your order refunded.

The customer's bank, wallet or card issuer then takes its own time to show the money. See [How long a refund takes](https://docs.bachs.io/guides/refunds.md#how-long-a-refund-takes).

```json Event theme={"dark"}
{
  "id": "evt_1a2b3c4d5e6f7g8h",
  "type": "refund.paid",
  "created_at": "2026-04-27T12:00:00.000000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "refund_id": "rfnd_4bK9c2Ea7d1Q5xZp",
    "charge_id": "ch_1a2b3c4d5e6f",
    "reference": "refund_9876",
    "status": "success",
    "requested_amount": "10.00",
    "refunded_amount": "10.00",
    "refund_fee_amount": "0",
    "fee_bearer": "org",
    "reason": "Customer request"
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `refund.paid`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

Your account's ID.

**data.refund\_id** `string`

The refund's ID, prefixed `rfnd_`.

**data.charge\_id** `string`

The payment being refunded.

**data.reference** `string | null`

The `reference` you sent when you created the refund. `null` when the refund was not made through Bachs, for example when the route that collected the payment refunded it directly.

**data.status** `string`

The refund's status: `processing`, `success` or `failed`. Always `success` on this event.

**data.requested\_amount** `string`

The amount you asked to refund, in the payment's settlement currency, as a decimal string.

**data.refunded\_amount** `string | null`

The amount refunded. The amount that went back to the customer, in the settlement currency.

**data.refund\_fee\_amount** `string`

The fee the refund itself carries, as a decimal string. Only a crypto refund carries one: the network fee for sending the crypto back. `0` for every other refund.

**data.fee\_bearer** `string`

Who absorbs `refund_fee_amount`: `org` (you) or `customer` (taken out of what the customer receives).

**data.reason** `string | null`

The reason you gave for the refund, or `null`.

The amounts in this event are not rounded to the currency, and their number of decimal places is not fixed. Parse them as decimal numbers, and do not compare them as text. The event carries no `currency` field: the amounts are in the payment's settlement currency. [Retrieve the refund](https://docs.bachs.io/api-reference/refunds/object.md) to read its `currency`.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.