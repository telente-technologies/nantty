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

# Onboarding: how your users give their details

> Your users give their details either through Bachs-hosted onboarding, or through your own onboarding built on the API. Which one follows from who is responsible for their negative balances and whether they log in to Bachs.

**Onboarding** is how your user gives the details their account owes. They do it through **Bachs-hosted onboarding**, a Bachs page you send them to, or through **your own onboarding through the API**, in your product. You do not choose: it follows from how the account was opened.

*Diagram: Which page your user sees. An account that takes payments, where Bachs collects its details, goes through Bachs-hosted onboarding. An account that takes payments, where you collect, goes through your own onboarding through the API, with a Bachs identity check. An account that only receives money from you gets one Bachs page to add a bank.*

| | Bachs-hosted onboarding | Your own onboarding through the API |
| - | - | - |
| Used when | Bachs is responsible for your user's negative balances, or your user logs in to a Bachs dashboard | You are responsible, and your user never logs in to Bachs |
| Who asks for the details | Bachs, on a page you send your user to | You, in your product, and you send them with `POST /v1/accounts/{account_id}` |
| What your user does on a Bachs page | Everything: details, identity check, our terms, their bank | Only their identity check, from a link you give them |
| `responsibilities.requirements.collector` | `bachs` | `platform` |

**Your users never need a Bachs login to be verified.** The link you make opens our page for that one account, with no sign-in. A dashboard, if you give one, is for seeing their money afterwards. Where you allow it, a user who already has a Bachs login may sign in to reuse their details, but does not have to.

***

## Why it is not your choice

**Whoever is responsible for your user's negative balances decides who gets in, so they ask the questions.** If Bachs is responsible, Bachs asks. If you are, you may ask in your own product.

**Nobody is asked the same thing twice.** If your user logs in to a Bachs dashboard, Bachs will ask them things there anyway, so Bachs asks from the start.

That leaves one case where you run your own onboarding: **you are responsible for your user, and they never log in to Bachs.** Every other user goes through Bachs-hosted onboarding.

Either way, Bachs decides what is owed and checks it.

***

## How each of our businesses does it

**Adunni on Shopwise** taps **Start selling** in Shopwise. Shopwise makes a link and sends her to Bachs-hosted onboarding straight away. She gives her business details, does her identity check, accepts our terms and adds her bank, then comes back to Shopwise. See [Platform, Bachs manages risk](https://docs.bachs.io/connect/guides/platform-bachs-manages-risk.md).

**A caterer on Ledger** goes through Ledger's own onboarding, a form in Ledger built on the API. Ledger sends what she gives to Bachs. For the identity check, Ledger gives her a Bachs link that she opens on her phone, because only she can take her own selfie. See [Platform, you manage risk](https://docs.bachs.io/connect/guides/platform-you-manage-risk.md).

**Bisi on Ojà** owes nothing. She taps **Add your bank** and lands on one Bachs page to add it. See [Pay your sellers](https://docs.bachs.io/connect/guides/marketplace.md).

***

## What to know about the links

* **Make a link when your user taps your button, and send them straight away.** A link opens once and runs out after a few minutes. Never email it.
* **Coming back proves nothing.** Your user returns to your site whether they finished or gave up. Wait for us to tell you a capability is active.
* **Some things stay your user's own.** Where Bachs asks, only your user can accept our terms and name their bank. You can send details you already hold, and your user confirms them on our page.
* **The identity check is always the person's own.** Where Bachs asks, it is part of Bachs-hosted onboarding. Where you ask, each person gets their own identity link, which you may send by email or message.
* **Users who already have Bachs.** Where Bachs is responsible for your user, you can let them sign in during Bachs-hosted onboarding with an existing Bachs login and reuse their identity check, business details and bank. They confirm what is copied, and you never see their other accounts.

***

## In the API

* `POST /v1/accounts/{account_id}/account-links` makes a link. `type` is `onboarding` for the full page, `update` to fix details, or `payout_destination` for the bank page.
* `responsibilities.requirements.collector` on the account says who asks: `bachs` or `platform`.
* [`POST /v1/accounts/{account_id}/persons/{person_id}/identity_link`](https://docs.bachs.io/api-reference/identity-checks/get-a-persons-identity-link) gives one person their identity link, where you ask.

Every link type, field and error is on [Account fields](https://docs.bachs.io/connect/reference/fields.md#account-links).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.