> ## Documentation Index
> Fetch the complete documentation index at: https://docs.bachs.io/llms.txt
> Use this file to discover all available pages before exploring further.

> ## Agent Instructions
> Money is always a decimal string at the currency's precision (for example "29.00"), paired with an ISO 4217 currency field. Never use minor units.
> Build against the sandbox first: base URL https://sandbox-api.bachs.io with sk_sandbox_ keys. Production is https://api.bachs.io with sk_live_ keys; going live is a key swap.
> Treat webhooks (for example collection.succeeded) as the source of truth for fulfilment, never client-side events or redirects.
> Subscriptions are created by completing a checkout for a recurring product. There is no direct create-subscription endpoint.
> IDs carry resource prefixes (cust_, prod_, sub_, chk_, inv_, ref_) and timestamps are ISO 8601 UTC.

# dispute.updated

> Occurs when a dispute's status changes on the network side. Saving or submitting evidence does not send this event.

Sent when a dispute progresses. Key off `status` to know whether it was won or lost.

Delivered to endpoints with `event_source` set to `connect` or `all`. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).

```json Event theme={"dark"}
{
  "id": "evt_1a2b3c4d5e6f7g8h",
  "type": "dispute.updated",
  "created_at": "2026-04-27T12:00:00.000000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "account": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "dispute_id": "dsp_1a2b3c4d5e",
    "charge_id": "ch_9f4c1d2e7b6a4f8e9c0d1a2b3c4d5e6f",
    "amount": "75000.00",
    "currency": "NGN",
    "status": "under_review",
    "is_response_editable": true,
    "reason": "fraudulent",
    "response_deadline_at": "2026-05-10T00:00:00Z",
    "created_at": "2026-04-27T12:00:00Z",
    "updated_at": "2026-04-27T12:00:00Z",
    "charge_amount": "75000.00",
    "charge_currency": "NGN"
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `dispute.updated`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

Whoever the dispute belongs to. On a connected account's charge, this is the account, not your platform.

**account** `string`

The connected account the event is attributed to. Present only on events from a connected account.

**data.dispute\_id** `string`

The dispute's ID.

**data.charge\_id** `string`

The disputed charge.

**data.amount** `string`

The disputed amount, as a decimal string.

**data.currency** `string`

The dispute currency, as an ISO 4217 code.

**data.status** `string`

Dispute status, e.g. `needs_response`, `under_review`, `won`, `lost`, `closed`, `prevented`.

**data.is\_response\_editable** `boolean`

Whether you can still submit or update evidence.

**data.reason** `string | null`

The reason the dispute was raised.

**data.response\_deadline\_at** `string | null`

When your evidence is due, in UTC.

**data.created\_at** `string | null`

When the dispute was created, in UTC.

**data.updated\_at** `string | null`

When the dispute was last updated, in UTC.

**data.charge\_amount** `string | null`

The charge's full amount, as a decimal string in `data.charge_currency`. A dispute can cover less than the full charge when only part of an order is disputed, so this is not always equal to `data.amount`.

**data.charge\_currency** `string | null`

The charge's currency, as an ISO 4217 code.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.