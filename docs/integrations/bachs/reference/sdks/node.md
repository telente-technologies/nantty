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

# Node.js and TypeScript SDK

> Install @bachs/sdk, create a client, send requests, walk lists, handle errors and uncertain writes, and verify webhook signatures from a Node.js server.

`@bachs/sdk` is the official Bachs library for Node.js and TypeScript servers. It sends authenticated requests, checks and types the responses, retries reads safely, and verifies webhook signatures.

It runs on your server only. Keep your secret API key out of browser code.

## Install

You need Node.js 22 or later.

```bash npm theme={"dark"}
npm install @bachs/sdk
```

```bash pnpm theme={"dark"}
pnpm add @bachs/sdk
```

```bash yarn theme={"dark"}
yarn add @bachs/sdk
```

The package has no runtime dependencies and ships its own TypeScript types. It works with both `import` and `require`.

## Create a client

Create one client and reuse it. Pass your secret key.

```ts lib/bachs.ts theme={"dark"}
import { Bachs } from "@bachs/sdk";

export const bachs = new Bachs({ apiKey: process.env.BACHS_API_KEY });
```

The key decides the environment. A key that starts with `sk_sandbox_` sends requests to `https://sandbox-api.bachs.io`, and a key that starts with `sk_live_` sends them to `https://api.bachs.io`. `bachs.environment` tells you which one is in use. See [API keys and authentication](https://docs.bachs.io/authentication.md).

You can pass `environment` as well. If it contradicts the key, for example `"production"` with a sandbox key, the constructor throws `BachsConfigError` instead of sending the key to the wrong host. A key with another prefix needs `environment` set.

Creating a client sends no request, so an invalid key shows up on your first call.

| Option | Type | Default | Description |
| - | - | - | - |
| `apiKey` | `string` | Required | Your secret API key. |
| `environment` | `"sandbox"` \| `"production"` | Detected from the key | Which Bachs environment to call. Must match the key. |
| `baseURL` | `string` | Set by the environment | Send requests to another host, such as a proxy or a local test server. |
| `timeoutMs` | `number` | `30000` | Time allowed for a whole operation, including retries and reading the response. |
| `maxRetries` | `number` | `2` | Extra attempts for reads. Writes are never retried. |
| `logger` | `BachsLogger` | `console.warn` for warnings | Where log lines go. See [Logging](#logging). |
| `logLevel` | `"debug"` \| `"info"` \| `"warn"` \| `"off"` | `BACHS_LOG`, else `"warn"` | The lowest level to log. |

## Send requests

Each resource on the client maps to a group of API endpoints. Methods follow one pattern:

* **Create:** `create(input, options?)`
* **Retrieve:** `get(id, options?)`
* **List:** `list(filters?, options?)` for one page, `listAll(filters?, options?)` for every item

```ts theme={"dark"}
const product = await bachs.products.create(
  {
    name: "Pro Plan",
    price: { currency: "USD", amount: "12.00" },
    billing_cycle: { interval: "month", frequency: 1 },
  },
  { idempotencyKey: `product-pro-monthly` },
);

const checkout = await bachs.checkoutSessions.create(
  {
    product_cart: [{ product_id: product.id }],
    customer: { email: "ada@example.com", name: "Ada Obi" },
    success_url: "https://your-app.example/success",
  },
  { idempotencyKey: `checkout-${order.id}` },
);

// Redirect the customer to checkout.checkout_url.
```

Request and response fields use the same names as the API, in snake\_case, so the [API reference](https://docs.bachs.io/api-reference/overview.md) describes them exactly. Money amounts are decimal strings, such as `"12.00"`, never numbers.

## Resources

| Resource | Methods | API reference |
| - | - | - |
| `products` | `create`, `get`, `list`, `listAll` | [Products](https://docs.bachs.io/api-reference/products/object.md) |
| `checkoutSessions` | `create`, `get` | [Checkout sessions](https://docs.bachs.io/api-reference/checkout-sessions/object.md) |
| `payments` | `get`, `list`, `listAll` | [Payments](https://docs.bachs.io/api-reference/payments/object.md) |
| `subscriptions` | `get`, `list`, `listAll`, `cancel` | [Subscriptions](https://docs.bachs.io/api-reference/subscriptions/object.md) |
| `customerPortal` | `createSession(customerId)` | [Customer portal sessions](https://docs.bachs.io/api-reference/customer-sessions/object.md) |
| `balances` | `get` | [Balance](https://docs.bachs.io/api-reference/balance/object.md) |
| `balanceSettings` | `get`, `update` | [Low balance alerts](https://docs.bachs.io/guides/payouts/low-balance-alerts.md) |
| `banks` | `list`, `resolveAccount` | [Payouts](https://docs.bachs.io/guides/payouts/payout-using-api.md) |
| `payoutDestinations` | `create`, `get`, `list`, `listAll` | [Payout destinations](https://docs.bachs.io/api-reference/payout-destinations/object.md) |
| `payoutQuotes` | `create` | [Payouts](https://docs.bachs.io/api-reference/payouts/object.md) |
| `payouts` | `create`, `get`, `list`, `listAll` | [Payouts](https://docs.bachs.io/api-reference/payouts/object.md) |
| `webhooks` | `constructEvent` | [Verify webhooks](#verify-webhooks) |

`subscriptions.cancel(id, input?, options?)` takes `{ cancel_at_period_end: true }` to cancel at the end of the paid period, or `false` to cancel now. See [Manage subscriptions](https://docs.bachs.io/guides/subscriptions/manage.md).

### Not in the SDK yet

Use the API directly for these. You can call it alongside the SDK with the same key.

* Connect: connected accounts, onboarding, direct and destination charges
* Customers, refunds, disputes and conversions
* Updating, archiving or unarchiving products, and changing a subscription's seats or plan
* Virtual accounts, uploads, product groups and account settings

Do not force unsupported fields through a type cast. The SDK only sends what its types describe.

## Lists and pagination

`listAll` walks every page for you. It is an async iterator that fetches each page only when you reach it, so you can stop early without fetching the rest.

```ts theme={"dark"}
for await (const payout of bachs.payouts.listAll({ status_filter: "completed" })) {
  console.log(payout.id, payout.amount);
}
```

It takes the same filters as `list`, except the paging ones: `cursor` for products, `offset` for the rest. Pass `limit` to change the page size it requests.

`list` returns one page, in the same shape as the API response, when you want to page yourself. Products page by cursor, so pass `pagination.next_cursor` as `cursor` to get the next page. Payments, subscriptions, payouts and payout destinations page by `limit` and `offset`. Payout destinations are in `destinations`; the others are in `items`.

```ts theme={"dark"}
const page = await bachs.payouts.list({ limit: 20, offset: 40, status_filter: "completed" });
console.log(page.total, page.items.length);
```

See [Pagination](https://docs.bachs.io/guides/pagination.md).

## Request options

Every method takes an options object as its last argument.

| Option | Applies to | Description |
| - | - | - |
| `idempotencyKey` | Writes | Sent as the `Idempotency-Key` header. Store it with the operation so you can repeat the same write safely. See [Idempotency](https://docs.bachs.io/guides/idempotency.md). |
| `timeoutMs` | All | Overrides the client's `timeoutMs` for this call. |
| `maxRetries` | Reads | Overrides the client's `maxRetries` for this call. |
| `signal` | All | An `AbortSignal` to cancel the call. Cancelling stops waiting; it cannot undo a write Bachs already received. |

## Retries and uncertain writes

**Reads** are retried up to `maxRetries` times after a network failure or an HTTP `429`, `500`, `502`, `503` or `504`. The SDK waits about half a second, then a second, and follows any `Retry-After` header. It stops when the next wait would pass `timeoutMs`.

**Writes** are sent once, even with an idempotency key. A write can reach Bachs and still fail on the way back, for example when the connection drops or the API returns a `5xx`. In those cases the error has `outcomeUnknown: true`: the payment, payout or product may exist.

When a write's outcome is unknown, do not send it again with a new key. Look it up first, for example in your payout history or by retrieving the checkout session. If it does not exist, repeat the write with the **same** idempotency key and the same request.

```ts theme={"dark"}
import { BachsApiError, BachsNetworkError, BachsResponseError } from "@bachs/sdk";

try {
  await bachs.payouts.create(input, { idempotencyKey: operation.key });
} catch (err) {
  const uncertain =
    (err instanceof BachsApiError || err instanceof BachsNetworkError || err instanceof BachsResponseError) &&
    err.outcomeUnknown;

  if (uncertain) {
    await markForReconciliation(operation);
  } else {
    throw err;
  }
}
```

## Errors

Every SDK error extends `BachsError`. An API error carries two different codes, so they have two different names:

* `statusCode` is the **HTTP status code**, a number such as `404`. See [HTTP status codes](https://docs.bachs.io/errors.md#http-status-codes).
* `errorCode` is the **Bachs error code** from the response body, a string such as `"NOT_FOUND"`. Branch on it; it is stable. See the [Error Reference](https://docs.bachs.io/api-reference/error-reference.md).

| Error | When | Useful fields |
| - | - | - |
| `BachsApiError` | The API returned an error response. | `statusCode`, `errorCode`, `fieldErrors`, `requestId`, `retryAfter`, `outcomeUnknown`, `body` |
| `BachsNetworkError` | The request or response failed in transit. | `outcomeUnknown`, `responseStatusCode`, `cause` |
| `BachsTimeoutError` | The call ran past `timeoutMs`. Extends `BachsNetworkError`. | Same as `BachsNetworkError` |
| `BachsAbortError` | Your `signal` cancelled the call. Extends `BachsNetworkError`. | Same as `BachsNetworkError` |
| `BachsResponseError` | The API returned success, but the body was not the expected shape. | `statusCode`, `requestId`, `outcomeUnknown`, `body` |
| `BachsConfigError` | The client or a request was set up wrongly, such as an `environment` that does not match the key. Nothing was sent. | `message` |
| `BachsWebhookError` | A webhook failed signature or format checks. | `message` |

```ts theme={"dark"}
import { BachsApiError } from "@bachs/sdk";

try {
  await bachs.checkoutSessions.get(checkoutId);
} catch (err) {
  if (err instanceof BachsApiError && err.statusCode === 404) {
    return null;
  }
  if (err instanceof BachsApiError && err.errorCode === "VALIDATION_ERROR") {
    console.error(err.fieldErrors);
  }
  throw err;
}
```

`fieldErrors` is the `errors` array from the body, listing problems with individual fields. `responseStatusCode` on a network error is the HTTP status code when the response headers arrived before the failure. Include `requestId` when you contact support.

Error bodies and customer portal URLs can contain personal data or credentials. Do not log them in full.

## Logging

The SDK logs through the `logger` option: any object with `debug`, `info`, `warn` and `error` methods, such as `console` or a pino logger. Without one, warnings go to `console.warn` and nothing else is printed.

```ts theme={"dark"}
const bachs = new Bachs({ apiKey: process.env.BACHS_API_KEY, logger: console, logLevel: "info" });
```

`logLevel`, or the `BACHS_LOG` environment variable, sets the lowest level: `debug`, `info`, `warn` or `off`. The default is `warn`.

| Level | What is logged |
| - | - |
| `warn` | A key with an unrecognised prefix, and a read that used up its retry budget. |
| `info` | The environment in use, once per client. |
| `debug` | Each request's method, path, status code, duration, attempt number and request ID. |

The API key, request and response bodies, customer portal URLs and webhook secrets are never logged at any level.

## Verify webhooks

`webhooks.constructEvent` checks the signature on a delivery and returns the event. Pass the raw request body, before any JSON parsing, the request headers, and your endpoint's signing secret. The signing secret is not your API key.

```ts app/api/webhooks/bachs/route.ts theme={"dark"}
import { webhooks, BachsWebhookError } from "@bachs/sdk";

export async function POST(request: Request) {
  const body = await request.text();

  let event;
  try {
    event = webhooks.constructEvent(body, request.headers, process.env.BACHS_WEBHOOK_SECRET!);
  } catch (err) {
    if (err instanceof BachsWebhookError) {
      return new Response("Invalid signature", { status: 400 });
    }
    throw err;
  }

  // Record event.id durably before acting, so a redelivery is not processed twice.
  await handleEvent(event);

  return new Response(null, { status: 200 });
}
```

It checks `X-Bachs-Signature-V2`, accepts any matching signature while you [rotate a secret](https://docs.bachs.io/guides/webhooks/overview.md#rotating-a-signing-secret), and rejects deliveries more than 300 seconds old or ahead. Change the window with a fourth argument, `{ toleranceSeconds }`. You can call it without a client, or as `bachs.webhooks.constructEvent`.

It does not deduplicate events or run your handlers. Your app stores processed event IDs and returns a `5xx` when handling fails, so Bachs retries. See [Webhooks](https://docs.bachs.io/guides/webhooks/overview.md).

## TypeScript

Request and response types are exported from the package:

```ts theme={"dark"}
import type { BachsOptions, BachsLogger, CreateProductRequest, ProductResponse, WriteRequestOptions } from "@bachs/sdk";
```

Responses are checked at runtime against the fields the types promise. Fields the API adds later are kept on the object as `unknown`, so a new field never breaks your build.

## Source code

The SDK is open source under the MIT license.

* [GitHub repository](https://github.com/bachsdev/bachs-node): source, issues and the full README
* [npm package](https://www.npmjs.com/package/@bachs/sdk)
* [Changelog](https://github.com/bachsdev/bachs-node/blob/main/CHANGELOG.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.