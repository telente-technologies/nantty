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

# Developer portal

> Where you manage API keys and webhook endpoints, and inspect every request and delivery.

The Developer portal is where your code meets Bachs. Create and manage API keys, add webhook endpoints, follow every delivery attempt, and read the raw log of every API request, all without leaving the dashboard.

## Open the portal

From any page in the dashboard, click **Developer Portal** at the bottom left of the sidebar.

The portal shows the environment you are in. Keys, endpoints and event history are separate in the sandbox and in live, so switch to the sandbox first when you are building.

*Image: The Developer portal's API keys tab: Create Secret Key above a list of keys with their names, scopes and creation dates.*

## What's in the portal

The portal has four tabs, one for each part of your integration.

| Tab | What it does |
| - | - |
| **API keys** | Create and manage secret keys that authenticate your backend requests to Bachs |
| **Webhook** | Register and configure the HTTPS endpoints Bachs delivers events to |
| **Events** | Monitor delivery attempts per endpoint, inspect payloads, and retry failed deliveries |
| **Logs** | See every API request your keys have made, with full request and response bodies |

> [card] [Manage API keys](https://docs.bachs.io/developer-portal/api-keys.md)
>
> Create scoped keys, rotate them, and revoke what you no longer need.

> [card] [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md)
>
> Register destinations and subscribe to the events that matter to you.

> [card] [Monitor webhook deliveries](https://docs.bachs.io/developer-portal/events.md)
>
> Monitor delivery health and retry any failed or missed event.

> [card] [Inspect request logs](https://docs.bachs.io/developer-portal/logs.md)
>
> Inspect raw API calls: method, path, status, and full request/response bodies.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.