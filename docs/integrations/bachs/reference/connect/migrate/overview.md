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

# Moving to the new Connect

> What changes in the Connect API, why, and when the old calls stop working.

This section is for engineers at a platform that opens connected accounts with the Bachs API. It explains what changes in Connect, why it changes, and what your calls return before and after 22 December 2026, 11:59pm Lagos time (22:59 UTC). The other two pages list every change and walk you through the move.

* [Every change, old to new](https://docs.bachs.io/connect/migrate/changes.md)
* [Move your integration step by step](https://docs.bachs.io/connect/migrate/steps.md)

> [!NOTE]
>
> Your current calls keep working until 22 December 2026, 11:59pm Lagos time (22:59 UTC). Nothing changes for your platform until you move, or until that date.

***

## What changes, and why

| What changes | Why |
| - | - |
| You name the capabilities an account needs in one top-level `capabilities` object. `configuration` and its roles (`merchant`, `recipient`) are gone. | What we ask of an account follows from what it can do with money, not from a role. |
| Capability names carry the currency where the rule differs by currency: `card_collection` is now `usd_card_payments`, `transfers` is `platform_transfers`. | A naira capability and a dollar one are checked and switched on differently, so they are two capabilities. |
| One rule decides what an account owes: whoever can move the money is who we check. | An account that takes payments, or whose losses Bachs covers, owes the full check. An account you answer for that only receives money from you owes only what the bank asks. |
| A person proves who they are on a Bachs identity link. You can no longer upload their ID. | A document can be genuine and belong to someone else. Only a live face says whose it is. |
| Who collects an account's details is worked out, never chosen. | You collect only when you cover the account's losses and it has no Bachs dashboard. Otherwise we collect on our onboarding page, so nobody is asked the same thing twice. |
| Onboarding links are for accounts that take payments, and each link opens once. | An account that only receives owes us no form; it gets a `payout_destination` link to say where it is paid. A link is for one person at one moment. |
| A field we do not know is refused by name. | A field we ignored must never look like a field we took. |
| Questions from our team are requests for information (`/rfis`). | A request is waiting on you, waiting on us, or closed. Nothing is held while one is open. |

Some of this you can use today on any platform, whether you have moved or not: [requests for information](https://docs.bachs.io/connect/migrate/changes.md#tasks-and-requests-for-information), [rejecting an account](https://docs.bachs.io/connect/migrate/changes.md#what-stays-the-same), the `payout_destination` link type and the `identity_check` link.

***

## Timeline

**Until 22 December 2026, 11:59pm Lagos time.** Your old calls keep their names and shapes. What you send is stored in our current compliance store; a key it does not keep is dropped without an error. What comes back in `requirements` already follows the current rules.

**When you are ready.** Change your code (see [Move your integration](https://docs.bachs.io/connect/migrate/steps.md)), test it in sandbox, and tell us. We switch your platform, and every account under it moves at once. We can switch it back if something goes wrong.

**After that.** Every platform is on the new Connect. A call in the old shape is refused with an error that names what to send instead, and its `doc_url` points to these pages, for example:

```json theme={"dark"}
{
  "detail": "`configuration` is no longer used. Send `capabilities` instead, for example {\"capabilities\": {\"payouts\": {\"requested\": true}}}.",
  "error_code": "configuration_not_used",
  "doc_url": "https://docs.bachs.io/connect/migrate/changes"
}
```

`/tasks`, `/requirements/verifications` and `/compliance/status` answer `410 ENDPOINT_REMOVED`, with `doc_url` set to this page.

> [!NOTE]
>
> We are also cutting the `status_details` codes on a capability down to Stripe's own list. The status values (`active`, `pending`, `restricted`, `unsupported`, `rejected`) do not change. The old-to-new list of codes is on [Every change](https://docs.bachs.io/connect/migrate/changes.md#capability-status-codes).

***

## Questions platforms ask

> [accordion] Who carries an account's losses?
>
> Whoever controls the money. A refund or a lost dispute comes out of whoever the customer paid. For an account that takes payments you choose at creation with `responsibilities.losses.collector`: `platform` (you cover any shortfall and hold the controls) or `bachs` (we cover it, the account deals with us directly and owes the full check, and you can only take back what you sent it). It cannot be changed later. An account that only receives money from you is always yours to answer for.

> [accordion] Who collects my users' details?
>
> You collect them in your own product only when you cover the account's losses and the account has no Bachs dashboard. Otherwise we collect them on our onboarding page. You can still send details we collect, and the account confirms them. Either way we decide what is required and check it. Read `responsibilities.requirements.collector` on the account.

> [accordion] What happens to the accounts I already have?
>
> They move with your platform when it is switched. A capability that is already on stays on. Before we switch you, we tell you what each account will be asked for.

> [accordion] Do my users have to give their details again?
>
> No. What they already gave is kept. They are asked only for what the current rules need and they have not given yet.

> [accordion] Why can I no longer upload an ID?
>
> Because a document can belong to someone else. The person takes a photo of their ID and a selfie on their own phone, on their identity link.

> [accordion] Does every account need an onboarding link?
>
> No. Only accounts that take payments. An account that only receives money from you needs a `payout_destination` link, or nothing if you send its payout bank yourself.

> [accordion] Do transfers and payouts change?
>
> No.

> [accordion] Will you hold money while a request for information is open?
>
> No. Nothing is held because of a request.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.