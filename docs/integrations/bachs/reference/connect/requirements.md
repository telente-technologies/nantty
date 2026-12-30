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

* about the business: its website or social page, or a description of what it sells if it has no website; its category; and acceptance of our terms;
* for a registered business: its registered name and number, how it is registered, its address and the documents its kind of company has;
* for the representative, the one person who acts for the business: name, date of birth, home address and an identity check. In Nigeria, also their [BVN](#the-bvn), and their NIN (National Identification Number), typed during the check;
* for each owner with 5% or more: name and an identity check. In Nigeria, also their NIN, typed during the check.

For an individual, the representative is the individual. Directors are named but give no ID. Where you collect the details yourself, your user does not accept our terms, because they never see a Bachs page.

**A caterer on Ledger** takes payments too, so she owes the same full list. The difference is who asks her: Ledger, in its own product. See [Onboarding](https://docs.bachs.io/connect/onboarding.md).

***

## What changes it

* **Asking for more.** Asking for a new capability can add new details. On an account already in use, they are due later (owed by a date, see [In the API](#in-the-api)), and nothing switches off meanwhile.
* **A detail turned down.** If a check fails, the detail is due again with a reason you can show your user. See [The BVN](#the-bvn) for what happens when a name and a BVN do not agree.
* **Deadlines.** A detail our team asks for on a live account gets a date 14 days away, but only where a way of taking payments is already active. If it is still missing then, that capability goes back to restricted, and comes back on when our team switches it on after the detail is in. See [When an active capability goes back to restricted](https://docs.bachs.io/connect/capabilities.md#when-an-active-capability-goes-back-to-restricted).
* **The kind of business.** A company owes what its structure has: a Nigerian business name owes no memorandum, for example.
* **Payouts abroad.** Paying to a bank outside Nigeria, or to mobile money, also needs an email and an address.
* **Our questions.** Sometimes our team needs to know something that is not on the list, such as what a customer bought. We ask in a request for information. Nothing is held while it is open.

> [!WARNING]
>
> Nothing owed does not mean ready. A capability can still be pending while we check what was given, or restricted while our team reviews the account. Wait for the capability to be active. See [Nothing is owed, but it is not active](https://docs.bachs.io/connect/capabilities.md#nothing-is-owed-but-it-is-not-active).

***

## The BVN

**A BVN (Bank Verification Number) is the 11-digit number a Nigerian bank gives each of its customers.** Nigeria requires one from the person who runs a business, and a Nigerian bank issues a naira account number only to a named person whose BVN agrees with that name. So we ask for it in two cases:

* the representative of a Nigerian account that takes payments, or that Bachs covers;
* the representative of a Nigerian account that wants a naira account number, even one you answer for.

**It must be the representative's own BVN**, and the name you send for them must be the name the BVN is registered to. For an individual, that is your user. For a company, it is the person who acts for it. Owners and directors do not give a BVN.

**Use each user's own details.** Do not send your own BVN, a teammate's, or one person's BVN for several users. The account would then be in that person's name, not your user's, and the identity check, which is a live selfie, can only be passed by the person whose details they are.

**How we check it.** We look the BVN up in the national BVN register and compare the name. Each name you sent must appear in the registered name, so a middle name in the register is fine. A different date of birth does not hold it up.

| What we find | What happens |
| - | - |
| The names agree | The BVN is accepted. |
| The register does not hold the number | The BVN is due again, with `code: verification_failed_id_number_match` and the reason "We couldn't find this BVN. Please check the 11 digits and enter it again." |
| The number exists, but the name differs | It waits in `pending_verification` for our team. A married name or a different order can be fine. If it is someone else's BVN, we turn it down with `code: verification_failed_name_match` and the reason "This BVN is registered to a different name. Enter your own 11-digit BVN. You can find it by dialling *565*0# from the phone number linked to your bank account." |
| A third different BVN for the same person | It is not checked. It waits for our team, because trying numbers until a name fits is how a stolen BVN is used. |

If the name you sent is wrong, correct the person's `first_name` or `last_name`. A changed name or BVN is checked again.

***

## In the API

* `requirements` on `GET /v1/accounts/{account_id}` lists what is owed, with turned-down details in `errors`. A detail is **due** when the account still has to give it:
  * `currently_due`: needed now, because it was never given or was turned down. The capabilities that need it stay off until it is in.
  * `past_due`: owed by a capability that is already on, and its date has passed. That capability goes off within the hour.
  * `eventually_due`: we may ask for it later. It holds nothing up.
  * `pending_verification`: given, and being checked. Nothing to send.
* `requirements.current_deadline` is the soonest date by which something must be given, or `null`.
* `requirements.entries` says, for each detail, which capabilities it holds up.
* [`GET /v1/accounts/{account_id}/rfis`](https://docs.bachs.io/api-reference/requests-for-information/list-requests-for-information) lists our questions.

### Our questions in the requirements

Each open question in a request for information is a detail like any other, with the key `information_request.<question id>`, for example `information_request.qst_8Hn2kQ4p`.

* It is in `currently_due` while we wait for the answer, and in `past_due` once its `due_at` has passed. It leaves the lists once it is answered or we withdraw it.
* An open question does not switch a capability off by itself, even when it is past due. Our team decides on the account once it is answered, or when it is not.
* The ID we may ask for to take USD card payments is the one exception to `currently_due`: everything else works without it, so it is in `eventually_due`, its entry says `"optional": true`, and it never changes a capability's status.
* Its entry in `requirements.entries` carries a `request` object: the question's `id`, the `request` it belongs to, `reason`, `answer` (what it takes: `text`, `document`, `both`, `id_document` or `selfie`), `optional`, `asked_at` and `due_at`.

```json theme={"dark"}
{
  "field": "information_request.qst_8Hn2kQ4p",
  "status": "currently_due",
  "restricts_capabilities": [],
  "request": {
    "id": "qst_8Hn2kQ4p",
    "request": "rfi_5Lb7xR2m",
    "reason": "Our team needs a few more details about your account.",
    "answer": "text",
    "optional": false,
    "asked_by": "bachs",
    "asked_at": "2026-12-12T09:30:00+00:00",
    "due_at": null
  }
}
```

There are three ways to get the answer to us:

1. **Answer it yourself.** Read the whole request with `GET /v1/accounts/{account_id}/rfis` (each question's words, and an `input` when it needs its own form), then send `POST /v1/accounts/{account_id}/rfis/{rfi_id}/answers` with `{"answers": [{"question_id": "qst_…", "text": "…"}]}`. Upload a file first with `POST /v1/files` and the header `X-Account-Id` set to the account, and send its id in `file_ids`. Each answer is final.
2. **Hand your user an `update` account link.** The form it opens shows our open questions, and your user answers there, files included. They do not need a Bachs login.
3. **Your user answers in their Bachs dashboard**, if they have one.

Whichever way it comes in, [`account.updated`](https://docs.bachs.io/guides/webhooks/events/account-updated) tells you when a question is asked, answered or withdrawn.

Every key, bucket and code is on [Account fields](https://docs.bachs.io/connect/reference/fields.md#requirements).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.