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

# Success responses

> The shape and status code of a successful Bachs API response, for single objects and lists.

When a request succeeds, the Bachs API returns the resource directly with a `2xx` status code. Objects are returned flat, without a wrapper. List endpoints return an `items` array alongside a `pagination` object.

For error responses, see [Errors](https://docs.bachs.io/errors.md).

## Status codes

| Action | Method | Status | Body |
| - | - | - | - |
| Create a resource | `POST` | `201` | The created object, including generated fields. |
| Retrieve a resource | `GET` | `200` | The requested object. |
| List resources | `GET` | `200` | An `items` array and a `pagination` object. |
| Update a resource | `PATCH` | `200` | The updated object, including unchanged fields. |
| Delete a resource | `DELETE` | `204` | Empty. No body is returned. |

## Single object

A retrieve, create, or update returns the object at the top level. Read its fields directly, with no wrapper to unpack.

```json theme={"dark"}
{
  "id": "prod_5568ed9ab9d04dd7a31d",
  "name": "Pro plan",
  "status": "active",
  "created_at": "2026-07-13T15:28:39.874Z"
}
```

A `POST` returns `201` with every field of the new object, including any the server generated (`id`, `created_at`) or filled with defaults.

## List

Every list endpoint returns the same shape: an `items` array of objects and a `pagination` object. The array is always named `items`, never the resource name.

```json theme={"dark"}
{
  "items": [
    {
      "id": "cust_a1b2c3d4e5f6",
      "email": "ada@example.com",
      "name": "Ada Lovelace",
      "created_at": "2026-07-13T14:00:00.000Z"
    }
  ],
  "pagination": {
    "next_cursor": "cur_20",
    "prev_cursor": null,
    "has_more": true,
    "limit": 20,
    "offset": 0,
    "returned": 1,
    "total": 47
  }
}
```

Each entry in `items` is the same object shape returned by that resource's retrieve endpoint. See [Pagination](https://docs.bachs.io/guides/pagination.md) for how to page through results.

## Delete

A successful `DELETE` returns `204 No Content` with an empty body. There is nothing to parse. Treat the `204` status itself as confirmation.

[Removing a connected account](https://docs.bachs.io/connect/guides/remove-an-account.md) is an exception. It returns `200` with the closure result, including on a retry. The account and its financial history are retained.

## Request ID

Every response, success or error, includes an `x-request-id` header. Log it, and include it when you contact support. See [Errors](https://docs.bachs.io/errors.md#request-id) for details.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.