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

# customer.created

> Occurs when a new customer is created.

Sent when a customer is created, whether from a checkout or the API. Use it to sync customers into your system.

> [!NOTE]
>
> A checkout created without a `customer` fires this event too, once the buyer identifies themselves on the hosted page. The one case that does not is a checkout created with `customer_creation: "if_required"`, which creates no record and so emits nothing. See [Whether a guest becomes a customer](https://docs.bachs.io/guides/checkout/checkout-sessions.md#whether-a-guest-becomes-a-customer-customer-creation).

```json Event theme={"dark"}
{
  "id": "evt_1a2b3c4d5e6f7g8h",
  "type": "customer.created",
  "created_at": "2026-04-27T12:00:00.000000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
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
    "created_at": "2026-04-27T12:00:00Z",
    "updated_at": "2026-04-27T12:00:00Z"
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `customer.created`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

Your account's ID.

**data.customer\_id** `string`

The customer's ID, prefixed `cust_`.

**data.email** `string`

The customer's email address.

**data.name** `string | null`

The customer's name.

**data.phone\_number** `string | null`

The customer's phone number in E.164 format.

**data.metadata** `object`

Your own key-value data on the customer.

**data.billing\_address** `object | null`

The customer's billing address: `line1`, `line2`, `city`, `state`, `postal_code`, and `country` (ISO-3166-1 alpha-2). `null` when no address is stored.

**data.created\_at** `string`

When the customer was created, in UTC.

**data.updated\_at** `string`

When the customer was last updated, in UTC.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.