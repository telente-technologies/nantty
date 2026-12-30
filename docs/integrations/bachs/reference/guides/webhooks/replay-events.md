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

# Replay webhook events

> Create a new outbound delivery attempt for a previously generated webhook event.

Use this when your endpoint missed an event or returned a non-`2xx` response and you want Bachs to deliver the event again.

***

## When to use this endpoint

Replay webhooks when:

* Your endpoint was temporarily unavailable during earlier delivery attempts.
* You fixed signature verification or payload handling and need a resend.
* You need to re-drive downstream processing for a specific event.

***

## Request

### Method & Path

```text theme={"dark"}
POST /v1/webhooks/replay
```

### Required headers

| Header | Required | Description |
| - | - | - |
| `Authorization` | Yes | API key bearer token or dashboard bearer token. |
| `Content-Type` | Yes | Must be `application/json`. |

### Request fields

> [accordion] View request fields
>
> At least one lookup field is required.
>
> **event\_id** `string`
>
> **Required:** No
>
> Replay this exact event ID directly.
>
> **charge\_id** `string`
>
> **Required:** No
>
> Resolve the latest webhook event linked to this charge and replay it.
>
> **reference** `string`
>
> **Required:** No
>
> Resolve checkout by reference, then replay the latest event for the linked charge.

### Resolution priority

When multiple fields are provided, replay resolution behaves as:

1. `event_id` (direct event lookup)
2. `charge_id`
3. `reference`

### Request example

```json theme={"dark"}
{
  "event_id": "evt_3ab4e0d5d27445cf8a52ab3d8cb8f0b1"
}
```

***

## Response

### 200 - Success

```json theme={"dark"}
{
  "event_id": "evt_3ab4e0d5d27445cf8a52ab3d8cb8f0b1",
  "attempt_id": "wha_6f1e40f6bdf84c1980e1e1f6407f3f8a",
  "attempt_no": 3,
  "event_type": "collection.failed"
}
```

### Response fields

> [accordion] View response fields
>
> **event\_id** `string`
>
> Webhook event selected for replay.
>
> **attempt\_id** `string`
>
> Newly created delivery attempt ID.
>
> **attempt\_no** `integer`
>
> Attempt sequence number for this event after replay was created.
>
> **event\_type** `string`
>
> Event type associated with the replayed event.

***

## Error responses

> [accordion] 400 · BAD\_REQUEST
>
> **Cause:** No supported lookup field was provided.
>
> **Resolution:** Provide at least one of `event_id`, `charge_id`, `reference`, or `transaction_id`.

> [accordion] 401 · UNAUTHORIZED
>
> **Cause:** Authorization is missing, invalid, or revoked.
>
> **Resolution:** Send a valid bearer credential.

> [accordion] 404 · NOT\_FOUND
>
> **Cause:** No matching webhook event could be resolved for your lookup values.
>
> **Resolution:** Verify IDs/references and retry.

***

## Related pages

* [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md)
* [Event reference](https://docs.bachs.io/guides/webhooks/overview.md#event-reference)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.