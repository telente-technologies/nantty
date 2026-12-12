> ## Documentation Index
> Fetch the complete documentation index at: https://docs.bachs.io/llms.txt
> Use this file to discover all available pages before exploring further.

> ## Agent Instructions
> Money is always a decimal string at the currency's precision (for example "29.00"), paired with an ISO 4217 currency field. Never use minor units.
> Build against the sandbox first: base URL https://sandbox-api.bachs.io with sk_sandbox_ keys. Production is https://api.bachs.io with sk_live_ keys; going live is a key swap.
> Treat webhooks (for example collection.succeeded) as the source of truth for fulfilment, never client-side events or redirects.
> Subscriptions are created by completing a checkout for a recurring product. There is no direct create-subscription endpoint.
> IDs carry resource prefixes (cust_, prod_, sub_, chk_, inv_, ref_) and timestamps are ISO 8601 UTC.

# Refunds and disputes: who gives the money back

> A refund or a lost dispute comes out of whoever the customer paid. This page shows whose balance pays, what happens when it is short, and how to take back a share you already sent.

A refund or a lost dispute comes out of **whoever the customer paid**: your platform on a destination charge or separate charges and transfers, your user on a direct charge.

*Diagram: Whoever the customer paid gives the money back. A customer who paid Ojà 10,000 naira is refunded from Ojà's balance. A customer who paid a Shopwise store 20,000 naira is refunded from the store's balance.*

***

## Why it follows the payment

The customer paid one party, so getting their money back comes out of that party. Nothing reaches into a balance the customer never paid. This is decided once, when the payment is taken, by who the checkout belongs to.

***

## Two refunds, two balances

**At Ojà,** a customer paid Ojà ₦10,000 and the trader got ₦9,000. The fabric arrives damaged. The refund of ₦10,000 comes out of **Ojà's** balance. The trader keeps their ₦9,000, unless Ojà takes it back with a transfer while it is still in the trader's balance. See [Pay your sellers](https://docs.bachs.io/connect/guides/marketplace.md#steps).

**At Shopwise,** a customer paid a store ₦20,000 by card, and Shopwise's fee was ₦600. The customer disputes the payment and wins. ₦20,000 comes out of the **store's** balance, and the store also pays the dispute fee. Shopwise keeps its ₦600, and our fee is not returned either.

That second case is worth working out before your users ask: on a refund, the party who was paid gives back more than they kept.

***

## When the balance is short

The money comes out of the available balance first, then the pending balance.

* **A refund you ask for waits for money.** If the balance cannot pay it, it is refused and nothing moves, so a refund never takes a balance below zero. Add money to the balance, then try again.
* **A lost dispute does not wait.** The money has already gone back to the customer, so the balance can go below zero. A dispute fee can do the same.

What happens next depends on who is responsible for the account's negative balances:

* **You are responsible:** we take the missing amount from your balance at once, and the account is back at zero.
* **Bachs is responsible:** the account stays below zero, and its next sales fill the gap.

While a balance is below zero in any currency, that party cannot send transfers or payouts in any currency. See [Who is responsible for negative balances](https://docs.bachs.io/connect/responsibilities.md).

***

## What changes it

* **Disputed money is held.** While a dispute is open, the disputed amount is set aside and cannot be paid out. A won dispute gives it back.
* **Your users can refund.** A user with a dashboard can refund their own payments there, if you allow it, or always where Bachs is responsible for them.
* **Who hears about a dispute.** The party who was paid is emailed when a dispute opens. On your user's sale that is your user, not you, so listen for the dispute events too.

***

## In the API

* `POST /v1/refunds` refunds a payment. Send `X-Account-Id` to refund a sale that belongs to your user.
* `dispute.created` and `dispute.updated` arrive on a webhook endpoint with `event_source` set to `connect` or `all`.

The fields and errors are on [Money fields](https://docs.bachs.io/connect/reference/money.md#refunds-and-disputes). Which payments can be refunded, and how long it takes, is on [Issue a refund](https://docs.bachs.io/guides/refunds.md).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.