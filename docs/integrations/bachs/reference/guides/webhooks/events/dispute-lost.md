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

# dispute.lost

> Occurs when a dispute is decided against you.

Sent when a dispute's status becomes `lost`: the card network decided for the customer. It arrives together with the [`dispute.updated`](https://docs.bachs.io/guides/webhooks/events/dispute-updated) for the same change, and carries the same data. Listen for this event when all you need is the outcome.

Like other events on an account, the account itself receives it on `event_source` `account` or `all`, and a platform receives it for the accounts it owns on `connect` or `all`. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).

```json Event theme={"dark"}
{
  "id": "evt_8d2f6b0a4c9e1f7b3a5d0c2e8f4b6a1d",
  "type": "dispute.lost",
  "created_at": "2026-05-21T09:30:12.418000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "dispute_id": "dsp_4b8e1f0c2a9d7e3b5f61",
    "charge_id": "ch_9f4c1d2e7b6a4f8e9c0d1a2b3c4d5e6f",
    "amount": "120.00",
    "currency": "USD",
    "status": "lost",
    "reason": "product_not_received",
    "reason_description": "Merchandise/Services Not Received (Visa 13.1)",
    "inquiry": false,
    "network_reason_code": "13.1",
    "is_response_editable": false,
    "response_deadline_at": "2026-05-08T23:59:59+00:00",
    "created_at": "2026-04-27T12:00:00+00:00",
    "updated_at": "2026-05-21T09:30:11+00:00",
    "charge_amount": "120.00",
    "charge_currency": "USD"
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `dispute.lost`.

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

Always `lost` on this event.

**data.reason** `string | null`

The reason the customer gave, from our list: `fraudulent`, `unrecognized`, `declined_authorization`, `product_not_received`, `product_unacceptable`, `subscription_canceled`, `credit_not_processed`, `duplicate`, `processing_error`, `documentation_request`, `bank_cannot_process` or `other`.

**data.reason\_description** `string | null`

The card network's own name for the claim, with the network and its code, such as `Other Fraud-Card Absent Environment (Visa 10.4)`. `null` when we do not know the code.

**data.inquiry** `boolean`

`true` when this was an inquiry: the customer's bank asked questions before filing a chargeback.

**data.network\_reason\_code** `string | null`

The card network's reason code, such as `10.4` (Visa) or `4837` (Mastercard).

**data.is\_response\_editable** `boolean`

Whether you can still submit or change evidence.

**data.response\_deadline\_at** `string | null`

When your evidence was due, in UTC.

**data.created\_at** `string | null`

When the dispute was created, in UTC.

**data.updated\_at** `string | null`

When the dispute was last updated, in UTC.

**data.charge\_amount** `string | null`

The charge's full amount, as a decimal string in `data.charge_currency`. A dispute can cover less than the full charge, so this is not always equal to `data.amount`.

**data.charge\_currency** `string | null`

The charge's currency, as an ISO 4217 code.

## When it fires

* When an open dispute's status changes to `lost`. You receive `dispute.updated` and `dispute.lost` for the same change.
* When we first hear of a dispute that is already lost. You receive `dispute.created` and `dispute.lost`.

It is sent once per dispute. A dispute that ends as `closed` or `prevented` sends neither [`dispute.won`](https://docs.bachs.io/guides/webhooks/events/dispute-won) nor `dispute.lost`, only `dispute.updated`.

## What to do on receipt

Mark the dispute as lost in your system. If the payment paid for access or a subscription, decide whether to end it, since the customer has the money back. For what happens to the disputed amount and the dispute fee, see [Handle disputes](https://docs.bachs.io/guides/disputes/overview.md).

## Related

* [dispute.won](https://docs.bachs.io/guides/webhooks/events/dispute-won.md)
* [dispute.updated](https://docs.bachs.io/guides/webhooks/events/dispute-updated.md)
* [Handle disputes](https://docs.bachs.io/guides/disputes/overview.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.