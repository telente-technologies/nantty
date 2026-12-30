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

# Recover failed payments

> How Bachs retries failed renewal charges, emails the customer a link to update their card, and what happens when retries run out.

When a renewal charge fails, Bachs doesn't cancel the subscription straight away. It moves to `past_due` and enters an automated **payment recovery** (dunning) flow: a fixed schedule of retries, plus an email to the customer with a hosted link to update their card. Most failures are transient (an expired card, a temporary decline), so recovery gives them a chance to fix it before anything is lost. The same card-update flow is reachable from the [customer portal](https://docs.bachs.io/guides/customer-portal/overview.md), so a customer who never opens the email can still fix it themselves.

***

## The retry schedule

The first failed charge sets the invoice's status so Bachs can retry it on a fixed cadence:

* **Retry 1**: 1 day after the first failure
* **Retry 2**: 3 days after retry 1
* **Retry 3**: 5 days after retry 2

That's three retries over roughly nine days. While retries are pending, the subscription stays `past_due` and each failed attempt emits `invoice.payment_failed` and re-sends the customer email. A success at any point marks the invoice paid, reactivates the subscription (`past_due → active`), and emits `invoice.paid`.

If the third retry fails, recovery is **exhausted**.

***

## When recovery is exhausted

What happens when retries run out is a per-account setting, so you can match your business.&#x20;

> [tab] Cancel (default)
>
> The subscription moves to `canceled` with a cancellation reason of `payment_failed`, and Bachs emits `customer.subscription.deleted`. This is terminal: a later payment can't revive it, and the customer starts a new subscription.

> [tab] Mark unpaid
>
> The subscription moves to `unpaid` and stays there, emitting `customer.subscription.updated`. It's recoverable: if the customer later pays (for example by updating their card), the subscription reactivates. Use this if you'd rather keep trying to win the customer back than end the relationship.

You set this under your subscription settings; the default is **Cancel**.

***

## Helping customers recover

### The failed-payment email

On every failed charge, Bachs emails the customer to tell them the payment failed. While the subscription is still recoverable (`past_due` or `unpaid`), that email includes a button linking to a **hosted "update payment method" page**. The copy differs depending on whether retries are still pending or recovery has been exhausted.

The email is best-effort and never blocks billing; if it can't be sent, retries still run on schedule.

### The recovery link

The hosted page lets the customer enter a new card without you building any UI. Bachs mints the link on demand when the failed-payment email is sent:

* It's only created while the subscription is `past_due` or `unpaid`.
* The link is valid for 30 days.
* When the customer completes it, Bachs saves the new card, charges the outstanding invoice, and on success reactivates the subscription (`past_due`/`unpaid` → `active`).

## Statuses at a glance

| Status | When | Recoverable? |
| - | - | - |
| `past_due` | A renewal charge failed; retries are running | Yes. A retry or card update reactivates it |
| `unpaid` | Retries exhausted, account set to *mark unpaid* | Yes. A later payment reactivates it |
| `canceled` | Retries exhausted, account set to *cancel* | No. Terminal |

***

## Related

> [card] [Managing subscriptions](https://docs.bachs.io/guides/subscriptions/manage.md)
>
> Change the plan, or cancel from the API.

> [card] [Subscription webhook events](https://docs.bachs.io/guides/webhooks/overview.md)
>
> The `invoice.*` and `customer.subscription.*` events recovery emits.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.