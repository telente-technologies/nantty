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

# The checkout session object

> A checkout session ties one or more products to a customer, provided at creation or collected on the hosted page, and produces a hosted checkout URL. It tracks the customer through payment and, once paid, links to the payment it created.

## `customer` vs `customer_details`

Two fields carry the buyer, and they answer different questions.

* **`customer`** is the customer record behind this checkout: `{ id, email, name }`. It is non-null exactly when a record exists.
* **`customer_details`** is what the buyer supplied: `{ email, name }`. It is present whenever an identity was collected, record or no record.

The same split applies to the [`checkout.completed`](https://docs.bachs.io/guides/webhooks/events/checkout-completed) webhook.

| State | `customer` | `customer_details` |
| - | - | - |
| No identity collected yet | `null` | `null` |
| Customer passed at creation | `cust_` record | `{email, name}` |
| Guest identified on the hosted page, `customer_creation: if_required` (default) | `null` | `{email, name}` |
| Guest identified on the hosted page, `customer_creation: always` | `cust_` record | `{email, name}` |
| Payment link with a fixed price | `null` | `{email, name}` |

Read `customer_details` when you want the buyer's email and name and do not care whether a record backs them. Read `customer` when you need an id you can pass back to the [customers API](https://docs.bachs.io/api-reference/customers/object.md).

See [Whether a guest becomes a customer](https://docs.bachs.io/guides/checkout/checkout-sessions.md#whether-a-guest-becomes-a-customer-customer-creation) for how `customer_creation` decides which row you land on.

> [!NOTE]
>
> `customer_details` is additive. `customer` behaves exactly as it always did, so anything that reads `customer` keeps working. What is new is that a checkout with no customer record behind it used to send no identity at all on completion, and now carries one.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.