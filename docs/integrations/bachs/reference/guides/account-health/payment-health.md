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

# Payment health

> Use the Payment health page to see your dispute rate on each card network, why your customers dispute, and the limits on your account.

The **Payment health** page shows how disputes affect your account, card network by card network, and which limits are on your account because of them.

To open it, go to **Payments** in the dashboard sidebar and press **Health**. The date at the top of the page is the last day the numbers cover.

***

## What a dispute rate is

A dispute (the card networks call it a chargeback) is when a customer asks their bank to reverse a payment, instead of asking you for a refund.

Your dispute rate is the share of your payments that end in a dispute. Some disputes are normal for any business. What matters is the rate. Each card network sets a limit on it, and runs a programme for businesses that go over. See [Dispute monitoring programs](https://docs.bachs.io/guides/account-health/dispute-monitoring-programs.md) for each network's programme and limit.

Stay under each limit and your account stays in good standing. Go over, and there are consequences for your account: limits on your payments, fines from the network, and in the end the network can stop accepting your payments on its cards.

***

## The status line

The line at the top of the page sums up your account. It names the card network in the worst state.

| What it says | What it means |
| - | - |
| **Every card network is under its limit.** | Nothing needs your attention. |
| **Visa is close to its limit.** | You were warned that this network's rate is near its limit. The line shows your rate and the limit. |
| **Mastercard is over its limit.** | That network's rate is at or over its limit. The line shows your rate and the limit. |
| **Mastercard is over its limit and is paused at checkout.** | Buyers cannot pay with that card network for now. Other cards keep working. If part of each card payment is held, the line says how much and for how long. |
| **Your dispute numbers are not available yet.** | Your numbers show here once your card payments run through your own card account. Until then the rest of the page stays empty. |

The same line shows at the top of the **Payments** page, but only when a network is close to its limit, over it or paused.

***

## Card networks

Each card network counts in its own way, so this section has one card for each network measure:

| Card | What it counts |
| - | - |
| **Visa · disputes and fraud reports** | Disputes plus fraud reports, as a share of your Visa payments. |
| **Mastercard · disputes** | This month's disputes, as a share of last month's Mastercard payments. |
| **Mastercard · fraud disputes** | Disputes the bank marked as fraud, as a share of your Mastercard payments. |
| **American Express · fraud disputes** | The amount of disputes marked as fraud, as a share of the amount of your American Express sales. |

Each card shows:

* your rate;
* the limit for your account, and the period the rate covers (**Last 28 days** or **This month**);
* a daily chart of your rate, with the limit as a dashed line;
* **Counted**: the numbers behind the rate, for example "12 of 1,000 payments";
* **Heading to**, on the Visa and Mastercard cards: where your rate is heading, for example "About 1.6%". This is an estimate from your recent payments. It is not the rate the network uses.

A card shows only when you have sales on that network.

### Statuses

Each card has a status:

| Status | What it means |
| - | - |
| **Under the limit** | Your rate on this network is under its limit. |
| **Close to the limit** | You were warned that your rate is near the limit. Bring it down before it goes over. |
| **Over the limit** | Your rate is at or over the network's limit. The network can be paused at checkout. |
| **Paused at checkout** | Buyers cannot pay with this network for now. |

***

## Disputes

The chart shows all your card disputes together. Press a tab to switch between **Dispute rate**, **Disputes** (the number) and **Amount disputed**.

Pick the period at the top of the section: **Last 7 days**, **Last 30 days**, **Last 90 days** or **Last 12 months**. The chart shows the period you picked, and the period before it as a dashed line, with the total for each. The period changes only this chart. The network cards keep their own periods, because each network measures over its own period. Days are counted in UTC.

### Why customers dispute

Next to the chart, your disputes of the last 30 days are split by the reason the customer gave. Each reason shows the number of disputes, its share of the total and the amount. Press **View disputes** to open them.

| Reason | What the customer is saying | What helps |
| - | - | - |
| **Fraudulent** | "I don't recognise this charge." | Say clearly before payment what you will charge and when, including any charge that repeats. |
| **Product not received** | "My order never arrived." | Add tracking, and give honest delivery dates. |
| **Subscription cancelled** | "I cancelled but was still charged." | Make cancelling easy, and stop charging as soon as the customer cancels. |
| **Product not as described** | "This is not what I was promised." | Make your product page match what you deliver. |
| **Refund not processed** | "I was promised a refund and never got it." | Send refunds you owe quickly. |

> [!TIP]
>
> If one reason is most of your disputes, fix that one first. It moves your rate the most.

### Card account

This card shows two more rates on your card account: your **refund rate** over the last 30 days, and the share of your card payments the bank **approved**.

***

## Limits on your account

When your dispute rate is high, limits can be placed on your account: a reserve, an extra payout delay, a fee, 3D Secure on every card payment, or a card network paused at checkout. This section lists the ones on your account now. It does not show when there are none.

Limits are reviewed all the time. As your account recovers, they ease and lift on their own. See [Payment controls](https://docs.bachs.io/guides/account-health/payment-controls.md).

***

## Next steps

* [Dispute monitoring programs](https://docs.bachs.io/guides/account-health/dispute-monitoring-programs.md): each network's programme, how it counts and its limit.
* [Payment controls](https://docs.bachs.io/guides/account-health/payment-controls.md): what each limit does and how it lifts.
* [Managing dispute rates](https://docs.bachs.io/guides/account-health/managing-dispute-rates.md): the steps that bring your rate down.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.