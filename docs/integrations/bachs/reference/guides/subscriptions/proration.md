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

# How proration works

> How Bachs settles the price difference when a subscription changes mid-cycle.

When a subscription's price changes partway through a billing period (because the customer moved to a different plan, or changed their seat count), there's an unused portion of the current period they've already paid for. **Proration** reconciles that difference. Bachs prorates by the exact time remaining in the period, so the customer is only charged or credited for what they actually use.

You choose how the difference is settled with `proration_behavior` on the [Update Subscription](https://docs.bachs.io/api-reference/subscriptions/update-subscription.md) endpoint.

***

## Proration behaviors

| Value | What happens |
| - | - |
| `invoice_now` | The change applies immediately and Bachs settles the difference right away: an upgrade is charged now on a one-off invoice, a downgrade becomes a credit. |
| `next_cycle` | The change applies immediately, but the prorated difference is deferred and rolled into the **next renewal invoice** instead of being charged now. |
| `none` | The terms change with **no proration** at all: no charge, no credit for the remainder of the current period. |

> [!NOTE]
>
> Always send `proration_behavior` explicitly so the outcome is predictable. If you omit it, Bachs settles the change immediately (`invoice_now`).

> [!WARNING]
>
> `reset` (charge the full new price and restart the cycle) is not supported yet; sending it returns `400`.

***

## Upgrades and downgrades

Proration cuts both ways, and Bachs handles each side differently.

**Upgrade (net charge).** Moving to a more expensive plan owes money for the rest of the period. With `invoice_now` this is charged to the card immediately; with `next_cycle` it's added to the next renewal.

**Downgrade (net credit).** Moving to a cheaper plan means the customer overpaid for the rest of the period. Bachs **always** turns that into customer credit, regardless of the `proration_behavior` you chose, rather than refunding to the card.

### Customer credit

A downgrade credit is added to the customer's **credit balance**, a running per-customer, per-currency balance held on your account. It isn't paid back to the card. Instead, Bachs draws it down automatically against the customer's future invoices before charging their card:

* On the next invoice, available credit is applied first.
* If credit fully covers an invoice, that invoice is marked paid and the card is never charged.
* Any leftover credit carries forward to the invoice after that.

This means a customer who downgrades typically sees smaller (or zero) charges on their next few renewals until the credit is used up.

***

## Seat changes

A seat change is prorated the same way. Bachs compares the price for the old seat count with the price for the new one.

* **More seats** is a charge for the extra seats, for the rest of the period. `invoice_now` charges it now. `next_cycle` adds it to the next renewal.
* **Fewer seats** is always a credit, like a downgrade.

From the next renewal, the full price for the new seat count applies. See [Change the seat count](https://docs.bachs.io/guides/subscriptions/manage.md#change-the-seat-count).

***

## How the amount is calculated

For the portion of the period remaining at the moment of the change:

```text theme={"dark"}
credit for the old plan = old_amount × fraction_of_period_remaining
charge for the new plan = new_amount × fraction_of_period_remaining
net = charge − credit
```

* For a seat change, `old_amount` and `new_amount` are the price for the old and new seat counts.
* A positive `net` is a charge (upgrade); a negative `net` is a credit (downgrade).
* `fraction_of_period_remaining` is the exact share of the current billing period still ahead, between `0` and `1`.
* Amounts are rounded to two decimal places.

***

## Related

> [card] [Managing subscriptions](https://docs.bachs.io/guides/subscriptions/manage.md#change-the-plan)
>
> Change a subscription's plan or seat count and pass the proration behavior you want.

> [card] [Payment recovery](https://docs.bachs.io/guides/subscriptions/failed-payments.md)
>
> What happens when an immediate proration charge fails.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.