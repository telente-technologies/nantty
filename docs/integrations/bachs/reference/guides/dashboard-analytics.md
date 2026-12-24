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

# Dashboard home and analytics

> Your real-time view of revenue, payment activity, and customer growth, filterable by date range and fully customizable.

The dashboard's Home page shows your balance, a revenue chart, and a grid of the metrics you choose to track. It reflects your live account in real time.

***

## Revenue chart

The chart at the top of the Home page plots your revenue over time. By default it shows the last 6 months, with a tooltip on hover showing the exact figure for any given date.

Use the **Last 6 months** dropdown to change the time window. The chart updates immediately.

*Image: The dashboard Home page: a revenue chart for the last six months, with the Bachs Balance card showing available and pending funds and a Withdraw funds button.*

## Bachs balance

On the right side of the Home page, your current balance is displayed alongside a breakdown of what's available versus pending.

| Field | What it shows |
| - | - |
| **Bachs Balance** | Total balance across available and pending funds |
| **Available** | Funds cleared and ready to withdraw |
| **Pending** | Funds received but not yet settled |
| **Last withdrawal** | Amount from your most recent withdrawal |

Click **Withdraw funds** to initiate a withdrawal from your available balance.

***

## Overview

Below the revenue chart, the **Overview** section is a grid of metric cards giving you a broader picture of account activity over a selected date range.

*Image: The Overview section of the dashboard Home page: a custom date range, the Customize button, and metric cards for revenue by month, gross volume and the payment breakdown by outcome.*

### Date range

Use the **Custom range** picker to set a start and end date. The entire overview grid updates to reflect that window. Unlike the revenue chart, the overview supports arbitrary date ranges, not only preset periods.

### Metric cards

The default overview includes the following cards:

**Revenue** Monthly revenue bars for the selected period. Each bar represents one month's collected amount.

**Gross Volume** Total payment volume processed: all charges regardless of outcome, including failed and refunded charges. This differs from revenue, which reflects only settled amounts.

**Payment Breakdown** A summary of charges split by outcome for the selected period:

| Outcome | Color | What it counts |
| - | - | - |
| `Succeeded` | Green | Payments that completed and settled |
| `Pending` | Orange | Payments initiated but not yet confirmed |
| `Refunded` | Purple | Charges that were fully or partially refunded |
| `Failed` | Red | Payment attempts that were declined or errored |

**Net Volume** Gross volume minus refunds and fees. This is the closest approximation of actual earnings for the period.

**New Customers** Count of unique customer records created within the selected range, i.e. first-time payers.

**Latest Payment** The most recent charge on your account, shown with amount and status. Useful for confirming a payment came through without navigating to Transactions.

**Payments** A chart or count of total payment events for the period, across all statuses.

***

## Customizing the overview

Click **Customize** at the top right of the Overview section to open the customization panel.

The panel is split into two columns:

* **Visible metrics**: cards currently shown on your overview, in display order. Drag to reorder. Click **×** to remove a card.
* **Available metrics**: cards not currently shown. Click **+** to add them.

*Image: The Customize overview dialog: seven visible metrics to reorder or remove on the left, and Failed Payments and Top Customers by Spending to add on the right.*

### Available metrics to add

| Metric | Description |
| - | - |
| **Failed Payments** | Payment attempts that did not succeed |
| **Top Customers by Spending** | Your customers ranked by total amount paid |

Once you've arranged your visible metrics, click **Apply** to save. The number in the Apply button reflects how many cards are currently active.

To revert to the original layout, click **Reset to default** at the bottom left of the panel.

> [!NOTE]
>
> Your overview layout is saved per account. Changes persist across sessions and are not affected by date range or filter selections.

***

## Related

> [card] [Transactions](https://docs.bachs.io/guides/transactions.md)
>
> The full log of every charge attempt on your account.

> [card] [Customers](https://docs.bachs.io/guides/customers.md)
>
> View customer records, payment history, and manage subscriptions.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.