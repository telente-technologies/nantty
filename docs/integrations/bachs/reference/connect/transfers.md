> ## Documentation Index
> Fetch the complete documentation index at: https://docs.bachs.io/llms.txt
> Use this file to discover all available pages before exploring further.

> ## Agent Instructions
> Money is always a decimal string at the currency's precision (for example "29.00"), paired with an ISO 4217 currency field. Never use minor units.
> Build against the sandbox first: base URL https://sandbox-api.bachs.io with sk_sandbox_ keys. Production is https://api.bachs.io with sk_live_ keys; going live is a key swap.
> Treat webhooks (for example collection.succeeded) as the source of truth for fulfilment, never client-side events or redirects.
> Subscriptions are created by completing a checkout for a recurring product. There is no direct create-subscription endpoint.
> IDs carry resource prefixes (cust_, prod_, sub_, chk_, inv_, ref_) and timestamps are ISO 8601 UTC.

# Transfers: moving money between you and your users

> A transfer moves available money between your platform and one of your connected accounts, in either direction. It is how you pay a share, and how you take one back.

A **transfer** moves available money between your platform and one of your connected accounts, in either direction, at once.

*Diagram: Ojà sends the trader 9,000 naira with a transfer. Ojà can take 2,000 naira back with a transfer the other way, while the money is still in the trader's balance.*

***

## Why transfers exist

A sale does not always map to one user. A cart can hold goods from two traders. A creator can be paid a bonus with no sale behind it. A refund can mean taking a share back. Transfers let you move exactly the amount you decide, when you decide.

***

## Ojà and Bisi Fabrics

A customer pays Ojà ₦15,000 for one order: fabric from Bisi Fabrics and thread from Kemi Notions.

1. Ojà waits for the payment to settle. Transfers move only available money.
2. Ojà sends Bisi ₦9,000 and Kemi ₦4,500, one transfer each, and keeps the rest.
3. The customer returns part of the fabric. While the money is still in Bisi's balance, Ojà takes ₦2,000 back with a transfer the other way.

When an order has one seller, Ojà does not need step 2. Naming the trader on the checkout moves their share by itself when the payment settles. See [Pay your sellers](https://docs.bachs.io/connect/guides/marketplace.md).

***

## What changes it

* **Who is responsible for its negative balances.** If you are, you can take back any amount it holds, because its money is yours to answer for. If Bachs is, you can take back only what you sent it: the rest is your user's own money. See [Who is responsible for negative balances](https://docs.bachs.io/connect/responsibilities.md).
* **Whether the account can move money yet.** An account that takes payments can send and receive transfers once it can be paid out. An account that only receives money from you can receive transfers from the start. If its payouts are paused, its transfers stop too, so a transfer cannot get round the pause.
* **One currency.** Both balances must hold the currency. A transfer never converts.
* **Available money only.** A transfer larger than the available balance is refused. Nothing is lent.
* **Below zero stops it.** While an account's balance is below zero in any currency, it cannot send transfers.
* **Accounts do not pay each other.** Money from one user to another goes through your platform, as two transfers.

> [!WARNING]
>
> A transfer cannot be cancelled. Once your user is paid out, the money is in their bank, and no transfer can reach it. If you might need a share back, send it later rather than earlier.

Bachs also makes one kind of transfer itself. When you are responsible for an account and its balance goes below zero, we move the missing amount from your balance to the account's, and you see it as a transfer. See [Who is responsible for negative balances](https://docs.bachs.io/connect/responsibilities.md#the-two-answers).

***

## In the API

* `POST /v1/transfers` with `destination` set to the account sends money to it. Sent with `X-Account-Id` and `destination: "self"`, it takes money back.
* `kind` says what made the transfer: `manual` (you), `payout` (a share Bachs moved from a sale) or `negative_balance` (Bachs, paying a balance below zero).
* `transfer_group` ties the transfers for one order together.

Every field and every error is on [Money fields](https://docs.bachs.io/connect/reference/money.md#transfers).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.