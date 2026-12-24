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

# The webhook endpoint object

> A webhook endpoint is a URL Bachs delivers events to, together with the set of events it is subscribed to. Manage endpoints with an API key that has the webhooks scopes, or from your dashboard.

> [!WARNING]
>
> The **signing secret** is returned in the create-endpoint response. To read it again, call `GET /v1/webhooks/endpoints/{endpoint_id}/secret` with an API key that has `webhooks:read`, or view it in the dashboard, which needs permission to manage webhooks. Treat it like a password. If it leaks, [rotate the secret](https://docs.bachs.io/api-reference/webhooks/rotate-an-endpoints-signing-secret.md) to generate a new one.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.