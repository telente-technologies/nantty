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

# payout.failed

> Occurs when a payout fails to be delivered.

Sent when a payout fails. By the time it arrives, the payout's amount is back in the available balance it came from, and the fee is back in the balance that paid it. `data.error` says why it failed and what to do. [When a payout fails](https://docs.bachs.io/guides/payouts/how-payouts-work.md#when-a-payout-fails) lists the reasons.

```json Event theme={"dark"}
{
  "id": "evt_1a2b3c4d5e6f7g8h",
  "type": "payout.failed",
  "created_at": "2026-04-27T12:00:00.000000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "withdrawal_id": "pay_4Xr9dLc0mNv7Kq2B",
    "reference": "payout_9876",
    "narration": "Invoice 1042",
    "status": "failed",
    "amount": "505.05",
    "currency": "USD",
    "from_currency": "USD",
    "to_currency": "NGN",
    "exchange_rate": "1650.00",
    "to_amount": "825000.00",
    "withdrawal_fee": "5.05",
    "net_from_amount": "500.00",
    "error": "The account number isn't valid for this bank. Check the account number, or pay out to a different account."
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `payout.failed`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

Your account's ID.

**data.withdrawal\_id** `string`

The payout's ID.

**data.reference** `string | null`

The reference you set when you created the payout. `null` if you set none.

**data.narration** `string | null`

The narration we sent with this payout: the `narration` you sent, or `Bachs Payout` on a bank or mobile money payout when you sent none. `null` on a crypto payout without one. The recipient's bank may show it shortened, or show its own label instead. The same value appears as `narration` on the [payout object](https://docs.bachs.io/api-reference/payouts/object.md).

**data.status** `string`

Payout status, always `failed` on this event.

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

**data.error** `string`

Why the payout failed, in plain words, with what to do next. Usually the same text as `failure_reason` on the [payout object](https://docs.bachs.io/api-reference/payouts/object.md). `We couldn't send this payout.` when no reason was recorded.

**data.withdrawal\_fee** `string | null`

The payout fee, in `data.currency`. When a platform pays a connected account's fees, `amount` still includes this fee, but the platform's balance paid it, not the account's.

**data.net\_from\_amount** `string | null`

The amount sent, before the fee, in `data.currency`. On a converted payout, this is what was converted into `data.to_amount`.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.