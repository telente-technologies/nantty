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

# Understand your balance

> What is in your Bachs balance, when collected money becomes available to pay out, and how to read it from the API.

Every payment you collect lands in your Bachs balance, in one of the currencies you hold. It arrives as pending, settles, and then becomes available: that is the money you can pay out.

## Available and pending

Each currency you hold has three amounts:

* **Available** is settled money you can pay out now, or use for a payout fee.
* **Pending** is money you have collected that is still settling.
* **Reserve** is money you have collected that is held back until a release date, to cover the risk of chargebacks. It is still yours. Each hold joins your available balance on its own release date. Reserve is not part of pending.

On the dashboard, open **Balances**. Each currency's card shows **Available now** and **Incoming**, plus **Reserve** when some of your money is held back, and whether [automatic payouts](https://docs.bachs.io/guides/payouts/payout-schedules.md) are set up for it. Through the API, the same amounts are `available_balance`, `pending_balance` and `reserve_balance`.

*Image: The USD balance card on the dashboard: the balance, Available now and Incoming amounts, Automatic withdrawals not set up, and a Statements link.*

### Why your total is more than you can pay out

The large figure on each currency's card is the total: available, incoming and reserve added together. Only **Available now** can be paid out. For example, NGN 60,000 available, NGN 25,000 incoming and NGN 5,000 in reserve show a total of NGN 90,000, and you can pay out NGN 60,000 of it, the payout fee included.

The figure beside the **Balance** heading is every currency converted to USD at the rate a payout would use today. It is an estimate that moves with the rate, and you cannot pay it out as one amount: each currency is paid out on its own.

When a customer disputes a payment, the disputed amount leaves your available balance, and comes back only if you win. See [Handle disputes](https://docs.bachs.io/guides/disputes/overview.md#what-happens-to-the-money).

## Which currencies you hold

Your account always holds **USD**, and can also hold **NGN** once it is enabled in **Settings → Payout destinations and currencies**. A payment in any other currency is converted into one you hold as it settles, at the rate quoted on the charge.

Holding a currency decides what you settle in, not what you can charge in. See [Balance currencies](https://docs.bachs.io/for-you/supported-currencies.md#balance-currencies).

## When money becomes available

How long a payment stays pending depends on the currency you collected it in:

| Collected in | Available |
| - | - |
| NGN | Immediately |
| USD, including card payments and crypto | 2 days after the payment |
| GHS, KES, ZAR, UGX, TZS, ZMW, XAF, XOF, RWF | 1 day after the payment |
| Any other currency | 1 day after the payment |

Settled payments move into your available balance once a day, at **09:00 UTC** (10:00 in Lagos) on their scheduled day. The wait counts calendar days, weekends included, from the day the payment succeeded. The hour does not matter: a payment at any time on Monday with a one-day wait becomes available at 09:00 UTC on Tuesday.

The day is the UTC day. A payment at 00:30 on Tuesday in Lagos is 23:30 UTC on Monday, so it counts as a Monday payment.

> [!NOTE]
>
> A card payment that would become available on a Saturday or Sunday moves to the following Monday, because banks do not settle at weekends. Other payment methods keep their date. No date moves for a public holiday.

### Examples

| Payment | Succeeded | Available |
| - | - | - |
| NGN bank transfer | Monday 7 Dec, 15:00 UTC | At once, Monday 7 Dec, 15:00 UTC |
| KES mobile money | Monday 7 Dec, 23:30 UTC | Tuesday 8 Dec, 09:00 UTC. One day after Monday. |
| USD card | Monday 7 Dec, 14:00 UTC | Wednesday 9 Dec, 09:00 UTC. Two days after Monday. |
| USD card | Monday 7 Dec, 23:30 UTC | Wednesday 9 Dec, 09:00 UTC, 33 and a half hours later. One made 31 minutes later, at 00:01 UTC on Tuesday, waits until Thursday 10 Dec. |
| USD card | Thursday 10 Dec, 10:00 UTC | Monday 14 Dec, 09:00 UTC. Two days after Thursday is Saturday 12 Dec, which moves to Monday. |
| USD card | Friday 11 Dec, 10:00 UTC | Monday 14 Dec, 09:00 UTC. Two days after Friday is Sunday 13 Dec, which moves to Monday. |
| KES mobile money | Friday 11 Dec, 18:00 UTC | Saturday 12 Dec, 09:00 UTC. Only card dates move at weekends. |

So a USD card payment waits at most four days: from Thursday to Monday.

### Available is not paid out

Three different times apply to the same money. Each has its own page.

1. **Available:** when a payment joins your available balance. This section covers it.
2. **Payout starts:** when Bachs sends the money. You decide this, by hand or with [automatic payouts](https://docs.bachs.io/guides/payouts/payout-schedules.md). A schedule never makes money available sooner. It only pays out what is already available.
3. **Arrives:** when your bank or wallet shows the money. That depends on the bank or network. See [Accepted is not completed](https://docs.bachs.io/guides/payouts/how-payouts-work.md#accepted-is-not-completed).

For example, a USD card payment on Monday 7 Dec is available at 09:00 UTC on Wednesday 9 Dec. With a daily schedule at 10:00 UTC, the payout starts at 10:00 UTC that Wednesday. When it reaches the bank depends on the bank.

## Read your balance from the API

Call [Get Balances](https://docs.bachs.io/api-reference/accounts/get-balances.md) with a key that has `balance:read`:

```bash theme={"dark"}
curl https://sandbox-api.bachs.io/v1/balances \
  -H "Authorization: Bearer $BACHS_API_KEY"
```

```json Response theme={"dark"}
{
  "account_id": "acct_7KpQ2mNv4XbR9dLc",
  "balances": [
    { "currency": "NGN", "available_balance": "58700.00", "pending_balance": "0.00", "reserve_balance": "0.00" },
    { "currency": "USD", "available_balance": "95178.20", "pending_balance": "0.00", "reserve_balance": "0.00" }
  ],
  "total_balance_usd": "95221.29",
  "pending_settlements_by_day": [],
  "reserve_releases_by_day": [],
  "reserve_terms": null
}
```

| Field | What it tells you |
| - | - |
| `balances` | One entry per currency you hold, with its available, pending and reserve amounts. |
| `total_balance_usd` | Everything you hold, available, pending and reserve, converted to USD. Useful for a dashboard figure, not for deciding a payout. |
| `pending_settlements_by_day` | The settlements still to come, grouped by the day they become available. Reserve is not included. Empty when nothing is pending. |
| `reserve_releases_by_day` | Your reserve, grouped by the day it is released. Empty when nothing is held back. |
| `reserve_terms` | The share of each payment held back and for how many days, for example `{"percentage": "16.5", "hold_period_days": 90}`. `null` when your holds state no share. |

Amounts are decimal strings in the currency's own units, so `"58700.00"` is 58,700 naira.

To act for a connected account, send its `X-Account-Id`. See [Connected account payouts](https://docs.bachs.io/connect/payouts.md).

## Paying out what's available

Only the available balance can fund a payout, and it has to cover the fee as well as the amount. International bank and mobile money routes are paid from your USD balance; an NGN balance pays NGN payouts to Nigerian banks.

* [Create a payout](https://docs.bachs.io/guides/payouts/payout-using-api.md) when you want to move money yourself.
* [Set up automatic payouts](https://docs.bachs.io/guides/payouts/payout-schedules.md) to send settled customer collections on a schedule. Top-ups, transfers you received and conversions are not included.
* [Reconcile payouts](https://docs.bachs.io/guides/payouts/reconcile.md) to match what left your balance with what arrived.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.