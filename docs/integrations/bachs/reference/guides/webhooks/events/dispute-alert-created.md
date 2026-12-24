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

# dispute.alert.created

> Occurs when a card network warns that a customer has queried a card payment, before any dispute exists.

Sent when we receive an early dispute warning on one of your card payments. A warning means the customer has questioned the payment with their bank or the card network. No dispute exists yet, and a warning does not always become one. If it does, you also receive [`dispute.created`](https://docs.bachs.io/guides/webhooks/events/dispute-created) later, with its own `dispute_id`.

Like other events on an account, the account itself receives it on `event_source` `account` or `all`, and a platform receives it for the accounts it owns on `connect` or `all`. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).

```json Event theme={"dark"}
{
  "id": "evt_2a7f4c9e1b6d3a8f0e5c7b2d9a4f6e1c",
  "type": "dispute.alert.created",
  "created_at": "2026-04-29T15:42:08.902000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "dispute_alert_id": "dal_6Yq2LmR8tVb3NcXe",
    "charge_id": "ch_9f4c1d2e7b6a4f8e9c0d1a2b3c4d5e6f",
    "alert_type": "dispute",
    "amount": "120.00",
    "currency": "USD",
    "transaction_date": "2026-04-21T10:15:00+00:00",
    "fee_amount": "29.00",
    "fee_currency": "USD",
    "created_at": "2026-04-29T15:42:08+00:00"
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `dispute.alert.created`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

The account that took the payment. On a connected account's payment, this is the connected account, not your platform.

**account** `string`

The same account id, repeated at the top level. Present only when the account has a parent. This is how a platform tells which of its accounts the event concerns.

**data.dispute\_alert\_id** `string`

The warning's ID, prefixed `dal_`.

**data.charge\_id** `string | null`

The card payment the warning is about.

**data.alert\_type** `string`

What kind of warning it is. `dispute`: the customer has queried the payment and may file a dispute. `fraud`: the card's bank reported the payment as possible fraud. `dispute_rdr`: the card network has already refunded the customer through Visa Rapid Dispute Resolution, so the customer has the money back. A type we have not seen before arrives as the card network sends it, so handle unknown values.

**data.amount** `string`

The amount the customer queried, as a decimal string in `data.currency`.

**data.currency** `string`

The currency of the payment, as an ISO 4217 code.

**data.transaction\_date** `string | null`

When the customer paid, in UTC.

**data.fee\_amount** `string | null`

The fee our card processor charged for this warning, as a decimal string in `data.fee_currency`. `null` when the fee was not known yet when the event was sent. Not every warning carries a fee.

**data.fee\_currency** `string | null`

The currency of `data.fee_amount`. It is the currency your payment settles in, which is not always `data.currency`. `null` when `data.fee_amount` is `null`.

**data.created\_at** `string | null`

When we recorded the warning, in UTC.

## When it fires

Once for each warning, when we first receive it. Warnings come only for card payments. A later dispute on the same payment does not send this event again.

## What to do on receipt

* For `dispute` and `fraud`, look at the payment and contact the customer if you can. Treat a warning with the same urgency as a dispute. See [Handle disputes](https://docs.bachs.io/guides/disputes/overview.md).
* For `dispute_rdr`, do not refund the payment. The customer already has the money back, and a second refund pays them twice.

## Related

* [dispute.created](https://docs.bachs.io/guides/webhooks/events/dispute-created.md)
* [Handle disputes](https://docs.bachs.io/guides/disputes/overview.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.