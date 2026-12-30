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

# account.updated

> Occurs when an account's onboarding state or its access mode changes.

> [!NOTE]
>
> Moving from the old Connect API? See [Moving to the new Connect](https://docs.bachs.io/connect/migrate/overview.md). The old API stops on 22 December 2026.

Sent when an account's requirements change: a field is submitted, accepted or rejected, or a new one is asked for. Use it to drive an onboarding progress screen instead of polling the account object.

Delivered to endpoints with `event_source` set to `connect` or `all`. The default for a new endpoint is `account`, its own events only, so a platform that never sets `event_source` receives nothing about the accounts it owns. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).

```json Event theme={"dark"}
{
  "id": "evt_1a2b3c4d5e6f7g8h",
  "type": "account.updated",
  "created_at": "2026-08-07T11:04:22.518000+00:00",
  "organization_id": "acct_3Wq8ZfT1yHnJ5sVe",
  "account": "acct_3Wq8ZfT1yHnJ5sVe",
  "data": {
    "account": "acct_3Wq8ZfT1yHnJ5sVe",
    "outstanding": ["company.registration_number"],
    "dashboard": "express",
    "dashboard_access": "not_invited"
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `account.updated`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

The account the requirement change happened on. On an event from an account you own, this is that account, not your platform.

**account** `string`

The origin account's id, repeated at the top level. Present only when the origin has a parent; absent on your platform's own events. This is how a platform tells which of its accounts the event concerns.

**data.account** `string`

The account's id. Matches `organization_id`.

**data.outstanding** `string[]`

The field keys still being asked for, for example `company.registration_number`, `persons.per_3a91c0d7.identity_check`, or `information_request.qst_8Hn2kQ4p` for a question our team asked. An empty array means nothing is left for the account to provide. It does not mean a capability is live. Fields that are only `eventually_due`, such as a new ask on an account that is already live, are listed here too.

**data.dashboard** `string`

The account's access mode: `none`, `express` or `full`. A platform not yet moved to the new Connect reads `light` for `express` until 22 December 2026. See [Give an account a dashboard](https://docs.bachs.io/connect/seller-dashboard.md).

**data.dashboard\_access** `string`

`not_invited` until the person behind the account first logs in, then `active`. In `full` mode it is `invited` while the dashboard invite is out, and `active` once they accept it.

> [!WARNING]
>
> An empty `outstanding` means nothing is outstanding, not that a capability is live. A capability goes live when its checks pass, and some also wait for our team to review them. Gate features on [capability.updated](https://docs.bachs.io/guides/webhooks/events/capability-updated.md) instead.

## When it fires

`account.updated` fires when the account's requirement state changes: the account submits one or more fields, a field passes or fails its check, or a new field is asked for, for example after you ask for another capability. Each of these recomputes `outstanding` and emits the event with the new list.

It also fires when our team asks the account a question, when the question is answered (by you, by your user on an account link, or in their dashboard), and when we withdraw it. The question's key, `information_request.<question id>`, is in `outstanding` while it is open. See [Our questions in the requirements](https://docs.bachs.io/connect/requirements.md#our-questions-in-the-requirements).

It does not fire on its own when a capability's status changes with no requirement change behind it, and it does not fire on a schedule. A capability moving to `active` or `restricted` is reported on `capability.updated`, not here.

## What to do on receipt

Read `data.outstanding` and update your onboarding progress screen for the account named in `account` (or `organization_id` if `account` is absent). The list alone answers "is anything left to provide": show the field keys while it has entries, and show the account as being checked once it is empty.

For a screen that needs more than the list of keys, read the account with `GET /v1/accounts/{account_id}` and use its `requirements` block, which splits the same fields into `currently_due`, `eventually_due`, `past_due` and `pending_verification`, carries fields we turned down in `errors` (`requirement`, `code`, `reason`), and gives a per-field view in `entries`. See [Requirements](https://docs.bachs.io/connect/requirements.md).

Do not use this event to unlock a payment method or a payout. Use it only to tell the account what it still needs to provide.

## Related

* [capability.updated](https://docs.bachs.io/guides/webhooks/events/capability-updated.md)
* [Requirements](https://docs.bachs.io/connect/requirements.md)
* [Onboarding](https://docs.bachs.io/connect/onboarding.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.