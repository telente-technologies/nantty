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

# Pagination

> List endpoints return results in pages. Use the cursor to walk from one page to the next.

List endpoints return a page of results at a time. Each response has an `items` array and a `pagination` object that tells you whether more results exist and how to fetch them.

## Response shape

Every list endpoint returns the same shape.

```json theme={"dark"}
{
  "items": [],
  "pagination": {
    "next_cursor": "cur_20",
    "prev_cursor": null,
    "has_more": true,
    "limit": 20,
    "offset": 0,
    "returned": 20,
    "total": 47
  }
}
```

**next\_cursor** `string | null`

Pass as `cursor` on your next request to fetch the following page. `null` on the last page.

**prev\_cursor** `string | null`

Pass as `cursor` to fetch the previous page. `null` on the first page.

**has\_more** `boolean`

`true` when more results exist beyond this page.

**limit** `integer`

The page size actually applied, after clamping to the maximum.

**offset** `integer`

The record offset this page starts from.

**returned** `integer`

The number of items in this page. May be less than `limit` on the last page.

**total** `integer`

The total number of records matching the query.

## Request parameters

| Parameter | Type | Default | Description |
| - | - | - | - |
| `limit` | integer | 20 | Page size. Values above 100 are clamped to 100. |
| `cursor` | string | none | A `next_cursor` or `prev_cursor` from a previous response. Takes precedence over `offset`. |
| `offset` | integer | 0 | Record offset to start from. Ignored when `cursor` is set. |

> [!NOTE]
>
> `limit` is clamped, not rejected. A `limit` above 100 returns 100 results rather than an error.

## Walking through pages

With an official SDK, `listAll` in [Node.js](https://docs.bachs.io/sdks/node.md#lists-and-pagination) or `list_all` in [Python](https://docs.bachs.io/sdks/python.md#lists-and-pagination) walks every page for you and fetches each page only as you reach it. The examples below call the API directly.

Start with no cursor, then pass `next_cursor` on each request until `has_more` is `false`.

```python Python theme={"dark"}
import requests

API_KEY = "sk_sandbox_..."
BASE_URL = "https://api.bachs.io"

cursor = None
while True:
    params = {"limit": 20}
    if cursor:
        params["cursor"] = cursor

    page = requests.get(
        f"{BASE_URL}/v1/customers",
        headers={"Authorization": f"Bearer {API_KEY}"},
        params=params,
    ).json()

    for customer in page["items"]:
        print(customer["customer_id"])

    if not page["pagination"]["has_more"]:
        break
    cursor = page["pagination"]["next_cursor"]
```

```javascript Node.js theme={"dark"}
const API_KEY = "sk_sandbox_...";
const BASE_URL = "https://api.bachs.io";

let cursor = null;
const all = [];

while (true) {
  const params = new URLSearchParams({ limit: "20" });
  if (cursor) params.set("cursor", cursor);

  const page = await fetch(`${BASE_URL}/v1/customers?${params}`, {
    headers: { Authorization: `Bearer ${API_KEY}` },
  }).then((r) => r.json());

  all.push(...page.items);

  if (!page.pagination.has_more) break;
  cursor = page.pagination.next_cursor;
}
```

## Cursors

Cursors are opaque tokens returned by the API. Do not build them or read meaning from their value. Always use the `next_cursor` and `prev_cursor` from a response.

Passing a malformed cursor returns a `400` with `error_code` `BAD_REQUEST`.

```json theme={"dark"}
{
  "detail": "Invalid cursor format. Expected 'cur_<offset>'.",
  "error_code": "BAD_REQUEST",
  "doc_url": "https://docs.bachs.io/api-reference/error-reference#general"
}
```

## Tips

* Check `has_more` to decide whether to continue, rather than comparing `returned` to `limit`.
* Store `next_cursor` between requests instead of computing offsets yourself.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.