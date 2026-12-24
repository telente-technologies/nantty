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

# Inspect request logs

> A full record of every API request your keys have made. Method, path, status code, duration, and the exact request and response bodies.

The **Logs** tab records every API call your keys have made to Bachs. It's the fastest way to diagnose a failed integration, confirm a request actually left your server, or inspect exactly what was sent and returned without instrumenting your own code.

Logs are scoped to your current environment. Sandbox requests only appear in sandbox; live requests only appear in live.

*Image: The Developer portal's Logs tab: a search box above API requests grouped by date, each with its status, method, path and time.*

***

## The log list

Each row in the log is one API request. The list is sorted with the most recent at the top.

| Column | What it shows |
| - | - |
| **Date** | The calendar date the request was made |
| **Status** | The HTTP status code Bachs returned. Green for `2xx`, red for `4xx`/`5xx` |
| **Method + Path** | The HTTP method and endpoint path, e.g. `POST /v1/checkout-sessions` |
| **Time** | The time of day the request was made |

**Search and filter**: Use the search bar to narrow the list by method, path, or status code. Useful when triaging a specific failing endpoint or tracing a particular sequence of requests.

***

## Log details

Click any row to open the full detail panel for that request.

The panel shows:

**Header**: The HTTP method and path at the top, color-coded by method. The exact timestamp and response status with duration appear directly below.

*Image: A request's log detail panel: POST to the checkout sessions endpoint with 200 OK and its duration, the log details including the API key ID, and the request body.*

**Log details**

| Field | Description |
| - | - |
| `Time` | Full timestamp of the request in your local timezone |
| `Duration` | How long Bachs took to respond, in milliseconds |
| `API key ID` | The short identifier of the key that made this request. Links to the matching key in the API Keys tab |
| `Method` | `GET`, `POST`, `PATCH`, `DELETE`, etc. |
| `Path` | The full endpoint path, e.g. `/v1/checkout-sessions` |

**Query params**: Any query string parameters attached to the request, shown as a formatted block.

**Request body**: The exact JSON body your server sent. Formatted and syntax-highlighted. Click the copy icon to paste it directly into a curl command or your API client for reproduction.

**Response body**: The exact JSON Bachs returned. This is the authoritative record of what your server received. Useful when the response your code logged differs from what you expect.

***

## Common uses

**Debugging a `4xx`**: Open the failed request and check the request body against the API reference. The response body typically contains an error message and a machine-readable code. No guessing what was sent.

**Confirming a request was made**: If a payment or webhook isn't behaving as expected, the log confirms whether the API call was received by Bachs at all. If there is no log entry, the request never reached the API.

**Tracing a key**: The `API key ID` field links directly to the key in the API Keys tab. When a key has been rotated or revoked, you can use the log to verify the last request it made before the credential changed.

**Measuring latency**: Duration is logged per request. If your integration has a timeout problem, the log tells you whether the latency is on Bachs's side or your network.

***

> [card] [API Keys](https://docs.bachs.io/developer-portal/api-keys.md)
>
> See which key made each request and manage its permissions.

> [card] [Events](https://docs.bachs.io/developer-portal/events.md)
>
> Inspect the webhook deliveries that followed these API requests.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.