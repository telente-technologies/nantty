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

# Introduction

> The Bachs API: your first request and where to go next.

The Bachs API lets you create products, run checkouts, manage customers and subscriptions, pay out to bank accounts and wallets, and reconcile it all programmatically. It is organized around REST, uses predictable resource-oriented URLs, and returns JSON.

The conventions every endpoint shares are collected in one place:

* [**API Standards**](https://docs.bachs.io/api-reference/api-standards.md): authentication, request and response format, base URLs, status codes, query parameters, and rate limits.
* [**API keys and authentication**](https://docs.bachs.io/authentication.md): create keys and authorize requests with a Bearer token.
* [**Errors**](https://docs.bachs.io/errors.md): the error object and how to handle failures.
* [**Sandbox**](https://docs.bachs.io/integrate/sandbox.md): test your integration without moving real funds.

## Your first request

Authenticate with your secret key in the `Authorization` header and call any endpoint. Use the sandbox base URL (`https://sandbox-api.bachs.io`) while you build, and the production base URL (`https://api.bachs.io`) when you go live. This lists your products:

```bash Sandbox theme={"dark"}
curl https://sandbox-api.bachs.io/v1/products \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Accept: application/json"
```

```bash Production theme={"dark"}
curl https://api.bachs.io/v1/products \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Accept: application/json"
```

Use `sk_sandbox_...` keys against the sandbox and `sk_live_...` keys against production. See [API keys and authentication](https://docs.bachs.io/authentication.md) to create and manage keys, and [API Standards](https://docs.bachs.io/api-reference/api-standards.md#base-url) for the full base-URL reference.

## Next steps

* [**Create a product**](https://docs.bachs.io/api-reference/products/object.md): define your billing catalog with fixed, free, or custom pricing.
* [**Start a checkout**](https://docs.bachs.io/guides/checkout/checkout-sessions.md): create a hosted checkout and get paid.
* [**Pay someone out**](https://docs.bachs.io/guides/payouts/payout-using-api.md): send money to a bank account or wallet, in two calls.
* [**Permissions**](https://docs.bachs.io/api-reference/permissions.md): scopes and what each key can access.
* [**Pagination**](https://docs.bachs.io/guides/pagination.md): page through list endpoints.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.