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

# Dispute monitoring programs

> The dispute and fraud programmes the card networks run, the limit each one sets, and how each network counts your disputes.

Every card network limits how often payments on its cards can end in a dispute or a fraud claim. Each one runs a programme to enforce its limit.

If you go over a limit, the network puts your business in its programme. It then charges a fine for each month you stay over. If you stay over long enough, the network can stop accepting your payments on its cards at all.

> [!WARNING]
>
> Any fine a card network charges because of your dispute or fraud rate is yours to pay.

> [!NOTE]
>
> The card networks own these programmes and can change them without notice. This page helps you find your way. In every case, the rules each network publishes decide.

***

## Network limits at a glance

| Card network | Programme | What counts | Limit |
| - | - | - | - |
| Visa | Visa Acquirer Monitoring Program (VAMP) | Disputes and fraud reports | 1.5% (2.2% in Central Europe, the Middle East and Africa) |
| Visa | Visa Secure Excessive Fraud Program | Fraud on payments confirmed with 3D Secure, by amount. US only. | 0.9% |
| Mastercard | Excessive Chargeback Program (ECP) | Disputes | 1.5% |
| Mastercard | Excessive Fraud Merchant program (EFM) | Fraud disputes | 0.5% |
| American Express | Fraud Full Recourse | Fraud disputes, by amount | 0.9%. Full recourse at 1.8%. |

***

## What counts as a dispute

A dispute counts whatever its reason and whatever its outcome. A dispute you win still counts. A dispute on a payment you already refunded still counts.

So a refund helps only if it stops the customer from opening a dispute at all.

Each network sets its own month and its own formula. You can see your rate on each network on the [Payment health](https://docs.bachs.io/guides/account-health/payment-health.md) page.

***

## Visa

### Visa Acquirer Monitoring Program (VAMP)

VAMP replaced Visa's earlier dispute and fraud programmes in April 2025. It counts two kinds of event:

* **Disputes.**
* **Fraud reports.** The buyer's bank tells Visa a payment was fraud. The bank files the report whether or not a dispute follows. A fraud report and a dispute on the same payment count as two events.

Your rate is the month's disputes plus fraud reports, divided by the Visa payments settled in that same month.

A customer claim that Visa's Rapid Dispute Resolution or Compelling Evidence 3.0 settles before it becomes a dispute does not count.

| Region | Limit |
| - | - |
| North America, Europe, Asia Pacific, Latin America and the Caribbean | 1.5% |
| Central Europe, the Middle East and Africa | 2.2% |

North America, Europe and Asia Pacific moved from 2.2% to 1.5% on 1 April 2026. Visa charges fees to a business it marks as over the limit.

### Visa Secure Excessive Fraud Program (US only)

This programme covers fraud reported on US Visa payments that were confirmed with 3D Secure. Each calendar month, Visa compares the amount of fraud reported with the amount of sales on those payments.

| Level | Fraud as a share of sales | What happens |
| - | - | - |
| Early warning | 0.65% | Nothing yet. |
| Standard | 0.9% | No fines. You become liable for fraud disputes on these payments until you leave the programme. Normally 3D Secure moves that liability to the buyer's bank. |

You leave the programme after one calendar month under 0.9%.

***

## Mastercard

Mastercard runs two programmes: the Excessive Chargeback Program (ECP), which has two levels, and the Excessive Fraud Merchant program (EFM).

If you go over both in the same month, you pay only the EFM fine, but the month counts toward both programmes. You leave a Mastercard programme after three months in a row under its limit.

### Excessive Chargeback Program (ECP)

Your rate is the month's disputes divided by the previous month's Mastercard payments. So a slow January makes February's rate higher.

| Level | Rate |
| - | - |
| Excessive Chargeback Merchant (ECM) | 1.5% to 2.99% |
| High Excessive Chargeback Merchant (HECM) | 3% or more |

Fines, in USD:

| Months in the programme | ECM | HECM |
| - | - | - |
| 1 | 0 | 0 |
| 2 | 1,000 | 1,000 |
| 3 | 1,000 | 2,000 |
| 4 to 6 | 5,000 | 10,000 |
| 7 to 11 | 25,000 | 50,000 |
| 12 to 18 | 50,000 | 100,000 |
| 19 or more | 100,000 | 200,000 |

From the fourth month, there is also a fine of 5 USD for each dispute after the first 300 in a month.

### Excessive Fraud Merchant program (EFM)

You are put in this programme when both of these are true in the same month:

* Your fraud disputes are 0.5% or more of the previous month's online Mastercard payments.
* Less than 10% of your Mastercard payments were confirmed with 3D Secure (50% in countries that require strong customer authentication).

Fines, in USD:

| Months in the programme | Fine |
| - | - |
| 1 | 0 |
| 2 | 500 |
| 3 | 1,000 |
| 4 to 6 | 5,000 |
| 7 to 11 | 25,000 |
| 12 to 18 | 50,000 |
| 19 or more | 100,000 |

***

## American Express Fraud Full Recourse

American Express compares the amount of your fraud disputes with the amount of your American Express sales.

At 0.9% your business is identified. At 1.8% it is put on full recourse: you bear every fraud dispute in full.

The rate is counted in money, not in number of payments. One 2,000 USD fraud dispute on 50,000 USD of sales is 4%. Two 20 USD fraud disputes on the same sales are 0.08%.

Only fraud counts. Disputes for a product not received, not as described, or cancelled do not count here.

***

## Next steps

* [Managing dispute rates](https://docs.bachs.io/guides/account-health/managing-dispute-rates.md)
* [Payment health](https://docs.bachs.io/guides/account-health/payment-health.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.