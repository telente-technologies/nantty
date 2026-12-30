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

# Errors

> How the Bachs API reports errors: the error object, HTTP status codes, and how to handle them.

Bachs uses conventional HTTP status codes to indicate the result of a request. A `2xx` code means success. A `4xx` code means the request failed given the information provided, such as a missing field or a declined payment. A `5xx` code means something went wrong on our side; these are rare.

```json Validation (400) theme={"dark"}
{
  "detail": "Missing required field(s): name, price",
  "error_code": "VALIDATION_ERROR",
  "doc_url": "https://docs.bachs.io/api-reference/error-reference#general",
  "errors": [
    { "field": "name", "message": "Field required", "type": "missing" },
    { "field": "price", "message": "Field required", "type": "missing" }
  ]
}
```

```json Not found (404) theme={"dark"}
{
  "detail": "Product not found",
  "error_code": "NOT_FOUND",
  "doc_url": "https://docs.bachs.io/api-reference/error-reference#general"
}
```

```json Unauthorized (401) theme={"dark"}
{
  "detail": "Invalid API key",
  "error_code": "UNAUTHORIZED",
  "doc_url": "https://docs.bachs.io/api-reference/error-reference#general"
}
```

```json Forbidden (403) theme={"dark"}
{
  "detail": "This key does not have the required scope: products:write",
  "error_code": "FORBIDDEN",
  "doc_url": "https://docs.bachs.io/api-reference/error-reference#general"
}
```

## The error object

When a request fails, the API returns a flat error object instead of the resource. Branch on `error_code`, which is stable, rather than on `detail`, which is a human-readable message that may change.

```json theme={"dark"}
{
  "detail": "Product not found",
  "error_code": "NOT_FOUND",
  "doc_url": "https://docs.bachs.io/api-reference/error-reference#general"
}
```

**error\_code** `string` *required*

Stable, machine-readable code. Always present. Look it up in the [Error Reference](https://docs.bachs.io/api-reference/error-reference.md).

**detail** `string` *required*

Human-readable description of what went wrong.

**doc\_url** `string`

Optional link to an entry in the [Error Reference](https://docs.bachs.io/api-reference/error-reference.md). Some errors omit it.

**errors** `array`

Optional field-level details on some validation errors. When present, use each entry's `field` and `message` to help the user correct the input. The example below also includes `type`; some requirement-field errors provide `code` instead. Handle additional entry fields without requiring either one.

**details** `object`

Present on limit errors only. Structured context such as `requested_amount` and `max_allowed_amount`.

### Validation errors

A `VALIDATION_ERROR` returns `400` when the request's shape is wrong, and `422` from some checks on the values. Handle both statuses. It can provide only `detail`, or it can also include `errors[]` with field-level messages. Handle both shapes:

```json theme={"dark"}
{
  "detail": "Missing required field(s): name, price",
  "error_code": "VALIDATION_ERROR",
  "doc_url": "https://docs.bachs.io/api-reference/error-reference#general",
  "errors": [
    { "field": "name", "message": "Field required", "type": "missing" },
    { "field": "price", "message": "Field required", "type": "missing" }
  ]
}
```

```json Fixed price validation (400) theme={"dark"}
{
  "detail": "price: amount is required for a fixed price.",
  "error_code": "VALIDATION_ERROR"
}
```

## HTTP status codes

| Status | Meaning |
| - | - |
| `200` | OK. The request succeeded. |
| `201` | Created. A new resource was created. |
| `204` | No Content. The request succeeded with no body (deletes). |
| `400` | Bad Request. The request was unacceptable, often a missing or invalid parameter. Request validation errors (`VALIDATION_ERROR`) use this status, with field-level `errors[]` when available. |
| `401` | Unauthorized. No valid API key was provided. |
| `403` | Forbidden. The key lacks permission for this action. |
| `404` | Not Found. The resource does not exist in your scope. |
| `409` | Conflict. The request conflicts with the current state, such as a duplicate. |
| `422` | Unprocessable. The request was well-formed, but a business rule rejected it, for example an unsupported checkout currency. Some of these carry `error_code` `VALIDATION_ERROR`. |
| `428` | Precondition Required. A required precondition is missing. |
| `429` | Too Many Requests. You hit the rate limit. Back off and retry. |
| `500`, `502`, `503` | Server Errors. Something went wrong on our side. These are rare. |

> [!NOTE]
>
> For every `error_code` and what to do about it, see the [Error Reference](https://docs.bachs.io/api-reference/error-reference.md).

## Request ID

Every response, success or error, includes an `x-request-id` header.

```http theme={"dark"}
x-request-id: 2f31edcd-0bba-4a89-98b9-533921e42f26
```

Log it, and include it when you contact support. It is the fastest way for us to locate your exact request.

## Handling errors

**1. Branch on error\_code**

Use `error_code`, not `detail` or the HTTP status alone, to drive your logic. It is stable across releases.

**2. Surface validation messages**

For `VALIDATION_ERROR`, show `detail`. If `errors[]` is present, also show each field-level message beside the relevant input.

**3. Resolve uncertain writes**

Back off before retrying a read after `429` or `5xx`. For a write, a timeout or `5xx` does not prove that nothing happened. Keep the same request and [`Idempotency-Key`](https://docs.bachs.io/guides/idempotency) where the endpoint supports it, then follow that endpoint's retrieval or reconciliation guidance. Do not start the same uncertain operation with a new key.

> [!NOTE]
>
> Rate limits and back-off headers (`Retry-After`, `X-RateLimit-Reset`) are documented on [API Standards](https://docs.bachs.io/api-reference/api-standards.md#rate-limits).

## In the SDKs

The official SDKs raise `BachsApiError` for any error response. Its fields are named after what they hold, so the HTTP status code and the Bachs error code are never confused:

| In the response | Node.js | Python | Holds |
| - | - | - | - |
| HTTP status line | `statusCode` | `status_code` | The HTTP status code, a number such as `404`. |
| `error_code` | `errorCode` | `error_code` | The Bachs error code, a string such as `"NOT_FOUND"`. Branch on this one. |
| `detail` | `message` | `str(err)` | The human-readable description. |
| `errors` | `fieldErrors` | `field_errors` | Field-level validation details, when present. |
| `X-Request-Id` header | `requestId` | `request_id` | Quote it when you contact support. |

See [Errors in the Node.js SDK](https://docs.bachs.io/sdks/node.md#errors) and [Errors in the Python SDK](https://docs.bachs.io/sdks/python.md#errors).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.