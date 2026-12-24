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

# Capabilities: what each of your users can do with money

> A capability lets one connected account do one thing with money, such as take naira card payments or be paid out. You ask for each one, and it goes on once its checks pass.

A **capability** lets one connected account do one thing with money: take naira card payments, take payments by bank transfer, be paid out, receive transfers from you. You ask for the ones each user needs. Being paid out, receiving transfers and a naira account number go on by themselves once their checks pass. Ways of taking payments also wait for our team to decide.

*Diagram: A capability you ask for is restricted while your user owes details, pending while Bachs checks them, and active once the checks pass. A detail turned down sends it back to restricted. An active capability goes back to restricted when payouts are paused, it is under review, or a deadline passes. A capability can also be unsupported, when it is not offered to this account, or rejected, when the whole account is rejected.*

**Only an active capability can be used.** Turn a feature on for your user when its capability is active, and at no other time.

A capability that is not active is `pending` (nothing is owed, and we are checking or deciding), `restricted` (something is owed, or it is stopped), `unsupported` (not offered for this account's country or setup) or `rejected` (our team said no). The dashboard shows `pending` as **Pending**, and `restricted`, `unsupported` and `rejected` as **Inactive**, each with a short reason: **Details needed**, **Under review**, **Paused** or **Not available**.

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

* **How a capability goes on.** Being paid out, receiving transfers and a naira account number go on by themselves once everything owed is in and accepted. Only the ways of taking payments also wait for our team to decide, on every new account.
* **Receiving transfers follows being paid out.** On an account that only receives money from you, `platform_transfers` is on from the moment you open it, so you can pay your user straight away. On an account that takes payments itself, or that Bachs covers, it goes on with `payouts` and not before.
* **Dollar cards need two approvals.** Our team approves the account first. Your user is then asked for a second ID document, and the account goes to our card partner, who approves it too. It stays pending, or restricted while something is owed, until both have said yes.
* **An account that only receives money from you.** Ask for `payouts` alone, or with `platform_transfers`, and both are active the moment the account is created, because the money is yours. It owes nothing: no identity check, no BVN and no onboarding link. An onboarding link for it is refused with `400 ONBOARDING_LINK_IS_FOR_SELLERS`. Give it a bank by sending `payout_destination` in `fields`, where you collect, or by sending your user a `payout_destination` link. See [Payouts](https://docs.bachs.io/connect/payouts.md#who-chooses-the-bank). A naira account number for it needs only a name and a BVN that agree.
* **Owing something later.** Our team can ask an account that is already live for something new. A way of taking payments that is already active stays active for 14 days. If the detail is still missing then, it goes back to restricted. Being paid out and receiving transfers never get a date.
* **Pauses and reviews.** Our team can pause payouts or review an account. Its capabilities then read restricted, and a payouts pause stops transfers too.
* **Not offered.** A capability is unsupported when it is not offered in your user's country, or our team has decided it is not available to this business.
* **Rejection.** When an account is rejected, by us or by you, every capability on it reads rejected.
* **Sandbox.** Every capability you ask for is active at once. Live mode runs the real checks. See [Testing Connect](https://docs.bachs.io/connect/testing.md).

You can take back a capability you asked for by mistake, as long as it is not active yet. An active one can only be turned off by our team.

***

## When an active capability goes back to restricted

A capability does not go off by itself when a detail changes. It goes off for one of these reasons, and `status_details` on the account names which one.

| What happened | Applies to | What the account reads | What to do |
| - | - | - | - |
| Payouts are not on yet, or are paused | `platform_transfers` | The same status and reason as `payouts` | Get `payouts` active. A transfer is a way round a payouts pause, so transfers stop with it. |
| Our team is holding it to review the account | Any | `pending`, `requirements_pending_verification` | Nothing to send. It stays off until our team switches it back on or turns it down. |
| A deadline passed with a detail still missing | Ways of taking payments | `restricted`, `requirements_past_due` | Send what `requirements` lists. Our team then switches it back on. |
| Our card partner stopped dollar cards | `usd_card_payments` | `restricted`, `restricted_other` | Nothing to send. It comes back on when the card partner lifts its stop. |
| The account was closed | Any | `restricted`, `restricted_other` | Nothing. A closed account does not come back. |
| We rejected or suspended the account | Every capability | `rejected` | Contact us. |
| You rejected the account, or your platform was stopped | Every capability | `rejected`, `rejected_platform_other` | Nothing your user can do. |

**Transfers are the common one.** `platform_transfers` reads like `payouts` whenever payouts are off, even if you received `capability.updated` with `transfers` active earlier. This is worked out when you read the account, so no event tells you. Read `capabilities` on the account before you send a transfer.

**A worked example.** On 1 March our team asks Adunni's store, which is live, for a proof of address. Naira card payments stay active until 15 March. She has not sent it by then, so within the hour they read `restricted` with `requirements_past_due`, and her checkout stops taking naira cards. Payouts stay active the whole time, so she can still withdraw. She uploads the proof on 17 March. Card payments come back on when our team switches them on, not by themselves.

## Nothing is owed, but it is not active

An empty `requirements` does not mean a capability is on. Read its `status` and `status_details`:

* **`pending` with `requirements_pending_verification`.** Everything is in. We are checking it, it is waiting for our team, which decides every way of taking payments, or our team is holding it to review the account. Dollar cards also wait for our card partner. There is nothing to send.
* **`restricted` with `restricted_other`.** Our card partner stopped dollar cards, or the account is closed. There is nothing to send.
* **`restricted` with `requirements_past_due` on a way of taking payments.** Its deadline passed. The missing detail is in now, so it waits for our team to switch it back on.
* **`restricted` with `requirements_past_due` on dollar cards.** Your user owes the second ID document or an answer to our card partner. These are not listed in `requirements`.
* **`platform_transfers` restricted or pending.** It follows `payouts`. Look at `payouts` instead.
* **`rejected` on everything.** A rejected account owes nothing, because nothing it gives can turn it back on.

`status_details` also carries a `message` you can show, such as "This is paused while we review the account. There is nothing to submit."

***

## In the API

* Ask with `capabilities` on `POST /v1/accounts`, for example `{"ngn_card_payments": {"requested": true}}`.
* Read `capabilities.<name>.status` on `GET /v1/accounts/{account_id}`. `status_details` says why one is not active.
* `capability.updated` tells you when a status changes. Your endpoint needs `event_source` `connect` or `all` to receive it for your accounts. It still names capabilities by their old names, such as `transfers` for `platform_transfers`. See [capability.updated](https://docs.bachs.io/guides/webhooks/events/capability-updated.md).

Every capability name, status and reason code is on [Account fields](https://docs.bachs.io/connect/reference/fields.md#capabilities).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.