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

# View transactions

> The complete record of every charge attempt on your account: successful, failed, pending, and everything in between.

Every payment attempt on your account is listed on the dashboard's **Transactions** page: payments that succeeded, failed, expired before payment, were underpaid, or were later refunded. Use it to find a payment, see where it stands, and reconcile a period.

***

## Charge statuses

Each payment carries a status that reflects its current state in the payment lifecycle. These map directly to the values returned by the API.

| Status | What it means |
| - | - |
| `created` | Charge record exists but no payment action has been taken yet |
| `processing` | Payment received and currently being confirmed |
| `succeeded` | Payment completed and funds settled |
| `accepted` | Payment accepted; an alternative terminal success state for some rails |
| `failed` | Payment attempt was declined or could not be processed |
| `expired` | Checkout was opened but the customer did not complete payment in time |
| `cancelled` | Customer explicitly abandoned or cancelled the checkout |
| `refunded` | Full refund issued against the original charge |
| `partially_refunded` | A portion of the original charge was refunded |
| `auto_refunded` | We automatically refunded the full charge |
| `underpaid` | Customer sent less than the required amount |
| `overpaid` | Customer sent more than the required amount |

> [!NOTE]
>
> `succeeded` and `accepted` are both terminal success states. Settlement has occurred in both cases.

***

## From the dashboard

Open **Transactions** in your dashboard to see the full payment log for your organization.

**Filter by status.** Narrow the list to a specific charge state. Useful when triaging failed payments or reviewing refund activity without sifting through the full log.

**Filter by date.** Scope results to a specific time period for reconciliation or end-of-month reviews.

**View a charge.** Click any row to open the full payment detail: amount, fees, customer info, payment method, rail used, and a complete status timeline.

**Issue a refund.** Any charge with `is_refundable: true` can be refunded directly from its detail view. You don't need to leave the Transactions page.

*Image: The dashboard Transactions page: Payment, Withdrawals and Refunds tabs, search, status and date filters, and payments with their amount, status, product and reference.*

> [!WARNING]
>
> Not every completed charge is refundable. Always check `is_refundable` before attempting a refund. Charges paid via certain rails or in specific currencies may not support refunds.

***

## Via API

The full charge log is available through the payments endpoints. Use these when building internal tooling, support dashboards, or automated reconciliation workflows.

> [card] [Payments API](https://docs.bachs.io/api-reference/payments/list-payments.md)
>
> Explore the payments API

***

## Reconciliation

When reconciling withdrawals against charges, use `amount_collected` (the settlement-side figure after fees) rather than `amount`, which is the gross charge before deductions.

| Field | What it represents |
| - | - |
| `amount` | What the customer was charged |
| `amount_paid` | What the customer actually sent |
| `amount_remaining` | Outstanding balance (relevant for `underpaid`) |
| `amount_collected` | What was settled to your account after fees |

For charges with partial payment or overpayment scenarios, `amount_paid` and `amount_remaining` give you the granular breakdown.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.