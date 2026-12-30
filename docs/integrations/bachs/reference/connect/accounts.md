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

# Connected accounts: an account for each of your users

> A connected account is the Bachs account you open for one business or person on your platform. You open it, you act for it, and Bachs knows who is behind it.

A **connected account** is the Bachs account you open for one of your users: a trader on Ojà, a caterer on Ledger, a store on Shopwise. It has its own balance and its own checks, but it lives inside your platform.

*Diagram: Your platform creates each connected account and can act as it. The account has its capabilities, the requirements it still owes, one balance per currency, and who is responsible for its negative balances, fixed when it is opened. Behind it are people: the representative and each owner with 5% or more verify their identity; directors are only named.*

***

## Why each user gets their own account

Money has to belong to someone. If every trader's money sat in your one balance, nobody could tell whose ₦9,000 was whose, and a refund for one trader could spend another's money. An account per user keeps each balance apart, and lets Bachs check each user once, under their own name.

Your users do not sign up for Bachs first. You open the account for them, from your platform, with their email. They meet Bachs only on the pages you send them to.

***

## Bisi Fabrics on Ojà

When Bisi joins Ojà as a trader, Ojà opens a connected account for her and saves its id beside Bisi in Ojà's own database.

* **What it can do:** be paid out. That is the only capability Ojà asks for.
* **What it owes:** nothing. Ojà is responsible for it, and the money in it is Ojà's to answer for.
* **Its balance:** one per currency. Bisi's naira share of each sale lands there.
* **Who is behind it:** Bisi alone, as an individual. A registered business also names its owners and directors.

Ojà acts for Bisi's account with its own API key. There is no key per account.

***

## The people behind an account

A business is run by people, and Bachs needs to know who they are.

* **The representative** acts for the business. They verify their identity and give their date of birth and home address. On a Nigerian account that takes payments, that Bachs covers, or that wants a naira account number, they also give their own [BVN](https://docs.bachs.io/connect/requirements.md#the-bvn).
* **Each owner with 5% or more** verifies their identity too. Every business names at least one.
* **Directors** are named, and are not asked for an ID.

Each person does their own identity check, with a photo of their ID and a selfie, on their own phone. Nobody uploads someone else's ID, because a real document can belong to someone else, and only a live face says whose it is.

***

## What changes it

* **Who is responsible for its negative balances, and whether your user logs in.** Both are chosen when you open the account, and never change, because we checked the account under them. See [Who is responsible for negative balances](https://docs.bachs.io/connect/responsibilities.md) and [Give your users a dashboard](https://docs.bachs.io/connect/seller-dashboard.md).
* **What it can do.** You can ask for more capabilities at any time. See [Capabilities](https://docs.bachs.io/connect/capabilities.md).
* **Stopping an account.** Reject it if you stop it for fraud or a breach of your terms, and every capability on it reads rejected. Close it when it is done with your platform and its balance is empty: its history stays readable. See [Remove a connected account](https://docs.bachs.io/connect/guides/remove-an-account.md).
* **Limits.** A connected account cannot open accounts of its own, and only your platform can reach it.

***

## In the API

* `POST /v1/accounts` opens an account. `contact_email` is the only field it needs, and it must be your user's own email.
* Send `X-Account-Id` with an account's id on any call to act as that account. A misspelled header is not an error: the call runs as your platform.
* `/v1/accounts/{account_id}/persons` lists and changes the people behind it.

Every field is on [Account fields](https://docs.bachs.io/connect/reference/fields.md).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.