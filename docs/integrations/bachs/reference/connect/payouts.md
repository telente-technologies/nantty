> ## Documentation Index
> Fetch the complete documentation index at: https://docs.bachs.io/llms.txt
> Use this file to discover all available pages before exploring further.

> ## Agent Instructions
> Money is always a decimal string at the currency's precision (for example "29.00"), paired with an ISO 4217 currency field. Never use minor units.
> Build against the sandbox first: base URL https://sandbox-api.bachs.io with sk_sandbox_ keys. Production is https://api.bachs.io with sk_live_ keys; going live is a key swap.
> Treat webhooks (for example collection.succeeded) as the source of truth for fulfilment, never client-side events or redirects.
> Subscriptions are created by completing a checkout for a recurring product. There is no direct create-subscription endpoint.
> IDs carry resource prefixes (cust_, prod_, sub_, chk_, inv_, ref_) and timestamps are ISO 8601 UTC.

# Payouts: getting your users' money to their bank

> A payout sends a connected account's available money to a bank account or wallet in its own name, on a schedule or when you ask.

A **payout** sends a connected account's available money to a bank account or wallet in the account's own name. It is the only way money leaves Bachs.

*Diagram: Bisi Fabrics has 9,000 naira available. A payout sends 8,950 naira to Bisi's own bank, and the 50 naira payout fee comes out of the same balance.*

***

## Why the bank must be in the user's name

The money in a connected account belongs to the user behind it. Paying it to someone else's bank would let anyone who controls the account move it away. So we ask the bank for the name on the account and compare it with your user's name, or their registered business name. A bank with no words in common is refused.

***

## Bisi Fabrics gets paid

Bisi Fabrics sells on Ojà.

1. **Bisi adds a bank** on one Bachs page that Ojà opens from its app. It can be used as soon as Bisi saves it.
2. **Ojà sets a daily payout** on Bisi's account, at 5pm in Lagos.
3. **At 5pm, everything available goes to Bisi's bank.** A naira payout to a Nigerian bank costs ₦50, taken from the same balance. With ₦9,000 available, ₦8,950 reaches the bank.

You hear when the money arrives, and when a payout fails. A failed payout puts the money back in the balance.

***

## Who chooses the bank

**Your user names their own bank, on a Bachs page,** unless you are responsible for them and they have no dashboard. Whoever names the bank decides where the money goes, so it stays with whoever answers for the account.

**You can send the bank yourself** when you are responsible for your user and they never log in to Bachs. You already hold their details, and you answer for where the money goes.

A user with a dashboard can change their own bank there, if you allow it. Where Bachs is responsible for them, they always can.

***

## What changes it

* **The first payout.** A first payout of more than \$300 from a dollar balance is checked once by our team, so it takes a little longer. So is any first payout of a person who has only done the identity check. An account that only receives money from you is never held.
* **Banks outside Nigeria and mobile money.** These need international payouts switched on for the account, and its name, email and address on file.
* **A paused account.** Our team can pause payouts. Transfers out of the account pause with them.
* **A balance below zero.** While any currency is below zero, the account cannot be paid out in any currency.
* **Who sets the timing.** You set a schedule, or create each payout yourself. A user with a dashboard can change their own schedule, if you allow it, or always where Bachs is responsible for them.

***

## In the API

* The account's `payouts` capability must be `active`.
* `POST /v1/balance_settings` with `X-Account-Id` sets a payout schedule. `POST /v1/payouts` with `X-Account-Id` pays out once.
* An account link with `type: "payout_destination"` opens the page where your user adds their bank.

Every field, payout status and error is on [Money fields](https://docs.bachs.io/connect/reference/money.md#payouts). For banks in other currencies, see [Payout currencies and methods](https://docs.bachs.io/guides/payouts/global-payouts.md).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.