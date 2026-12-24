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

# conversion.completed

> Occurs when a currency conversion completes successfully.

Sent when a conversion settles. Use it to record the converted balance.

```json Event theme={"dark"}
{
  "id": "evt_1a2b3c4d5e6f7g8h",
  "type": "conversion.completed",
  "created_at": "2026-04-27T12:00:00.000000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "conversion_id": "cnv_1a2b3c4d5e",
    "quote_id": "cq_1a2b3c4d5e",
    "from_currency": "USD",
    "to_currency": "NGN",
    "from_amount": "100.00",
    "to_amount": "165000.00",
    "exchange_rate": "1650.00",
    "status": "completed",
    "created_at": "2026-04-27T12:00:00Z"
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `conversion.completed`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

Your account's ID.

**data.conversion\_id** `string`

The conversion's ID.

**data.quote\_id** `string`

The quote the conversion was executed against.

**data.from\_currency** `string`

The source currency, as an ISO 4217 code.

**data.to\_currency** `string`

The target currency, as an ISO 4217 code.

**data.from\_amount** `string`

The amount converted from, as a decimal string.

**data.to\_amount** `string`

The amount received in the target currency.

**data.exchange\_rate** `string`

The FX rate applied.

**data.status** `string`

Conversion status, e.g. `completed`, `failed`.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.