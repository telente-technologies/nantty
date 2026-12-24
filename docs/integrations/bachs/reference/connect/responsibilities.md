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

# Who is responsible for negative balances

> When a refund or a lost dispute takes more than your user has, their balance goes negative and someone pays the difference: you, or Bachs. You choose once, when you open the account, and the choice decides what else you control.

A **negative balance** happens when a refund or a lost dispute takes more than your user has in their balance. Someone is responsible for paying it: **you, or Bachs**. You choose when you open the account.

*Diagram: A lost dispute of 20,000 naira when your user's balance holds 5,000 naira. The balance pays what it can, and 15,000 naira is missing. If you are responsible, you pay the 15,000 naira at once. If Bachs is responsible, Bachs carries it and your user's later sales pay it back.*

***

## Why it matters

**Whoever controls the money is responsible for its losses.** If you can move your user's money, set when they are paid and decide what they may change, you manage their risk, and the loss is yours too. If you want Bachs to be responsible, Bachs manages their risk and needs the controls instead. You cannot hold the controls and leave the loss with us.

Most of what differs between setups follows from this one choice: who checks your user, who Bachs bills for its fees, and what you can do with their money.

***

## The two answers

**You are responsible, and you manage their risk** (Ledger, and every Ojà trader).

* When a refund, a lost dispute or a dispute fee takes your user's balance below zero, we take the missing amount from your balance **at once**. Your user is back at zero, and you see the payment as a transfer from you to them. If Chioma on Ledger holds ₦5,000 and loses a ₦20,000 dispute, we move ₦15,000 from Ledger's balance to hers.
* If the loss is later undone, for example the card network returns the disputed money, it comes back to you the same way, as far as your user's balance allows.
* We do not pay you back from your user's later sales. You control their money, so you can take it back yourself with a transfer.
* Bachs bills your platform for the fee on their sales, and you can run your own onboarding through the API.

**Bachs is responsible, and Bachs manages their risk** (Shopwise).

* When a refund, a lost dispute or a dispute fee takes your user's balance below zero, it stays below zero, and their next sales fill the gap. You are not charged. The same ₦20,000 dispute leaves a Shopwise store with ₦5,000 at minus ₦15,000 until its next sales cover it.
* We check your user through Bachs-hosted onboarding, and Bachs bills your user for its fee directly.
* You can take back only what you sent them. The rest is their own money.

An account that only receives money from you, like Bisi's on Ojà, always has you responsible for it. The money in it is yours, so there is no loss of its own for Bachs to carry.

***

## What changes it

* **Nothing, once the account is open.** We checked the account under this choice, so it cannot change. A different choice means a new account.
* **The full Bachs dashboard.** It is your user's own, so only Bachs can be responsible for it.
* **Your own balance.** If your balance is short when we take a negative balance from it, you are still charged. Your balance goes below zero, and you owe us the rest like any other account.
* **What counts first.** Money already on its way to your user, such as a payment still settling, counts before you are charged, so you pay only what nothing else covers.

***

## In the API

* `responsibilities.losses.collector` is `platform` (you) or `bachs`, set on `POST /v1/accounts`.
* `responsibilities.fees.collector` says who pays our fees: the processing fee on the account's own sales and its payout fees. With `platform` losses you cannot set `bachs`: set `platform`, or leave it out.
* A missing amount you pay shows as a transfer with `kind: "negative_balance"`, with a `transfer.created` webhook.

Every value each setup sends is on [Setups, field by field](https://docs.bachs.io/connect/reference/setups.md), and every combination we refuse is on [Connect errors](https://docs.bachs.io/connect/reference/errors.md#responsibilities).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.