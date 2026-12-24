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

# transfer.created

> Occurs when a transfer is created between a platform and an account it owns.

Sent when funds move between your platform's balance and an account's, in either direction. Use it to confirm a share from a direct or destination charge reached its recipient.

The account is the event's origin in both directions, so a platform on `event_source` `connect` and the account on `account` both receive it, whichever side created the transfer. The default for a new endpoint is `account`, its own events only, so a platform that never sets `event_source` receives nothing about transfers on the accounts it owns. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).

```json Event theme={"dark"}
{
  "id": "evt_3c4d5e6f7g8h9i0j",
  "type": "transfer.created",
  "created_at": "2026-08-07T11:04:22.518000+00:00",
  "organization_id": "acct_3Wq8ZfT1yHnJ5sVe",
  "account": "acct_3Wq8ZfT1yHnJ5sVe",
  "data": {
    "transfer_id": "tr_8c1e04a7b93f2d6540ab",
    "source": "acct_7KpQ2mNv4XbR9dLc",
    "destination": "acct_3Wq8ZfT1yHnJ5sVe",
    "amount": "7000.00",
    "currency": "NGN",
    "description": "Order #4471 seller share",
    "metadata": {},
    "kind": "payout",
    "source_charge_id": "ch_9f21c4e05b8a",
    "created_at": "2026-08-07T11:04:22.518000+00:00"
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `transfer.created`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

The account the transfer involved. On an event from an account you own, this is that account, not your platform.

**account** `string`

The origin account's id, repeated at the top level. Present only when the origin has a parent; absent on your platform's own events. This is how a platform tells which of its accounts the event concerns.

**data.transfer\_id** `string`

The transfer's id, prefixed `tr_`.

**data.source** `string`

Whoever was debited. Your platform on a transfer out, the account on a transfer back.

**data.destination** `string`

Whoever was credited.

**data.amount** `string`

The amount moved, as a decimal string in `data.currency`.

**data.currency** `string`

The currency moved, as an ISO 4217 code. Both balances hold it; a transfer never converts.

**data.description** `string | null`

The description set on the transfer.

**data.metadata** `object`

The metadata set on the transfer, returned unchanged.

**data.kind** `string`

What this movement is. `payout` is a seller's share of a sale you made, `manual` is a transfer you created yourself, and `negative_balance` is us paying a connected account's negative balance from your balance (or returning that money to you), see [Who covers losses](https://docs.bachs.io/connect/responsibilities.md#the-two-answers). The platform's own cut of a sale is never a transfer, see [Platform fees](https://docs.bachs.io/connect/fees.md).

**data.source\_charge\_id** `string | null`

The charge that funded this movement, prefixed `ch_`, when one did. Null on a transfer you created yourself, which is tied to no charge.

**data.created\_at** `string | null`

When the transfer was created, in UTC.

## When it fires

`transfer.created` fires once, at creation, for every transfer: one you create directly on the transfers endpoint, and one written automatically by settlement, an account's share of a destination charge the platform made. It does not fire again later; a transfer has no further state change to report once it exists.

> [!TIP]
>
> Order transfers by `data.created_at` rather than by arrival. Webhook delivery does not guarantee ordering, and for money movement the timestamp is the reliable sequence.

## What to do on receipt

Match `data.transfer_id` (or `data.metadata`, if you set your own reference there) against the order or payout you expect it to confirm, and mark that share as delivered.

Branch on `data.kind` to tell the two movements apart without fetching anything: record a `payout` as a seller's share, a `manual` transfer as whatever your own process made it, and a `negative_balance` transfer as a loss you covered for the account (or got back). On a `payout`, `data.source_charge_id` names the charge that funded it, so you can tie the movement back to the sale in the same handler. No event fires for the platform's own cut of a sale: read it from the payment object's `platform_fee`, or list it directly at [Platform fees](https://docs.bachs.io/connect/fees.md).

## Related

* [How money moves](https://docs.bachs.io/connect/money-movement.md)
* [Transfers](https://docs.bachs.io/connect/transfers.md)
* [Balances](https://docs.bachs.io/connect/balances.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.