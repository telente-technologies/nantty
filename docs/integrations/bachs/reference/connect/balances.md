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

***

## Bisi Fabrics' balance

Bisi Fabrics sells on Ojà. On one day:

* Ojà sends Bisi ₦9,000 for a sale. It is available at once, because the sale settled in Ojà's balance first.
* Bisi's daily payout at 5pm sends everything available to Bisi's bank.

At Shopwise, a store takes card payments itself. Each payment waits in pending until it settles, and only then can the store be paid out. Naira bank transfers settle at once. Other ways of paying take longer: see [When money becomes available](https://docs.bachs.io/guides/payouts/balances.md#when-money-becomes-available).

***

## What changes it

* **Each currency stands alone.** A large dollar balance does not pay for a naira transfer. A transfer never converts.
* **A balance does not go below zero by itself.** A transfer or payout larger than the available balance is refused, so nothing is lent.
* **A lost dispute can take it below zero,** and so can a dispute fee, because the money has already gone back to the customer. A refund you ask for is refused instead. Who pays the missing part is on [Who is responsible for negative balances](https://docs.bachs.io/connect/responsibilities.md).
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