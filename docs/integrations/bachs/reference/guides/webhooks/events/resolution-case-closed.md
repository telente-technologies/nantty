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

# resolution_case.closed

> Occurs when a resolution case closes: the customer or you won, the customer withdrew, or the customer went to their bank.

Sent when a resolution case closes. It arrives together with the [`resolution_case.updated`](https://docs.bachs.io/guides/webhooks/events/resolution-case-updated) for the same step, and carries the same data. Listen for this event when all you need is the outcome.

Like other events on an account, the account itself receives it on `event_source` `account` or `all`, and a platform receives it for the accounts it owns on `connect` or `all`. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).

```json Event theme={"dark"}
{
  "id": "evt_4f9a1c7e3b5d0f8a2c6e4b1d9f7a3c5e",
  "type": "resolution_case.closed",
  "created_at": "2026-06-10T11:20:05.774000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "case_id": "rsc_3Hn8QvL2xKp6WzTa",
    "charge_id": "ch_9f4c1d2e7b6a4f8e9c0d1a2b3c4d5e6f",
    "status": "customer_won",
    "issue": "item_not_received",
    "amount": "45.00",
    "currency": "USD",
    "due_at": null,
    "opened_at": "2026-06-02T08:11:44+00:00",
    "closed_at": "2026-06-10T11:20:04+00:00",
    "awarded_amount": "30.00",
    "pending_winner": null,
    "latest_step": {
      "id": "rse_2Wf6KtB9nHs4JvYc",
      "kind": "decided",
      "actor": "bachs",
      "created_at": "2026-06-10T11:20:04+00:00"
    }
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `resolution_case.closed`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

The account that took the payment. On a connected account's payment, this is the connected account, not your platform.

**account** `string`

The same account id, repeated at the top level. Present only when the account has a parent. This is how a platform tells which of its accounts the event concerns.

**data.case\_id** `string`

The case's ID, prefixed `rsc_`. It is the same across every event for the case.

**data.charge\_id** `string`

The payment the case is about.

**data.status** `string`

Where the case stands. `merchant_response_needed`: it is your turn. `customer_response_needed`: you asked the customer a question and it is their turn. `customer_decision_needed`: on a case opened through our card processor, the customer has to decide what to do next. `under_review`: our team is deciding. `appeal_window`: you turned the request down, or our team decided, and the side that lost can appeal until `due_at`. The case is closed in `customer_won`, `merchant_won`, `customer_withdrew` or `escalated_to_bank` (the customer went to their bank, and a dispute takes over). On a case opened through our card processor, a status we do not know yet arrives as the processor sends it, so handle unknown values.

**data.issue** `string`

What the customer says went wrong: `forgot_to_cancel`, `item_not_received`, `significantly_not_as_described`, `unauthorized_transaction` or `product_unacceptable`. A value we do not know yet arrives as sent.

**data.amount** `string`

The amount the customer is asking for, as a decimal string in `data.currency`.

**data.currency** `string`

The case currency, as an ISO 4217 code.

**data.due\_at** `string | null`

When the side whose turn it is must act, in UTC. In `appeal_window`, the end of the time to appeal. `null` when nobody has a deadline, such as while our team is deciding or once the case is closed.

**data.opened\_at** `string | null`

When the customer opened the case, in UTC.

**data.closed\_at** `string | null`

When the case closed, in UTC. `null` while it is open.

**data.awarded\_amount** `string | null`

What our team decided the customer gets back, as a decimal string in `data.currency`. It can be less than `data.amount`. `null` until our team decides an amount.

**data.pending\_winner** `string | null`

`customer` or `merchant` while the case is in `appeal_window`: who wins if nobody appeals by `due_at`. `null` otherwise.

**data.latest\_step** `object | null`

The newest step on the case that you and the customer can see. `null` on a case opened through our card processor.

**data.latest\_step.id** `string`

The step's ID, prefixed `rse_`.

**data.latest\_step.kind** `string`

What happened: `opened`, `message`, `info_requested`, `customer_replied`, `refunded`, `denied`, `accepted`, `escalated`, `appealed`, `decided`, `withdrawn`, `deadline_passed` or `closed_by_dispute`.

**data.latest\_step.actor** `string`

Who took the step: `customer`, `merchant` or `bachs`.

**data.latest\_step.created\_at** `string | null`

When the step was taken, in UTC.

## When it fires

When a case moves into `customer_won`, `merchant_won`, `customer_withdrew` or `escalated_to_bank`. A case can reopen after it closes, for example when the refund to the customer fails and our team looks at it again. If it then closes again, this event is sent again, with a new `closed_at`.

A case opened through our card processor that is already closed when we first hear of it sends only [`resolution_case.created`](https://docs.bachs.io/guides/webhooks/events/resolution-case-created), not this event.

## What to do on receipt

Record the outcome. On `escalated_to_bank`, the customer has gone to their bank instead, and you receive [`dispute.created`](https://docs.bachs.io/guides/webhooks/events/dispute-created) for the same payment. Follow the dispute from there.

## Related

* [resolution\_case.created](https://docs.bachs.io/guides/webhooks/events/resolution-case-created.md)
* [resolution\_case.updated](https://docs.bachs.io/guides/webhooks/events/resolution-case-updated.md)
* [dispute.created](https://docs.bachs.io/guides/webhooks/events/dispute-created.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.