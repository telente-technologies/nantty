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

# The customer object

> A customer groups a buyer's payments, subscriptions, and saved payment methods under one record.

> [!WARNING]
>
> `billing_address` is **replaced, not merged**, whenever you send an object for it in `PATCH /v1/customers/{customer_id}`. Any component you leave out of that object becomes `null`, even if a value was previously stored. This is the only field on the customer object where omitted, explicit `null`, and an object all mean something different. It is not guessable from the field list above, so read this before you write an update.
>
> | What you send | What happens |
> | - | - |
> | `billing_address` omitted from the body | Untouched. The stored address, if any, is unaffected |
> | `"billing_address": null` | Cleared |
> | `"billing_address": { ... }` | Full replace. Every component not present in the object becomes `null` |

**Worked example.** A customer already has this stored:

```json theme={"dark"}
{
  "line1": "40 Yaba Road",
  "line2": "Suite 4",
  "city": "Lagos",
  "state": "Lagos",
  "postal_code": "101245",
  "country": "NG"
}
```

Sending `{"billing_address": {"city": "Paris"}}` on `PATCH /v1/customers/{customer_id}`, intending to correct only the city, replaces the whole object instead:

```json theme={"dark"}
{
  "line1": null,
  "line2": null,
  "city": "Paris",
  "state": null,
  "postal_code": null,
  "country": null
}
```

`line1` and `country` are gone even though nobody meant to touch them, and the address is no longer valid to submit as evidence. Send the full object (all six keys, with the ones you want to keep repeated back) whenever you're changing part of an address.

This is deliberate. A partial address written over a stored one produces a plausible-looking address that is actually wrong, and this value is what gets submitted as evidence on a dispute. A silent partial write is worse than a rejected request.

`name` and `phone_number` do **not** work this way. Sending either of those updates only that field and leaves the rest of the customer alone. `billing_address` is the exception.

**Validation.** `country` must be a real ISO-3166-1 alpha-2 code (for example `NG`, `FR`). Invalid codes are rejected. `line1` and `country` are required whenever an address object is supplied. An all-empty object (`{}`) is rejected outright; send explicit `null` if your intent is to clear the address.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.