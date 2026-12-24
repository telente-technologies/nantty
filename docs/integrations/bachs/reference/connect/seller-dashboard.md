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

# Give your users a dashboard

> Choose whether your users see their money only in your app, in the Express dashboard with your logo, or in the full Bachs dashboard with their own login.

Your users can see their money in one of three places: **only in your app**, in the **Express dashboard**, which carries your logo, or in the **full Bachs dashboard** with their own login. You choose when you open the account.

*Diagram: Where your user sees their money. With no dashboard, they see it in your app. With the Express dashboard, they log in at connect.bachs.io, which carries your logo. With the full Bachs dashboard, they sign in at app.bachs.io with their own Bachs login.*

***

## Why you might give one

Building screens for balances, payments and payouts takes time. A Bachs dashboard gives your users those screens on day one. Keeping everything in your own app keeps your users inside your product.

In every case, your users cannot sell outside your platform. They cannot make payment links, checkouts, products, API keys or webhooks, because those would let them sell without you.

***

## Our three businesses

**Ojà gives no dashboard.** Bisi sees her earnings in Ojà's app. Nobody logs in to Bachs.

**Shopwise gives the Express dashboard.** Adunni taps **Open dashboard** in Shopwise and lands at connect.bachs.io, with Shopwise's name and logo. She never needs a password: we email her a code each time. She sees her balance, payments and payouts, and anything she still owes.

**A store builder could give the full Bachs dashboard instead.** The store owner signs in at app.bachs.io, like any Bachs business, and sees the store as one of their accounts. We invite them by email when the account goes live.

***

## What changes it

* **Who is responsible for negative balances.** The full Bachs dashboard is your user's own, so only Bachs can be responsible for it. If you open an account with the full Bachs dashboard and leave this out, Bachs is responsible. Asking to be responsible yourself is refused.
* **What your user may change.** On the Express dashboard, you choose whether your user may change their payout timing, pay out by hand, change their bank or refund payments. These are controls over the money, so whoever is responsible for the account holds them. If you are, they start off and you switch each one on. If Bachs is, they are all on, and you cannot switch them off.
* **Who asks for details.** If your user logs in to Bachs, they go through Bachs-hosted onboarding. A user with no dashboard can still be verified: you collect their details, or send them a Bachs-hosted onboarding link, which needs no login. See [Onboarding](https://docs.bachs.io/connect/onboarding.md).
* **The choice is for life.** An account opened one way must not be treated as if it had been opened another, so the dashboard cannot change later. A different choice means a new account.

Your user has two emails on their account: a contact email, which you set, and a login email, which is theirs. Changing the contact email never moves their login, so you can never log in as them.

***

## In the API

* `dashboard` on `POST /v1/accounts` is `none` (no dashboard), `express` (the Express dashboard) or `full` (the full Bachs dashboard).
* `dashboard_features` switches what your user may change.
* `POST /v1/accounts/{account_id}/login_links` opens the Express dashboard. `POST /v1/accounts/{account_id}/dashboard_invite` sends the full one's invite again.

Every switch, field and error is on [Account fields](https://docs.bachs.io/connect/reference/fields.md#dashboard).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.