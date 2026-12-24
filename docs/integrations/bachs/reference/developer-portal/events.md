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

# Monitor webhook deliveries

> Monitor webhook delivery health per endpoint. Inspect every attempt, see the exact payload delivered, and retry anything that didn't land.

The **Events** tab gives you a real-time view of how Bachs is delivering events to your webhook endpoints. You can see success rates over time, drill into individual delivery attempts, inspect the full JSON payload that was sent, and manually retry any event. No code required.

*Image: The Developer portal's Events tab for one webhook endpoint: the latest delivery attempts, each answered with 204 OK, beside the endpoint's delivery performance.*

***

## Choose an endpoint

The Events tab is scoped to one endpoint at a time. Use the dropdown at the top to switch between your registered webhook destinations. The performance metrics and delivery log below update to reflect only that endpoint's activity.

***

## Delivery performance

The top panel summarizes delivery health for the selected endpoint over the chosen time range.

| Metric | What it measures |
| - | - |
| **Total deliveries** | All delivery attempts made to this endpoint in the period |
| **Successful** | Attempts that received a `2xx` response from your server |
| **Failed** | Attempts where your server returned a non-`2xx` response or timed out |
| **Success rate** | Successful as a percentage of total |

The chart plots successful and failed attempts over time. A rising failed line means your endpoint is returning errors or becoming unreachable. Use it alongside your server logs to triage delivery degradation quickly.

**Time range**: Use the dropdown at the top right of the chart to change the reporting window. The default is the last 7 days.

***

## Endpoint details

The right panel on the Events tab shows the configuration for the selected endpoint at a glance:

* **Name**: The label you gave this destination.
* **URL**: The HTTPS address deliveries are sent to. Click the copy icon to grab it without revealing the full path in your browser history.
* **Events**: The event types this endpoint is subscribed to. The count badge shows how many subscriptions are active.
* **Created At**: When the endpoint was registered.
* **Signing secret**: The HMAC secret used to sign deliveries to this endpoint. Masked by default. Click the eye icon to reveal it or the copy icon to grab it directly. You only see it if your role has permission to manage webhooks.

*Image: A webhook endpoint's details: its name, URL, subscribed events, creation date and masked signing secret, with Rotate secret.*

To rotate the signing secret, click **Rotate secret**. This takes effect immediately. Update your server before rotating if you cannot tolerate a brief verification gap.

***

## Delivery attempts

Below the performance chart, every delivery attempt to the selected endpoint is listed in reverse chronological order.

| Column | What it shows |
| - | - |
| **Date** | When the delivery was attempted |
| **Status** | The HTTP status your server returned, e.g. `204 OK`, `500`, or `timeout` |
| **Event** | The event type that was delivered, e.g. `collection.succeeded` |
| **Event ID** | The unique identifier for this event, prefixed `evt_` |
| **Time** | The time of day the attempt was made |

Click **Refresh** to pull the latest attempts without reloading the page.

***

## Inspect an event

Click any row in the delivery attempts table to open the event detail panel.

The panel shows:

**Delivery status**: The HTTP response code your server returned for this attempt, shown with color coding. Green means success, red means failure.

*Image: A delivery's event detail panel: the event ID, when it was attempted, its 204 OK status with Retry, the event type and callback URL, and the JSON payload delivered.*

**Event details**

| Field | Description |
| - | - |
| `Event type` | The event category, e.g. `checkout.completed` |
| `Provider event ID` | The upstream event identifier from the payment provider, if applicable |
| `Callback URL` | The exact URL this delivery was sent to |

**Payload**: The complete JSON body that was `POST`ed to your endpoint. This is exactly what your server received. Click the copy icon to grab the full payload for use in local testing or debugging.

***

## Retry an event

Click **Retry** on any event detail to re-deliver that event to the endpoint. You need permission to manage webhooks to see this button.

Bachs enqueues a new delivery attempt immediately. The original event payload is sent again, not regenerated. Use this to recover from transient failures, server downtime, or misconfigured handlers without waiting for a new event to fire.

> [!NOTE]
>
> Retry delivers the original payload. If your handler is idempotent (which it should be), retrying is always safe. Check the `id` field in the envelope to deduplicate if needed.

A retry you start is tried once. Nothing is delivered to a disabled endpoint, so [turn it back on](https://docs.bachs.io/guides/webhooks/overview.md#turn-it-back-on) before you retry. For how we retry on our own, see [Retries](https://docs.bachs.io/guides/webhooks/overview.md#retries).

You can also replay events programmatically via the API:

> [card] [Replay Events](https://docs.bachs.io/guides/webhooks/replay-events.md)
>
> Re-deliver any past event to your endpoint via the API.

***

> [card] [Webhooks](https://docs.bachs.io/guides/webhooks/overview.md)
>
> Manage your endpoint destinations and signing secrets.

> [card] [Logs](https://docs.bachs.io/developer-portal/logs.md)
>
> Trace the API requests that triggered these events.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.