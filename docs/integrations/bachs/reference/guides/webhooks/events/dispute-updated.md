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

# dispute.updated

> Occurs when a dispute's status changes. Saving or submitting evidence does not send this event.

Sent when a dispute's `status` changes. When the new status is `won` or `lost`, [`dispute.won`](https://docs.bachs.io/guides/webhooks/events/dispute-won) or [`dispute.lost`](https://docs.bachs.io/guides/webhooks/events/dispute-lost) follows with the same data. Listen for those when all you need is the outcome.

Like other events on an account, the account itself receives it on `event_source` `account` or `all`, and a platform receives it for the accounts it owns on `connect` or `all`. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).

```json Event theme={"dark"}
{
  "id": "evt_8d3a6f1c4e9b2d7a5f0c8e3b1a6d4f9c",
  "type": "dispute.updated",
  "created_at": "2026-05-02T08:15:41.377000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "dispute_id": "dsp_3Hq8XvN2kLp7RtYc",
    "charge_id": "ch_9f4c1d2e7b6a4f8e9c0d1a2b3c4d5e6f",
    "amount": "120.00",
    "currency": "USD",
    "status": "under_review",
    "reason": "fraudulent",
    "reason_description": "Other Fraud-Card Absent Environment (Visa 10.4)",
    "inquiry": false,
    "network_reason_code": "10.4",
    "is_response_editable": false,
    "response_deadline_at": "2026-05-08T23:59:59+00:00",
    "created_at": "2026-04-27T12:00:00+00:00",
    "updated_at": "2026-05-02T08:15:40+00:00",
    "charge_amount": "120.00",
    "charge_currency": "USD"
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

The account that took the disputed payment. On a connected account's payment, this is the connected account, not your platform.

**account** `string`

The same account id, repeated at the top level. Present only when the account has a parent. This is how a platform tells which of its accounts the event concerns.

**data.dispute\_id** `string`

The dispute's ID, prefixed `dsp_`.

**data.charge\_id** `string | null`

The disputed charge.

**data.amount** `string`

The disputed amount, as a decimal string in `data.currency`.

**data.currency** `string`

The dispute currency, as an ISO 4217 code.

**data.status** `string`

The dispute's new status: `needs_response`, `under_review`, `won`, `lost`, `closed` or `prevented`.

**data.reason** `string | null`

The reason the customer gave, from our list: `fraudulent`, `unrecognized`, `declined_authorization`, `product_not_received`, `product_unacceptable`, `subscription_canceled`, `credit_not_processed`, `duplicate`, `processing_error`, `documentation_request`, `bank_cannot_process` or `other`. A reason we do not recognise arrives as `other`. See [Dispute reasons](https://docs.bachs.io/guides/disputes/overview.md#dispute-reasons).

**data.reason\_description** `string | null`

The card network's own name for the claim, with the network and its code, such as `Other Fraud-Card Absent Environment (Visa 10.4)`. `null` when we do not know the code.

**data.inquiry** `boolean`

`true` while the customer's bank is only asking questions and has not filed a chargeback. It becomes `false` if the bank opens a full dispute. An inquiry never counts toward your dispute rate.

**data.network\_reason\_code** `string | null`

The card network's reason code, such as `10.4` (Visa) or `4837` (Mastercard).

**data.is\_response\_editable** `boolean`

Whether you can still submit or change evidence. It is `false` once you submit evidence, and whenever the status is not `needs_response`.

**data.response\_deadline\_at** `string | null`

When your evidence is due, in UTC. It can move earlier, and no event is sent when it does.

**data.created\_at** `string | null`

When the dispute was created, in UTC.

**data.updated\_at** `string | null`

When the dispute was last updated, in UTC.

**data.charge\_amount** `string | null`

The charge's full amount, as a decimal string in `data.charge_currency`. A dispute can cover less than the full charge, so this is not always equal to `data.amount`.

**data.charge\_currency** `string | null`

The charge's currency, as an ISO 4217 code.

## When it fires

Only when `status` changes. It is not sent when:

* you save or submit evidence,
* `response_deadline_at` moves,
* an inquiry becomes a full dispute and the status stays `needs_response`. `inquiry` changes to `false` without an event.

Read the dispute with [Get Dispute](https://docs.bachs.io/api-reference/disputes/get-dispute.md) to see those changes.

A dispute that ends as `closed` or `prevented` sends only this event, with no `dispute.won` or `dispute.lost`.

## Related

* [dispute.created](https://docs.bachs.io/guides/webhooks/events/dispute-created.md)
* [dispute.won](https://docs.bachs.io/guides/webhooks/events/dispute-won.md)
* [dispute.lost](https://docs.bachs.io/guides/webhooks/events/dispute-lost.md)
* [Handle disputes](https://docs.bachs.io/guides/disputes/overview.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.