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

# payout.paid

> Occurs when a payout is delivered to its destination.

Sent when a payout completes: this is the event that tells you the money arrived. The payout's `status` is now `completed`. On a payout to a Nigerian bank account, it also carries the NIP session ID, which the recipient's bank uses to trace the transfer.

```json Event theme={"dark"}
{
  "id": "evt_1a2b3c4d5e6f7g8h",
  "type": "payout.paid",
  "created_at": "2026-04-27T12:00:00.000000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "withdrawal_id": "pay_4Xr9dLc0mNv7Kq2B",
    "reference": "payout_9876",
    "narration": "Invoice 1042",
    "session_id": "000000260427120000000000000001",
    "status": "completed",
    "amount": "505.05",
    "currency": "USD",
    "from_currency": "USD",
    "to_currency": "NGN",
    "exchange_rate": "1650.00",
    "to_amount": "825000.00",
    "withdrawal_fee": "5.05",
    "net_from_amount": "500.00"
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `payout.paid`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

Your account's ID.

**data.withdrawal\_id** `string`

The payout's ID.

**data.reference** `string | null`

The reference you set when you created the payout. `null` if you set none.

**data.session\_id** `string | null`

The NIP session ID of a payout to a Nigerian bank account. Give it to the recipient or their bank when they ask where the money is. `null` on other payout types. The same value appears as `session_id` on the [payout object](https://docs.bachs.io/api-reference/payouts/object.md).

**data.narration** `string | null`

The narration we sent with this payout: the `narration` you sent, or `Bachs Payout` on a bank or mobile money payout when you sent none. `null` on a crypto payout without one. The recipient's bank may show it shortened, or show its own label instead. The same value appears as `narration` on the [payout object](https://docs.bachs.io/api-reference/payouts/object.md).

**data.status** `string`

Payout status, always `completed` on this event.

**data.amount** `string`

Everything the payout took, fee included, in `data.currency`. The same figure as `total_debited` on the [payout object](https://docs.bachs.io/api-reference/payouts/object.md). A USD 500.00 payout with a USD 5.05 fee shows `505.05`.

**data.currency** `string`

The currency of the balance the payout came from.

**data.from\_currency** `string | null`

The currency debited from your balance.

**data.to\_currency** `string | null`

The currency delivered to the destination.

**data.exchange\_rate** `string | null`

The FX rate applied, when a conversion occurred.

**data.to\_amount** `string | null`

What the destination receives, in `data.to_currency`.

**data.withdrawal\_fee** `string | null`

The payout fee, in `data.currency`. When a platform pays a connected account's fees, `amount` still includes this fee, but the platform's balance paid it, not the account's.

**data.net\_from\_amount** `string | null`

The amount sent, before the fee, in `data.currency`. On a converted payout, this is what was converted into `data.to_amount`.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.