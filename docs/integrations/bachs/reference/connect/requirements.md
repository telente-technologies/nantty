> ## Documentation Index
> Fetch the complete documentation index at: https://docs.bachs.io/llms.txt
> Use this file to discover all available pages before exploring further.

> ## Agent Instructions
> Money is always a decimal string at the currency's precision (for example "29.00"), paired with an ISO 4217 currency field. Never use minor units.
> Build against the sandbox first: base URL https://sandbox-api.bachs.io with sk_sandbox_ keys. Production is https://api.bachs.io with sk_live_ keys; going live is a key swap.
> Treat webhooks (for example collection.succeeded) as the source of truth for fulfilment, never client-side events or redirects.
> Subscriptions are created by completing a checkout for a recurring product. There is no direct create-subscription endpoint.
> IDs carry resource prefixes (cust_, prod_, sub_, chk_, inv_, ref_) and timestamps are ISO 8601 UTC.

# Requirements: what your users give before they can use Bachs

> Requirements are the details a connected account gives before a capability goes on. They follow from what the account can do, so a user who does less gives less.

**Requirements** are the details a connected account gives before a capability goes on: who runs the business, what it sells, each person's identity check, where it is paid. They follow from the capabilities you ask for.

*Diagram: You ask for a capability. Your user then owes the details it needs. Bachs checks what they give; a detail turned down is due again. Once everything is accepted, the capability goes on.*

***

## Why we ask

**We check whoever can move the money.** A user who takes payments from the public could disappear with a customer's money, and nobody else answers for them. So before they take a payment, we need to know who they are and what they sell.

A user who only receives money from you is different. The money is yours, you answer for it, and we already know you. So they give only what a bank asks for.

***

## Three users, three lists

**Bisi Fabrics on Ojà** is only paid out. She owes nothing. She adds a bank so the money has somewhere to go.

**Adunni's store on Shopwise** takes naira card payments. She owes the full list:

* about the business: its website or social page, what it sells, and acceptance of our terms;
* for a registered business: its registered name and number, its address and the documents its kind of company has;
* for the representative and each owner with 5% or more: name, date of birth, address and an identity check. In Nigeria, each of them also gives a BVN and types their NIN during the check.

**A caterer on Ledger** takes payments too, so she owes the same full list. The difference is who asks her: Ledger, in its own product. See [Onboarding](https://docs.bachs.io/connect/onboarding.md).

***

## What changes it

* **Asking for more.** Asking for a new capability can add new details. On an account already in use, they are due later, and nothing switches off meanwhile.
* **A detail turned down.** If a check fails, for example the name on a BVN does not match, the detail is due again with a reason you can show your user.
* **Deadlines.** A detail that falls due on an active capability gets a date. If it is still missing then, the capability goes back to restricted until it is given.
* **The kind of business.** A company owes what its structure has: a Nigerian business name owes no memorandum, for example.
* **Payouts abroad.** Paying to a bank outside Nigeria, or to mobile money, also needs an email and an address.
* **Our questions.** Sometimes our team needs to know something that is not on the list, such as what a customer bought. We ask in a request for information. Nothing is held while it is open.

> [!WARNING]
>
> Nothing owed does not mean ready. A capability can still be pending while we check what was given. Wait for the capability to be active.

***

## In the API

* `requirements` on `GET /v1/accounts/{account_id}` lists what is owed, in `currently_due`, `eventually_due`, `past_due` and `pending_verification`, with turned-down details in `errors`.
* `requirements.entries` says, for each detail, which capabilities it holds up.
* `GET /v1/accounts/{account_id}/rfis` lists our questions.

Every key, bucket and code is on [Account fields](https://docs.bachs.io/connect/reference/fields.md#requirements).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.