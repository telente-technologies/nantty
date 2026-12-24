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

# balance_alert.triggered

> Occurs when your available balance in a currency drops below the low balance amount you set.

Sent when your available balance in a currency drops below the amount you set for it. Use it to tell your team, or to move money in before payouts are affected. To set the amount, see [Get a low balance alert](https://docs.bachs.io/guides/payouts/low-balance-alerts.md).

```json Event theme={"dark"}
{
  "id": "evt_3c4d5e6f7g8h9i0j",
  "type": "balance_alert.triggered",
  "created_at": "2026-12-11T09:14:02.118000+00:00",
  "organization_id": "acct_3Wq8ZfT1yHnJ5sVe",
  "data": {
    "currency": "NGN",
    "available_balance": "40000.00",
    "threshold": "50000.00"
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `balance_alert.triggered`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

Your account's ID.

**data.currency** `string`

The currency of the balance, such as `NGN`.

**data.available\_balance** `string`

Your available balance in that currency when the alert was sent, as a decimal string.

**data.threshold** `string`

The amount you set for that currency, as a decimal string. `available_balance` is below it.

## When it fires

Once when the available balance drops below the amount. No more are sent while the balance stays below it. When the balance rises back to the amount or above, the alert is ready again, and the next drop sends a new event.

It also fires once when you set an amount and your balance is already below it.

The event goes to your own account only. A platform does not receive its connected accounts' alerts.

## What to do on receipt

Tell the people who can add money to the balance, or pause payouts that would fail. Read the current balance from the API before you act, because it may have changed since the event. See [Understand your balance](https://docs.bachs.io/guides/payouts/balances.md).

## Related

* [Get a low balance alert](https://docs.bachs.io/guides/payouts/low-balance-alerts.md)
* [payout.failed](https://docs.bachs.io/guides/webhooks/events/payout-failed.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.