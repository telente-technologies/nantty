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

# Create a portal session

> Mint an authenticated customer portal session and get the URL to redirect your customer to.

In this guide you'll create a [customer portal](https://docs.bachs.io/guides/customer-portal/overview.md) session for a customer and redirect them to it. By the end, a customer who clicks "Manage subscription" in your app lands in the portal already signed in, with no second login.

Create a session at the moment the customer asks for it. Sessions are short-lived, so a URL minted ahead of time and stored is usually dead by the time it's used. Always mint a fresh one per request.

## Prerequisites

* An API key with the `customers:write` scope. See [Permissions](https://docs.bachs.io/api-reference/permissions.md).
* The customer's `customer_id`, prefixed `cust_`. See [Manage customers](https://docs.bachs.io/guides/customers.md).

## Steps

**1. Create the session**

Call `POST /v1/customers/{customer_id}/portal-sessions`. There is no request body: what the customer can do in the portal comes from your portal settings, not from this call.

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/customers/cust_1a2b3c4d5e6f/portal-sessions \
  -H "Authorization: Bearer $BACHS_API_KEY"
```

```ts Node.js theme={"dark"}
const session = await bachs.customerPortal.createSession("cust_1a2b3c4d5e6f");
```

```python Python theme={"dark"}
session = bachs.customer_portal.create_session("cust_1a2b3c4d5e6f")
```

```json Response theme={"dark"}
{
  "id": "psn_9f2c4a7b1d3e",
  "url": "https://portal.bachs.io/s/6Yc0nQpR2vX1sK7fLbA9tE"
}
```

| Field | Type | Description |
| - | - | - |
| `id` | string | The session identifier, prefixed `psn_`. Use it to correlate a session with your own logs. It is not a credential and cannot be exchanged for access. |
| `url` | string | The URL that opens the portal as this customer. It carries the session credential, so it works on any device. |

**2. Redirect the customer**

Send the customer to `url` and nothing else.

```ts Node.js SDK theme={"dark"}
// customerId belongs to the signed-in user, looked up on your server
const { url } = await bachs.customerPortal.createSession(customerId);
return Response.redirect(url, 303);
```

```python Python SDK theme={"dark"}
# customer_id belongs to the signed-in user, looked up on your server
session = bachs.customer_portal.create_session(customer_id)
return redirect(session.url, code=303)  # Flask; use your framework's redirect
```

```js fetch theme={"dark"}
const res = await fetch(
  `https://sandbox-api.bachs.io/v1/customers/${customerId}/portal-sessions`,
  { method: "POST", headers: { Authorization: `Bearer ${process.env.BACHS_API_KEY}` } }
);

const { url } = await res.json();
return Response.redirect(url, 303);
```

The URL signs the customer in, so don't log it or store it.

**3. React to what they do**

The customer's session is now theirs. Anything they change emits the same webhook as the equivalent API call: `customer.subscription.updated` on a plan change or scheduled cancellation, `customer.subscription.deleted` on a cancellation, `invoice.paid` when a recovery payment succeeds.

There is no redirect back to you unless you've set a return URL in your portal settings, and the customer may close the tab at any point. Treat [webhooks](https://docs.bachs.io/guides/webhooks/overview.md) as the only reliable signal that something changed.

## Errors

| Status | `error_code` | Cause | Resolution |
| - | - | - | - |
| `401` | `UNAUTHORIZED` | Missing or invalid API key. | Send a valid key in the `Authorization` header. See [API keys and authentication](https://docs.bachs.io/authentication.md). |
| `403` | `FORBIDDEN` | The key lacks the `customers:write` scope. | Issue a key with the scope, or add it to the existing key. |
| `404` | `NOT_FOUND` | No customer with that ID on your account. | Check the `customer_id`, including that it isn't a customer from your other environment. Sandbox and live customers are separate. |
| `429` | `TOO_MANY_REQUESTS` | You've exceeded your rate limit. | Back off and retry. No session was created. |
| `500` | `INTERNAL_SERVER_ERROR` | Unexpected failure. | Retry once. If it persists, contact support with the response body. |
| `503` | `SERVICE_UNAVAILABLE` | The portal can't issue sessions right now. | Retry once. If it keeps failing, the portal isn't configured for this environment, so contact support rather than retrying in a loop. |

## Next steps

* [Set up the customer portal](https://docs.bachs.io/guides/customer-portal/overview.md) covers what the portal does and how to configure what customers can change.
* [Manage customers](https://docs.bachs.io/guides/customers.md) shows how to create and look up the `customer_id` this endpoint needs.
* [Webhooks](https://docs.bachs.io/guides/webhooks/overview.md) explains how to receive the events a portal action emits.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.