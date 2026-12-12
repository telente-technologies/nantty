> ## Documentation Index
> Fetch the complete documentation index at: https://docs.bachs.io/llms.txt
> Use this file to discover all available pages before exploring further.

> ## Agent Instructions
> Money is always a decimal string at the currency's precision (for example "29.00"), paired with an ISO 4217 currency field. Never use minor units.
> Build against the sandbox first: base URL https://sandbox-api.bachs.io with sk_sandbox_ keys. Production is https://api.bachs.io with sk_live_ keys; going live is a key swap.
> Treat webhooks (for example collection.succeeded) as the source of truth for fulfilment, never client-side events or redirects.
> Subscriptions are created by completing a checkout for a recurring product. There is no direct create-subscription endpoint.
> IDs carry resource prefixes (cust_, prod_, sub_, chk_, inv_, ref_) and timestamps are ISO 8601 UTC.

# How money moves between your customers, you and your users

> Money comes in as a charge, moves between you and your users as a transfer, and leaves to a bank as a payout. This page shows the path, with naira amounts.

Money on Connect moves in three steps: a **charge** brings it in, a **transfer** moves it between your platform and a connected account, and a **payout** sends it to a bank.

*Diagram: A customer pays Ojà 10,000 naira: a charge, into Ojà's balance. Ojà keeps 1,000 naira, less our fee, and sends the trader 9,000 naira with a transfer. The trader's 9,000 naira leaves to their bank with a payout.*

***

## Why there are three steps

Each step answers a different question. The charge answers "who did the customer pay?", and that party gives the money back on a refund. The transfer answers "who gets which share?". The payout answers "where does the money leave?", always to a bank or wallet in the owner's own name.

Keeping them apart lets you decide each one on its own. Ojà can take a payment today and pay the trader tomorrow.

***

## Ojà, from sale to bank

Ojà is a marketplace for Lagos traders.

1. **A customer pays Ojà ₦10,000** for a bolt of fabric. The sale is Ojà's, so the money lands in Ojà's balance.
2. **The trader's ₦9,000 moves to their account** when the payment settles. Bachs does this for Ojà, because Ojà named the trader on the checkout. Ojà keeps ₦1,000, and our fee comes out of that.
3. **The trader is paid out** to their own bank, once a day.

***

## Three kinds of charge

How you take the payment decides whose balance it lands in, and who gives it back on a refund.

* **Destination charges.** The customer pays you, and you name one user to receive a share. Ojà uses these. A refund comes out of your balance.
* **Separate charges and transfers.** The customer pays you, and you send shares to one or more users later. Ojà uses these when one order holds goods from two traders. A refund comes out of your balance.
* **Direct charges.** The customer pays your user, and your fee moves to you. Ledger and Shopwise use these. A refund comes out of your user's balance.

***

## What changes the path

* **Who the customer pays.** This decides whose balance the money lands in, and so who pays a refund. It is the first question on [Choose your Connect setup](https://docs.bachs.io/connect/choose-your-integration.md).
* **Settlement.** Money can move only once it has settled. Until then it waits in the pending part of the balance. See [Balances](https://docs.bachs.io/connect/balances.md).
* **Money with no sale behind it.** A bonus or a contractor's pay is a transfer on its own, with no charge before it.
* **Currencies.** Each currency is its own balance. A transfer never converts money.

Accounts never pay each other directly. To move money from one user to another, send it to your platform and then on, as two transfers.

> [!WARNING]
>
> A transfer or payout cannot be undone. To get money back, you send a transfer the other way, and that works only while the money is still in the balance.

***

## In the API

* A checkout sent with `X-Account-Id` is a direct charge. A checkout with `transfer_data.destination` is a destination charge. A request with both is refused.
* `POST /v1/transfers` moves money between your platform and an account. `POST /v1/payouts` sends it to a bank.

Every field is on [Money fields](https://docs.bachs.io/connect/reference/money.md). The steps for each setup are in its guide: [Pay your sellers](https://docs.bachs.io/connect/guides/marketplace.md), [Platform, you manage risk](https://docs.bachs.io/connect/guides/platform-you-manage-risk.md) and [Platform, Bachs manages risk](https://docs.bachs.io/connect/guides/platform-bachs-manages-risk.md).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.