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

# Idempotency

> Use Idempotency-Key on public POST and PATCH requests, and recover uncertain writes without creating a new operation.

Network failures happen. A timeout or server error does not prove that a POST failed before creating a charge, withdrawal, or other resource. An `Idempotency-Key` identifies retries of the same operation so the server can avoid duplicate effects while that key is retained.

***

## How it works

Send an `Idempotency-Key` on a public `POST` or `PATCH` request to a `/v1/` endpoint. Use one key for one business operation and persist it before submitting the request. A retry of that operation uses the same key, API key, acting account, method, path and body.

1. Bachs executes the first request.
2. A successful JSON response is cached for 24 hours from when it is stored.
3. A matching retry returns the cached body and status without running the handler again. Reading a cached response does not extend its lifetime.

> [!WARNING]
>
> A timeout or 5xx leaves a write's outcome uncertain. Only successful responses are cached, so the absence of a cached response does not prove that a write had no effect. Check the operation's state before repeating it or creating a replacement with a new key. See [Handling errors](https://docs.bachs.io/errors.md#handling-errors).

***

## Using the header

```bash theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/checkout-sessions \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Idempotency-Key: checkout-order-12345" \
  -H "Content-Type: application/json" \
  -d '{
    "product_cart": [{ "product_id": "prod_abc123", "quantity": 1 }],
    "success_url": "https://shop.example.com/success"
  }'
```

This is an illustrative sandbox request. Keep its key for retries of this operation; generate a different key for a separate checkout.

***

## Scope and caching

| Property | Value |
| - | - |
| Applies to | Public `POST` and `PATCH` requests under `/v1/` with the header; excludes internal `/v1/i/` routes |
| Other methods | `GET` and `DELETE` are not covered by this middleware |
| Cache duration | 24 hours from storing the successful response; cache hits do not refresh it |
| Cache scope | Per API key and acting account (`X-Account-Id`, when present) |
| Cached on | Successful JSON responses (2xx) |
| Replay | Cached response body and HTTP status; response headers can differ |

A 4xx or 5xx response is not cached by this middleware. Handle validation errors before trying again. For an uncertain write, reconcile its actual state before repeating it; keeping the same key is part of recovery, not proof that every failed exchange is safe to repeat.

If the original request is still running, a retry can return `409 IDEMPOTENCY_IN_PROGRESS`. Wait briefly and retry the same operation with the same key. When a key's response has expired, it no longer protects against a new execution; reconcile before resubmitting an old operation.

***

## Fingerprint mismatch 409

Each idempotency key is bound to the exact request it was first used with (method + path + body). If you reuse a key with a **different request body**, you will receive `409` with `IDEMPOTENCY_CONFLICT`:

```json theme={"dark"}
{
  "detail": "Idempotency-Key was already used with a different request",
  "error_code": "IDEMPOTENCY_CONFLICT"
}
```

This protects against accidentally reusing a key for a different operation. If you receive this error, generate a new unique key for your new request.

***

## Choosing good keys

> [card] Good
>
> Tied to a specific business operation:
>
> * `order_ORD-12345`
> * `withdrawal_2026-05-14_batch-3_item-7`
> * `checkout_usr_abc_session_xyz`

> [card] Avoid
>
> Keys that could collide or repeat:
>
> * Random UUIDs regenerated on each retry (defeats the purpose)
> * Timestamps alone (collide under load)
> * Generic strings like `retry_1`

***

## Recover an uncertain write

* Keep the original operation ID, `Idempotency-Key`, request body and acting account in your records.
* For a timeout or 5xx, retrieve or reconcile the operation. For a withdrawal, use [Get Payout](https://docs.bachs.io/api-reference/payouts/get-payout.md) or [List Payouts](https://docs.bachs.io/api-reference/payouts/list-payouts.md).
* If you confirm a retry is needed, reuse the original key and unchanged request. Follow `Retry-After` on rate-limit errors and wait briefly on `IDEMPOTENCY_IN_PROGRESS`.
* If you cannot establish the outcome, investigate or contact support with the request ID. Do not create a replacement operation with a fresh key solely because the first response was lost.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.