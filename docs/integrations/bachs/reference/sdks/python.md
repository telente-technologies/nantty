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

# Python SDK

> Install bachs, create a sync or async client, send requests, walk lists, handle errors and uncertain writes, and verify webhook signatures from a Python server.

`bachs` is the official Bachs library for Python servers. It sends authenticated requests, checks and types the responses, retries reads safely, and verifies webhook signatures. It has a sync client, `Bachs`, and an async client, `AsyncBachs`, with the same methods.

It runs on your server only. Keep your secret API key out of browser and mobile code.

## Install

You need Python 3.10 or later.

```bash pip theme={"dark"}
pip install bachs
```

```bash uv theme={"dark"}
uv add bachs
```

```bash Poetry theme={"dark"}
poetry add bachs
```

The package is built on [`httpx`](https://www.python-httpx.org/) and ships type hints for mypy and Pyright.

## Create a client

Create one client and reuse it. Pass your secret key.

```python Sync theme={"dark"}
import os
from bachs import Bachs

bachs = Bachs(api_key=os.environ["BACHS_API_KEY"])
```

```python Async theme={"dark"}
import os
from bachs import AsyncBachs

bachs = AsyncBachs(api_key=os.environ["BACHS_API_KEY"])
```

The key decides the environment. A key that starts with `sk_sandbox_` sends requests to `https://sandbox-api.bachs.io`, and a key that starts with `sk_live_` sends them to `https://api.bachs.io`. `bachs.environment` tells you which one is in use. See [API keys and authentication](https://docs.bachs.io/authentication.md).

You can pass `environment` as well. If it contradicts the key, for example `"production"` with a sandbox key, the constructor raises `BachsConfigError` instead of sending the key to the wrong host. A key with another prefix needs `environment` set.

Creating a client sends no request, so an invalid key shows up on your first call.

| Option | Type | Default | Description |
| - | - | - | - |
| `api_key` | `str` | Required | Your secret API key. |
| `environment` | `"sandbox"` \| `"production"` | Detected from the key | Which Bachs environment to call. Must match the key. |
| `base_url` | `str` | Set by the environment | Send requests to another host, such as a proxy or a local test server. |
| `timeout` | `float` | `30.0` | Seconds allowed for a whole operation, including retries and reading the response. |
| `max_retries` | `int` | `2` | Extra attempts for reads. Writes are never retried. |
| `http_client` | `httpx.Client` or `httpx.AsyncClient` | Created for you | Your own `httpx` client, for example to use a proxy. You close it yourself. |

To release connections when you are done, use the client as a context manager (`with Bachs(...) as bachs:` or `async with AsyncBachs(...) as bachs:`), or call `bachs.close()` or `await bachs.aclose()`.

## Send requests

Each resource on the client maps to a group of API endpoints. Request fields are keyword arguments, and methods follow one pattern:

* **Create:** `create(*, fields..., idempotency_key=None, timeout=None)`
* **Retrieve:** `get(id, *, timeout=None, max_retries=None)`
* **List:** `list(*, filters..., timeout=None, max_retries=None)` for one page, `list_all(*, filters...)` for every item

```python theme={"dark"}
product = bachs.products.create(
    name="Pro Plan",
    price={"currency": "USD", "amount": "12.00"},
    billing_cycle={"interval": "month", "frequency": 1},
    idempotency_key="product-pro-monthly",
)

checkout = bachs.checkout_sessions.create(
    product_cart=[{"product_id": product.id}],
    customer={"email": "ada@example.com", "name": "Ada Obi"},
    success_url="https://your-app.example/success",
    idempotency_key=f"checkout-{order.id}",
)

# Redirect the customer to checkout.checkout_url.
```

With `AsyncBachs`, every method is a coroutine: `await bachs.products.create(...)`.

Fields have the same names as in the API, in snake\_case, so the [API reference](https://docs.bachs.io/api-reference/overview.md) describes them exactly. Money amounts are decimal strings, such as `"12.00"`, never numbers. Nested values, such as a product's `price` or an item in `product_cart`, are dictionaries.

Leaving an optional field out sends nothing for it. Passing `None` sends `null`. The API treats the two differently, and so does the SDK. A field the method does not know is a `TypeError`.

### Responses

Responses are typed objects. Read fields as attributes: `product.id`, `checkout.checkout_url`, `page.items[0].price.amount`. Your editor completes them, and mypy or Pyright reports a misspelled field.

A field the API left out reads as `None`. Fields the API adds later, which this SDK version does not declare yet, are still readable. `.to_dict()` returns the JSON exactly as received, for storing or logging a response.

## Resources

| Resource | Methods | API reference |
| - | - | - |
| `products` | `create`, `get`, `list`, `list_all` | [Products](https://docs.bachs.io/api-reference/products/object.md) |
| `checkout_sessions` | `create`, `get` | [Checkout sessions](https://docs.bachs.io/api-reference/checkout-sessions/object.md) |
| `payments` | `get`, `list`, `list_all` | [Payments](https://docs.bachs.io/api-reference/payments/object.md) |
| `subscriptions` | `get`, `list`, `list_all`, `cancel` | [Subscriptions](https://docs.bachs.io/api-reference/subscriptions/object.md) |
| `customer_portal` | `create_session(customer_id)` | [Customer portal sessions](https://docs.bachs.io/api-reference/customer-sessions/object.md) |
| `balances` | `get` | [Balance](https://docs.bachs.io/api-reference/balance/object.md) |
| `balance_settings` | `get`, `update` | [Low balance alerts](https://docs.bachs.io/guides/payouts/low-balance-alerts.md) |
| `banks` | `list`, `resolve_account` | [Payouts](https://docs.bachs.io/guides/payouts/payout-using-api.md) |
| `payout_destinations` | `create`, `get`, `list`, `list_all` | [Payout destinations](https://docs.bachs.io/api-reference/payout-destinations/object.md) |
| `payout_quotes` | `create` | [Payouts](https://docs.bachs.io/api-reference/payouts/object.md) |
| `payouts` | `create`, `get`, `list`, `list_all` | [Payouts](https://docs.bachs.io/api-reference/payouts/object.md) |
| `webhooks` | `construct_event` | [Verify webhooks](#verify-webhooks) |

`subscriptions.cancel(id, cancel_at_period_end=True)` cancels at the end of the paid period; `cancel_at_period_end=False` cancels now. See [Manage subscriptions](https://docs.bachs.io/guides/subscriptions/manage.md).

### Not in the SDK yet

Use the API directly for these. You can call it alongside the SDK with the same key.

* Connect: connected accounts, onboarding, direct and destination charges
* Customers, refunds, disputes and conversions
* Updating, archiving or unarchiving products, and changing a subscription's seats or plan
* Virtual accounts, uploads, product groups and account settings

A field the SDK does not describe is a `TypeError`, so an unsupported field cannot be sent by accident.

## Lists and pagination

`list_all` walks every page for you. It is an iterator (an async iterator with `AsyncBachs`) that fetches each page only when you reach it, so you can stop early without fetching the rest.

```python Sync theme={"dark"}
for payout in bachs.payouts.list_all(status_filter="completed"):
    print(payout.id, payout.amount)
```

```python Async theme={"dark"}
async for payout in bachs.payouts.list_all(status_filter="completed"):
    print(payout.id, payout.amount)
```

It takes the same filters as `list`, except the paging ones: `cursor` for products, `offset` for the rest. Pass `limit` to change the page size it requests.

`list` returns one page, in the same shape as the API response, when you want to page yourself. Products page by cursor, so pass `pagination.next_cursor` as `cursor` to get the next page. Payments, subscriptions, payouts and payout destinations page by `limit` and `offset`. Payout destinations are in `destinations`; the others are in `items`.

```python theme={"dark"}
page = bachs.payouts.list(limit=20, offset=40, status_filter="completed")
print(page.total, len(page.items))
```

See [Pagination](https://docs.bachs.io/guides/pagination.md).

## Request options

Every method takes these as keyword arguments alongside its fields.

| Option | Applies to | Description |
| - | - | - |
| `idempotency_key` | Writes | Sent as the `Idempotency-Key` header. Store it with the operation so you can repeat the same write safely. See [Idempotency](https://docs.bachs.io/guides/idempotency.md). |
| `timeout` | All | Overrides the client's `timeout` for this call, in seconds. |
| `max_retries` | Reads | Overrides the client's `max_retries` for this call. |

To cancel an `AsyncBachs` call, cancel its task, for example with `asyncio.timeout()` or when your framework drops a disconnected request. The cancellation exception reaches your code as usual. Cancelling stops waiting; it cannot undo a write Bachs already received.

## Retries and uncertain writes

**Reads** are retried up to `max_retries` times after a network failure or an HTTP `429`, `500`, `502`, `503` or `504`. The SDK waits about half a second, then a second, and follows any `Retry-After` header. It stops when the next wait would pass `timeout`.

**Writes** are sent once, even with an idempotency key. A write can reach Bachs and still fail on the way back, for example when the connection drops or the API returns a `5xx`. In those cases the error has `outcome_unknown` set to `True`: the payment, payout or product may exist.

When a write's outcome is unknown, do not send it again with a new key. Look it up first, for example in your payout history or by retrieving the checkout session. If it does not exist, repeat the write with the **same** idempotency key and the same request.

```python theme={"dark"}
from bachs import BachsApiError, BachsNetworkError, BachsResponseError

try:
    bachs.payouts.create(destination=destination_id, amount="50.00", idempotency_key=operation.key)
except (BachsApiError, BachsNetworkError, BachsResponseError) as err:
    if not err.outcome_unknown:
        raise
    mark_for_reconciliation(operation)
```

If you cancel an async write after it was sent, treat its outcome as unknown in the same way.

> [!NOTE]
>
> `AsyncBachs` stops exactly at `timeout`. The sync client can run past it in one case: when the server sends part of a response and then stops, the last network read waits for its own full timeout, so a call can take up to about twice `timeout`. If you need a hard limit, use `AsyncBachs` or set `timeout` to half of your limit.

## Errors

Every SDK error extends `BachsError`. An API error carries two different codes, so they have two different names:

* `status_code` is the **HTTP status code**, a number such as `404`. See [HTTP status codes](https://docs.bachs.io/errors.md#http-status-codes).
* `error_code` is the **Bachs error code** from the response body, a string such as `"NOT_FOUND"`. Branch on it; it is stable. See the [Error Reference](https://docs.bachs.io/api-reference/error-reference.md).

| Error | When | Useful fields |
| - | - | - |
| `BachsApiError` | The API returned an error response. | `status_code`, `error_code`, `field_errors`, `request_id`, `retry_after`, `outcome_unknown`, `body` |
| `BachsNetworkError` | The request or response failed in transit. The original exception is `__cause__`. | `outcome_unknown`, `response_status_code` |
| `BachsTimeoutError` | The call ran past `timeout`. Extends `BachsNetworkError`. | Same as `BachsNetworkError` |
| `BachsResponseError` | The API returned success, but the body was not the expected shape. | `status_code`, `request_id`, `outcome_unknown`, `body` |
| `BachsConfigError` | The client or a request was set up wrongly, such as an `environment` that does not match the key. Nothing was sent. | `str(err)` |
| `BachsWebhookError` | A webhook failed signature or format checks. | `str(err)` |

```python theme={"dark"}
from bachs import BachsApiError

try:
    session = bachs.checkout_sessions.get(checkout_id)
except BachsApiError as err:
    if err.status_code == 404:
        session = None
    elif err.error_code == "VALIDATION_ERROR":
        log.error("invalid request: %s", err.field_errors)
        raise
    else:
        raise
```

`field_errors` is the `errors` array from the body, listing problems with individual fields. `response_status_code` on a network error is the HTTP status code when the response headers arrived before the failure. Include `request_id` when you contact support.

Error bodies and customer portal URLs can contain personal data or credentials. Do not log them in full.

## Logging

The SDK logs through the standard `logging` module under the name `bachs`, with no handler of its own, so your application controls it like any other library logger. Nothing is printed unless you configure logging.

```python theme={"dark"}
import logging

logging.getLogger("bachs").setLevel(logging.INFO)
```

| Level | What is logged |
| - | - |
| `WARNING` | A key with an unrecognised prefix, and a read that used up its retry budget. |
| `INFO` | The environment in use, once per client. |
| `DEBUG` | Each request's method, path, status code, duration, attempt number and request ID. |

The API key, request and response bodies, customer portal URLs and webhook secrets are never logged at any level.

## Verify webhooks

`webhooks.construct_event` checks the signature on a delivery and returns the event. Pass the raw request body, before any JSON parsing, the request headers, and your endpoint's signing secret. The signing secret is not your API key.

```python FastAPI theme={"dark"}
import os
from fastapi import FastAPI, Request, Response
from bachs import BachsWebhookError, webhooks

app = FastAPI()

@app.post("/webhooks/bachs")
async def bachs_webhook(request: Request) -> Response:
    body = await request.body()
    try:
        event = webhooks.construct_event(body, request.headers, os.environ["BACHS_WEBHOOK_SECRET"])
    except BachsWebhookError:
        return Response("Invalid signature", status_code=400)

    # Record event.id durably before acting, so a redelivery is not processed twice.
    await handle_event(event)
    return Response(status_code=200)
```

```python Flask theme={"dark"}
import os
from flask import Flask, request
from bachs import BachsWebhookError, webhooks

app = Flask(__name__)

@app.post("/webhooks/bachs")
def bachs_webhook():
    try:
        event = webhooks.construct_event(
            request.get_data(), request.headers, os.environ["BACHS_WEBHOOK_SECRET"]
        )
    except BachsWebhookError:
        return "Invalid signature", 400

    # Record event.id durably before acting, so a redelivery is not processed twice.
    handle_event(event)
    return "", 200
```

```python Django theme={"dark"}
import os
from django.http import HttpResponse, HttpResponseBadRequest
from django.views.decorators.csrf import csrf_exempt
from django.views.decorators.http import require_POST
from bachs import BachsWebhookError, webhooks

@csrf_exempt
@require_POST
def bachs_webhook(request):
    try:
        event = webhooks.construct_event(
            request.body, request.headers, os.environ["BACHS_WEBHOOK_SECRET"]
        )
    except BachsWebhookError:
        return HttpResponseBadRequest("Invalid signature")

    # Record event.id durably before acting, so a redelivery is not processed twice.
    handle_event(event)
    return HttpResponse(status=200)
```

It checks `X-Bachs-Signature-V2`, accepts any matching signature while you [rotate a secret](https://docs.bachs.io/guides/webhooks/overview.md#rotating-a-signing-secret), and rejects deliveries more than 300 seconds old or ahead. Change the window with `tolerance=`, in seconds. You can call it without a client, or as `bachs.webhooks.construct_event`. The event is a typed object: `event.id`, `event.type` and `event.data`.

It does not deduplicate events or run your handlers. Your app stores processed event IDs and returns a `5xx` when handling fails, so Bachs retries. See [Webhooks](https://docs.bachs.io/guides/webhooks/overview.md).

## Types

Response types are classes in `bachs.types`, and the shapes of nested request values are `TypedDict`s there:

```python theme={"dark"}
from bachs.types import Payout, PriceInput, Product, WebhookEvent
```

Responses are checked at runtime against the fields their type promises before they are returned. Fields the API adds later stay readable on the object, so a new field never breaks your code.

## Source code

The SDK is open source under the MIT license.

* [GitHub repository](https://github.com/bachsdev/bachs-python): source, issues and the full README
* [PyPI package](https://pypi.org/project/bachs/)
* [Changelog](https://github.com/bachsdev/bachs-python/blob/main/CHANGELOG.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.