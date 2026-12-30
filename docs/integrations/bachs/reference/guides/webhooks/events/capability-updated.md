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

# capability.updated

> Occurs when a capability on an account changes status.

> [!NOTE]
>
> Moving from the old Connect API? See [Moving to the new Connect](https://docs.bachs.io/connect/migrate/overview.md). The old API stops on 22 December 2026.

Sent when a capability's status, or the reason for it, changes. Use it to track each account's capabilities, and as the cue to read the account: an account can use a capability once it is `active`, and not before.

> [!WARNING]
>
> For now this event carries the old capability names (`card_collection`, `transfers`, `virtual_accounts` and so on). The account object already uses the new names. Accept both names until we tell you this is fixed, and read `capabilities` on [`GET /v1/accounts/{account_id}`](https://docs.bachs.io/api-reference/accounts/get-an-account) for the reason in `status_details`. See [Every change](https://docs.bachs.io/connect/migrate/changes.md#capability-names).

Delivered to endpoints with `event_source` set to `connect` or `all`. The default for a new endpoint is `account`, its own events only, so a platform that never sets `event_source` receives nothing about the accounts it owns. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).

```json Event theme={"dark"}
{
  "id": "evt_2b3c4d5e6f7g8h9i",
  "type": "capability.updated",
  "created_at": "2026-08-07T11:06:41.204000+00:00",
  "organization_id": "acct_3Wq8ZfT1yHnJ5sVe",
  "account": "acct_3Wq8ZfT1yHnJ5sVe",
  "data": {
    "account": "acct_3Wq8ZfT1yHnJ5sVe",
    "capability": "payouts",
    "status": "active",
    "requested": true,
    "international": false
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `capability.updated`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

The account the capability change happened on. On an event from an account you own, this is that account, not your platform.

**account** `string`

The origin account's id, repeated at the top level. Present only when the origin has a parent; absent on your platform's own events. This is how a platform tells which of its accounts the event concerns.

**data.account** `string`

The account's id. Matches `organization_id`.

**data.capability** `string`

The capability that changed, under its old name for now: for example `payouts`, `transfers` (new name `platform_transfers`) or `card_collection` (new name `usd_card_payments`). See [Capability names](https://docs.bachs.io/connect/reference/fields.md#capabilities).

**data.status** `string`

The same status the account object gives: `active` (on, the account can use it), `pending` (nothing owed, being checked or decided), `restricted` (off: something is owed, or it is stopped), `unsupported`, `rejected` or `unrequested`. See [Status](https://docs.bachs.io/connect/reference/fields.md#status).

**data.requested** `boolean`

Whether the account ever requested this capability. A `restricted` capability that was requested is in progress; one that was never requested is outside the account's setup.

**data.international** `boolean`

Only on `payouts`, and left out for every other capability. Whether the account can be paid out to mobile money and to banks outside Nigeria. See [International payouts](https://docs.bachs.io/connect/reference/fields.md#capabilities).

> [!NOTE]
>
> The payload does not carry `status_details`. When you need the reason, read `capabilities` on [`GET /v1/accounts/{account_id}`](https://docs.bachs.io/api-reference/accounts/get-an-account). See [Read where a capability stands](https://docs.bachs.io/connect/reference/fields.md#status).

> [!NOTE]
>
> A capability can reach the same status more than once over its life, for example `restricted` to `active` to `restricted` to `active`. Each transition is delivered as its own event, so treat a repeat of the same `status` as a real change rather than a duplicate.

## When it fires

`capability.updated` fires when a capability's status or reason changes: a capability being requested (`restricted`, with `requested` now `true`), everything owed coming in (`pending`), a capability going live when its checks pass or our team approves it (`active`), our team or a deadline switching one off (`restricted`), the account being rejected (`rejected`), or you withdrawing one (`unrequested`, with `requested` now `false`). It also fires when international payouts are turned on or off for an account's `payouts`, with the status unchanged.

It does not fire when only the account's requirements change; that is `account.updated`. It also does not fire when `platform_transfers` reads as off because `payouts` is off or paused: that is worked out when you read the account. See [When an active capability goes back to restricted](https://docs.bachs.io/connect/capabilities.md#when-an-active-capability-goes-back-to-restricted).

## What to do on receipt

Read the account named in `account` (or `organization_id` if `account` is absent) and update whatever in your system depends on that capability. Only `active` means the account can use it; treat every other status as off.

## Related

* [account.updated](https://docs.bachs.io/guides/webhooks/events/account-updated.md)
* [Capabilities](https://docs.bachs.io/connect/capabilities.md)
* [Onboarding](https://docs.bachs.io/connect/onboarding.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.