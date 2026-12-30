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

# How money moves between your customers, you and your users

> Money comes in as a charge, moves between you and your users as a transfer, and leaves to a bank as a payout. This page shows the path, with naira amounts.

Money on Connect moves in three steps: a **charge** brings it in, a **transfer** moves it between your platform and a connected account, and a **payout** sends it to a bank.

*Diagram: A customer pays Ojà 10,000 naira: a charge, into Ojà's balance. Ojà keeps 1,000 naira, less our fee, and sends the trader 9,000 naira with a transfer. The trader's 9,000 naira leaves to their bank with a payout, less the 50 naira payout fee.*

***

## Why there are three steps

Each step answers a different question. The charge answers "who did the customer pay?", and that party gives the money back on a refund. The transfer answers "who gets which share?". The payout answers "where does the money leave?", always to a bank or wallet in the owner's own name.

Keeping them apart lets you decide each one on its own. Ojà can take a payment today and pay the trader tomorrow.

***

## One payment, from sale to refund

Ojà is a marketplace for Lagos traders. Ojà takes a ₦1,000 commission on a ₦10,000 bolt of fabric, and the trader gets the other ₦9,000.

| What happens | Ojà's balance | The trader's balance |
| - | - | - |
| A customer pays Ojà ₦10,000 by Nigerian card | + ₦1,000 | + ₦9,000 |
| Our fee, 2% of ₦10,000, comes out of Ojà's part | − ₦200 | |
| **What each keeps** | **₦800** | **₦9,000** |
| The trader's daily payout sends ₦8,950 to their bank, after the ₦50 payout fee | | − ₦9,000 |

1. **The split.** Ojà named the trader and the ₦9,000 on the checkout, so Bachs moves the share for Ojà. The trader's share becomes available when the payment settles, the same time as Ojà's part.
2. **The fees.** The sale is Ojà's, so our fee comes out of Ojà's commission. The trader's share is never reduced. See [Fees](https://docs.bachs.io/connect/fees.md).
3. **The refund.** Say the fabric arrives damaged and the customer gets ₦10,000 back. The customer paid Ojà, so the refund comes out of Ojà's balance, all ₦10,000. Neither fee comes back.
   * **Before the trader is paid out,** Ojà first takes the ₦9,000 back with a transfer. Ojà ends ₦200 down on the sale, which is our fee. The trader ends at zero.
   * **After the trader is paid out,** the ₦9,000 is in the trader's bank, and no transfer can reach it. Ojà pays the whole refund and ends ₦9,200 down. See [Refunds and disputes](https://docs.bachs.io/connect/refunds-and-disputes.md).

***

## Three kinds of charge

How you take the payment decides whose balance it lands in, and who gives it back on a refund.

* **Destination charges.** The customer pays you, and you name one user to receive a share. Ojà uses these. A refund comes out of your balance.
* **Separate charges and transfers.** The customer pays you, and you send shares to one or more users later. Ojà uses these when one order holds goods from two traders. A refund comes out of your balance.
* **Direct charges.** The customer pays your user, and your fee moves to you. Ledger and Shopwise use these. A refund comes out of your user's balance.

The same ₦10,000 card sale, as a destination charge at Ojà and as a direct charge at a Shopwise store with a 3% Shopwise fee:

| Question | Destination charge (Ojà) | Direct charge (Shopwise store) |
| - | - | - |
| Who does the customer pay? | Ojà | The store |
| Who pays our ₦200 fee? | Ojà, from its ₦1,000 | The store, from its sale |
| Who keeps what? | Ojà ₦800, the trader ₦9,000 | Shopwise ₦300, the store ₦9,500 |
| Who pays a ₦10,000 refund? | Ojà | The store |

At Ledger, where Bachs bills the platform, our ₦200 comes out of Ledger's own balance instead of the user's sale.

***

## What changes the path

* **Who the customer pays.** This decides whose balance the money lands in, and so who pays a refund. It is the first question on [Choose your Connect setup](https://docs.bachs.io/connect/choose-your-integration.md).
* **Settlement.** Money can move only once it has settled. Until then it waits in the pending part of the balance. See [Balances](https://docs.bachs.io/connect/balances.md).
* **Money with no sale behind it.** A bonus or a contractor's pay is a transfer on its own, with no charge before it.
* **Currencies.** Each currency is its own balance. A transfer never converts money.

Accounts never pay each other directly. To move money from one user to another, send it to your platform and then on, as two transfers. Transfers carry no fee. See [Transfers](https://docs.bachs.io/connect/transfers.md).

> [!WARNING]
>
> A transfer or payout cannot be undone. To get money back, you send a transfer the other way, and that works only while the money is still in the balance.

***

## In the API

* A checkout sent with `X-Account-Id` is a direct charge. A checkout with `transfer_data.destination` is a destination charge. A request with both is refused.
* `POST /v1/transfers` moves money between your platform and an account. `POST /v1/payouts` sends it to a bank.

Every field is on [Money fields](https://docs.bachs.io/connect/reference/money.md). The steps for each setup are in its guide: [Pay your sellers](https://docs.bachs.io/connect/guides/marketplace.md), [Platform, you manage risk](https://docs.bachs.io/connect/guides/platform-you-manage-risk.md) and [Platform, Bachs manages risk](https://docs.bachs.io/connect/guides/platform-bachs-manages-risk.md).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.