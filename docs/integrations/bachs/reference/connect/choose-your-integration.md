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

# Choose your Connect setup

> Two questions, who your customer pays and who is responsible for your users' negative balances, decide which of three setups is yours.

*Diagram: Two questions choose a setup. Who does your customer pay? If you, you take the payment and pay your sellers. If your user, who is responsible for their negative balances? If you, you are a platform that manages its users' risk. If Bachs, you are a platform whose users' risk Bachs manages.*

> [!TIP]
>
> **Most platforms start with the first setup, a marketplace: you take the payment and pay your sellers.** Marketplaces and payout platforms use it, and it is the most common setup on Bachs. Your sellers only add a bank account. [Build it](https://docs.bachs.io/connect/guides/marketplace.md).

***

## 1. Who does your customer pay: you, or your user?

**You**, if customers buy from your platform. They see your name on the order, and you decide what each seller gets.

**Your user**, if customers buy from a business that runs on your software. That business may sell to people who have never heard of you.

**Why it matters:** whoever the customer pays gives the money back on a refund or a dispute.

If the answer is you, you are a **marketplace**: stop here, your setup is the first one. If it is your user, you are a **platform**: go on to the second question.

***

## 2. Who is responsible for your users' negative balances: you, or Bachs?

A negative balance happens when a refund or a lost dispute takes more than your user has in their balance.

**You are responsible**, and you manage their risk, if you want to control your users' money. You pay any negative balance, and in return you can move money out of their balance and set when they are paid.

**Bachs is responsible**, and Bachs manages their risk, if your users run their own business and you do not want to answer for them. We check each user ourselves, and Bachs bills them for its fees directly. You can only take back money you sent them.

**Why it matters:** whoever controls the money is responsible for its losses. You cannot hold the controls and leave the loss with us.

***

## The three setups

> [card] [Marketplace: you take the payment and pay your sellers](https://docs.bachs.io/connect/guides/marketplace.md)
>
> *Diagram: The customer pays you, and you pay your user their share.*
>
> **Ojà**, a marketplace for Lagos traders. Also creator and contractor payouts.
>
> * **The customer pays** you.
> * **Negative balances:** you are responsible. Refunds come out of your balance.
> * **Your user** adds a bank account on one Bachs page. Nothing else to fill in.

> [card] [Platform: your users take payments, and you manage their risk](https://docs.bachs.io/connect/guides/platform-you-manage-risk.md)
>
> *Diagram: The customer pays your user. You manage your user's risk and are responsible for their negative balances.*
>
> **Ledger**, software that runs payroll.
>
> * **The customer pays** your user.
> * **Negative balances:** you are responsible. You pay what your user cannot.
> * **Your user** goes through your own onboarding, built on the API, and verifies their identity on a Bachs page.

> [card] [Platform: your users take payments, and Bachs manages their risk](https://docs.bachs.io/connect/guides/platform-bachs-manages-risk.md)
>
> *Diagram: The customer pays your user. Bachs manages your user's risk and is responsible for their negative balances.*
>
> **Shopwise**, a store builder.
>
> * **The customer pays** your user.
> * **Negative balances:** Bachs is responsible.
> * **Your user** goes through Bachs-hosted onboarding, and can sign in to a Bachs dashboard to see their money.

***

## If you are still unsure

* **Ask whose name the customer sees on the order.** If it is yours, you take the payment.
* **Prefer taking the payment yourself when nothing forces the other way.** Your users then only add a bank account, so almost nobody gives up halfway.
* **You can mix setups.** Each account has its own. A marketplace can take most payments itself and still let some sellers take their own.
* **Choose before you open an account.** An account keeps its setup for life, because we checked it under that setup. A different setup means a new account.

Paying people with no sale behind each payment, such as creators, is the first setup. Holding a buyer's money until a deal is done is [Build an escrow platform](https://docs.bachs.io/build/use-cases/escrow.md).

***

## Keep the money on your balance, or on your users'

The two questions above also decide where your customers' money waits. Each place has a cost.

**On your balance** (a marketplace).

* The money is yours until you send it. You decide when each user is paid, and how much.
* Refunds and disputes come out of your balance, even after you paid the user. You can take their share back only while it is still in their balance.
* Bachs bills you for its fee, and your own account must be able to take each way of paying you offer.
* If you send shares later with transfers, your users' money and your own earnings sit in one balance until you do. Keep your own record of what you owe each user, and turn off automatic payouts on that currency, or they send your users' money to your bank with your earnings. A share you name on the checkout moves to the user by itself, so it never waits in your balance.

**On your users' balances** (a platform).

* The money is your user's from the moment the customer pays. Your fee reaches you when their payment settles.
* Refunds and disputes come out of their balance. When it is short, whoever is responsible for their negative balances pays: you, or Bachs.
* Each user is checked before they can take payments, because the money is theirs.
* If you are responsible for them, you can move any of their available money to you. If Bachs is, you can take back only what you sent them.

This page says how Bachs treats the money. Whether your business may hold money for others is a question for your own legal advisers.

***

Every value each setup sends to the API, and the combinations we refuse, are on [Setups, field by field](https://docs.bachs.io/connect/reference/setups.md).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.