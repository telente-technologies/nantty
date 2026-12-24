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

# API Standards

> The conventions every Bachs API endpoint follows: authentication, request and response format, HTTP status codes, and query parameters.

The Bachs API is organized around REST. It uses predictable resource-oriented URLs, accepts and returns JSON, and relies on standard HTTP verbs and status codes. Every endpoint in this reference follows the conventions on this page, so you only need to learn them once.

## Base URL

All requests go to a versioned base URL. The current version is `v1`.

| Environment | Base URL |
| - | - |
| Production | `https://api.bachs.io` |
| Sandbox | `https://sandbox-api.bachs.io` |

The sandbox is fully isolated from production. Data, keys, and charges created there never affect real money. See [Sandbox](https://docs.bachs.io/integrate/sandbox.md).

## Authentication

Every request must include your secret key in the `Authorization` header as a Bearer token.

```http theme={"dark"}
Authorization: Bearer sk_live_...
```

Use `sk_sandbox_...` keys against the sandbox base URL and `sk_live_...` keys against production. Keys are scoped: a key can only call the endpoints its scopes permit. A request with a missing or invalid key returns `401`; a valid key without the required scope returns `403`. See [API keys and authentication](https://docs.bachs.io/authentication.md) and [Permissions](https://docs.bachs.io/api-reference/permissions.md).

> [!WARNING]
>
> Never expose secret keys in client-side code, public repositories, or logs. Rotate a key immediately if it is compromised.

## Request format

Send request bodies as JSON with a `Content-Type: application/json` header. Set `Accept: application/json` to receive JSON responses.

```bash theme={"dark"}
curl https://api.bachs.io/v1/products \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -H "Accept: application/json" \
  -d '{ "name": "Pro plan", "price": { "price_type": "fixed", "amount": "10.00", "currency": "USD" } }'
```

A few conventions hold across every endpoint:

* **Money is a decimal string.** Amounts are sent and returned as strings with two decimal places in the currency's major unit: `"29.00"` for \$29.00, `"75000.00"` for ₦75,000.00. Never send a number, and never use minor units (cents).
* **Timestamps are ISO 8601.** All dates and times are UTC strings, e.g. `"2026-04-27T12:00:00Z"`.
* **IDs are prefixed strings.** Every resource ID carries a type prefix, e.g. `prod_...` for products, `cust_...` for customers, `chk_...` for checkout sessions. Treat IDs as opaque; do not parse them.

## Response format

Successful responses return a JSON object with an HTTP `2xx` status. Single-resource endpoints return the resource object directly. Endpoints that return a list wrap results in `items` alongside a `pagination` object. See [Success responses](https://docs.bachs.io/api-reference/success-responses.md) and [Pagination](https://docs.bachs.io/guides/pagination.md).

## HTTP status codes

Bachs uses conventional HTTP status codes to indicate the result of a request. In general, `2xx` means success, `4xx` means the request was rejected for a reason you can fix, and `5xx` means something went wrong on our side.

| Code | Meaning |
| - | - |
| `200 OK` | The request succeeded. |
| `201 Created` | A new resource was created. |
| `400 Bad Request` | The request was malformed or a parameter was invalid. Request validation errors (`VALIDATION_ERROR`) may include a field-level `errors` array. |
| `401 Unauthorized` | The API key is missing or invalid. |
| `403 Forbidden` | The key is valid but lacks the required scope. |
| `404 Not Found` | The resource does not exist. |
| `409 Conflict` | The request conflicts with the current state, e.g. a duplicate `reference`. |
| `422 Unprocessable Entity` | The request was well-formed, but a business rule rejected it. |
| `429 Too Many Requests` | You have exceeded your rate limit. See `Retry-After`. |
| `500 Server Error` | Something went wrong on our end. A write may still have taken effect; follow [error recovery](https://docs.bachs.io/errors.md#handling-errors) before repeating it. |

Every `4xx` response carries a machine-readable `error_code` you can branch on. See [Errors](https://docs.bachs.io/errors.md) for the shape and the full [error code reference](https://docs.bachs.io/api-reference/error-reference.md).

## Query parameters

List endpoints accept query parameters to filter and page through results. Parameters are simple key/value pairs appended to the URL.

```bash theme={"dark"}
curl "https://api.bachs.io/v1/products?limit=20&include_archived=true" \
  -H "Authorization: Bearer $BACHS_API_KEY"
```

Common conventions:

* **Pagination.** List endpoints accept a `limit` (max `100`; values above are clamped, not rejected) and page with either a `cursor` or an `offset`, depending on the endpoint. Each endpoint's reference page states its default `limit` and which paging style it uses. See [Pagination](https://docs.bachs.io/guides/pagination.md).
* **Booleans.** Pass `true` or `false`, e.g. `include_archived=true`.
* **Unknown parameters are ignored.** An unrecognized query parameter does not error; it is silently dropped.

## Idempotency

Public `POST` and `PATCH` requests under `/v1/` support an `Idempotency-Key` header. Successful responses are cached for matching retries; a timeout or 5xx still requires outcome reconciliation. `DELETE` is not covered by this middleware. See [Idempotency](https://docs.bachs.io/guides/idempotency.md).

## Rate limits

Requests are rate limited per API key, so each key has its own budget.

| Environment | Limit |
| - | - |
| Production | 500 requests per minute |
| Sandbox | 100 requests per minute |

Every response includes headers describing your current budget:

| Header | Meaning |
| - | - |
| `X-RateLimit-Limit` | The maximum requests allowed in the current window, e.g. `500`. |
| `X-RateLimit-Remaining` | Requests remaining in the current window, e.g. `497`. |
| `X-RateLimit-Reset` | Unix timestamp (in seconds) when the window resets, e.g. `1783976340`. |
| `Retry-After` | On a `429`, the number of seconds to wait before retrying, e.g. `5`. |

If you exceed the limit you receive a `429 Too Many Requests`. Read `Retry-After` and wait that many seconds before retrying.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.