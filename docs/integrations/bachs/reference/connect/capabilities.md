> ## Documentation Index
> Fetch the complete documentation index at: https://docs.bachs.io/llms.txt
> Use this file to discover all available pages before exploring further.

> ## Agent Instructions
> Money is always a decimal string at the currency's precision (for example "29.00"), paired with an ISO 4217 currency field. Never use minor units.
> Build against the sandbox first: base URL https://sandbox-api.bachs.io with sk_sandbox_ keys. Production is https://api.bachs.io with sk_live_ keys; going live is a key swap.
> Treat webhooks (for example collection.succeeded) as the source of truth for fulfilment, never client-side events or redirects.
> Subscriptions are created by completing a checkout for a recurring product. There is no direct create-subscription endpoint.
> IDs carry resource prefixes (cust_, prod_, sub_, chk_, inv_, ref_) and timestamps are ISO 8601 UTC.

# Capabilities: what each of your users can do with money

> A capability lets one connected account do one thing with money, such as take naira card payments or be paid out. You ask for each one, and it goes on once its checks pass.

A **capability** lets one connected account do one thing with money: take naira card payments, take payments by bank transfer, be paid out, receive transfers from you. You ask for the ones each user needs, and each one goes on by itself once its checks pass.

*Diagram: A capability you ask for is restricted while your user owes details, pending while Bachs checks them, and active once the checks pass. A detail turned down sends it back to restricted. An active capability goes back to restricted when payouts are paused, it is under review, or a deadline passes. A capability can also be unsupported, when it is not offered to this account, or rejected, when the whole account is rejected.*

**Only an active capability can be used.** Turn a feature on for your user when its capability is active, and at no other time.

***

## Why there are capabilities

Each way of moving money carries its own risk, so each is checked on its own. A user who only receives money from you owes almost nothing. A user who takes card payments from the public owes much more, because nobody else answers for them. Asking for capabilities one by one means your users give only what they need.

***

## A store on Shopwise

Adunni runs a shoe store on Shopwise.

1. **Shopwise asks for naira card payments** when Adunni opens her store. Being paid out and receiving transfers come with it, because money taken in has to be able to leave.
2. **The capabilities are restricted** while Adunni owes her details: her business, her identity check, her bank.
3. **They are pending** once she has given everything and Bachs is checking it.
4. **Naira card payments become active.** Shopwise hears about it and switches on the checkout in Adunni's store.

Later Adunni wants to sell abroad in dollars. Shopwise asks for dollar card payments too. Dollar cards are checked apart from naira cards, so her naira checkout carries on while the new one is checked.

***

## What changes it

* **How a capability goes on.** Being paid out and receiving transfers go on by themselves once the checks pass. A way of taking payments also waits for our team to decide.
* **Dollar cards need two approvals.** Our team approves the account first. Your user is then asked for a second ID document, and the account goes to our card partner, who approves it too. It stays pending, or restricted while something is owed, until both have said yes.
* **An account that only receives money from you.** Being paid out goes on at once, because the money is yours. A naira account number for it needs only a name and a BVN that agree.
* **Owing something later.** A new detail can fall due on an active capability. It stays active until the detail's deadline. If the deadline passes, it goes back to restricted.
* **Pauses and reviews.** Our team can pause payouts or review an account. Its capabilities then read restricted, and a payouts pause stops transfers too.
* **Not offered.** A capability is unsupported when it is not offered in your user's country, or our team has decided it is not available to this business.
* **Rejection.** When an account is rejected, by us or by you, every capability on it reads rejected.
* **Sandbox.** Every capability you ask for is active at once. Live mode runs the real checks. See [Testing Connect](https://docs.bachs.io/connect/testing.md).

You can take back a capability you asked for by mistake, as long as it is not active yet. An active one can only be turned off by our team.

***

## In the API

* Ask with `capabilities` on `POST /v1/accounts`, for example `{"ngn_card_payments": {"requested": true}}`.
* Read `capabilities.<name>.status` on `GET /v1/accounts/{account_id}`. `status_details` says why one is not active.
* `capability.updated` tells you when a status changes.

Every capability name, status and reason code is on [Account fields](https://docs.bachs.io/connect/reference/fields.md#capabilities).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.