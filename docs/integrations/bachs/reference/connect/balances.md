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

# Balances: when your users' money can move

> Every account has a balance in each currency, split into pending, reserve and available money. Only available money can be transferred or paid out.

Every account, yours and each connected account, holds one balance per currency, in three parts. **Only the available part can move.**

*Diagram: A balance has three parts. Pending money, 25,000 naira, is paid but not settled. Reserve money, 5,000 naira, is held until a set date. Available money, 60,000 naira, is the only part that moves: by transfer or by payout.*

***

## Why money waits

A payment can still fail after the customer pays. The bank or card network confirms it later, and that is **settlement**. Until then the money is **pending**: it is counted, but it cannot be sent anywhere, because it might not arrive.

Some money is also held in **reserve** until a set date, to cover disputes on payments already taken. It moves to available on its date.

**Available** money is settled and free. Transfers and payouts draw only on it.

So the total is always at least what can move. An account with ₦25,000 pending, ₦5,000 in reserve and ₦60,000 available holds ₦90,000 in total, and can transfer or pay out ₦60,000 of it. In the dashboard, a connected account's balance shows the total first, with **Available now** and **Incoming** (pending) under it. Your own **Balances** page also shows **Reserve** when some is held. See [Why your total is more than you can pay out](https://docs.bachs.io/guides/payouts/balances.md#why-your-total-is-more-than-you-can-pay-out).

***

## Bisi Fabrics' balance

Bisi Fabrics sells on Ojà. On one day:

* Bisi's ₦9,000 share of a ₦10,000 sale on Ojà is available at once. It is a naira payment, and a share named on a checkout settles with the payment.
* Bisi's daily payout at 5pm sends that money to Bisi's bank.

A payout schedule pays out money from sales, a share named on a checkout included. Money you send with a separate transfer is not paid out by a schedule: it stays in the available balance until a payout is created for it.

At Shopwise, a store takes card payments itself. Each payment waits in pending until it settles, and only then can the store be paid out.

When money becomes available:

* **A naira payment:** at once.
* **A dollar card payment:** 2 days later, at 09:00 UTC. A date that falls on a weekend moves to Monday.
* **A payment in Ghanaian cedis, Kenyan shillings or another African currency:** 1 day later, at 09:00 UTC.
* **A transfer you receive:** at once. It moves available money, so it arrives available.
* **A share you named on a checkout:** when the customer's payment settles, at the same time as your own part.
* **Reserve:** on its release date.

Every currency, other ways of paying and worked dates are on [When money becomes available](https://docs.bachs.io/guides/payouts/balances.md#when-money-becomes-available).

***

## What changes it

* **Each currency stands alone.** A large dollar balance does not pay for a naira transfer. A transfer never converts.
* **A balance does not go below zero by itself.** A transfer or payout larger than the available balance is refused, so nothing is lent.
* **A lost dispute can take it below zero,** and so can a dispute fee, because the money has already gone back to the customer. A refund can too, up to what unsettled payments will pay in plus money held for disputes. Past that it is refused. Who pays the missing part is on [Who is responsible for negative balances](https://docs.bachs.io/connect/responsibilities.md).
* **Below zero in one currency stops every currency.** While any balance is below zero, the account cannot send transfers or payouts in any currency, so it does not spend the money that should fill the gap.

> [!WARNING]
>
> A paid checkout is not yet movable money. Send a transfer when the payment settles, not when the customer pays. Sandbox settles everything at once, so it will not show you this.

***

## In the API

* `GET /v1/balances` returns `available_balance`, `pending_balance` and `reserve_balance` for each currency. Send `X-Account-Id` to read a connected account's balance.
* `pending_settlements_by_day` says when pending money becomes available.

Every field is on [Money fields](https://docs.bachs.io/connect/reference/money.md#balances).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.