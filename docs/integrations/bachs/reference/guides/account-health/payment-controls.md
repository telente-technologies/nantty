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

# Payment controls

> The controls placed on an account with a high dispute rate, what each one does, and how they lift.

When an account carries more risk than usual, most often because of a high dispute rate, controls can be placed on it. You see them on the [Payment health](https://docs.bachs.io/guides/account-health/payment-health.md) page.

A control is not a penalty. Each one either stops disputes before they happen or keeps money aside to cover disputes that are coming. You keep taking payments while controls are on.

Controls are set for each account and reviewed all the time. When the risk goes up, there can be more controls, or tighter ones. When it goes down, they ease and lift on their own.

***

## Why controls exist

The card networks hold the payment platform responsible for the dispute rate of every business on it. If rates go unchecked, a network can stop card payments with no warning and no way back. Controls let the problem be handled early, before that happens.

Controls also protect your money. Holding some of it now means a dispute later does not leave you with a negative balance to pay back.

***

## The controls

| Control | What it does |
| - | - |
| **Reserve** | Holds part of each card payment for a set number of days, to cover future disputes and refunds. See [Reserves](https://docs.bachs.io/guides/account-health/reserves.md). |
| **Automatic refund of dispute warnings** | A dispute warning under a set amount is refunded automatically. A refunded warning never becomes a dispute, so it never counts toward your dispute rate. See [Inquiries and early warnings](https://docs.bachs.io/guides/disputes/overview.md#inquiries-and-early-warnings). |
| **High-risk processing fee** | An extra fee on card payments while controls are on. |
| **Payout delay** | Adds days before money from your payments is available to pay out. |

Two more controls are used in certain cases:

* **3D Secure required.** When most of your disputes are fraud, buyers may be asked to confirm every card payment with their bank. See [3D Secure](https://docs.bachs.io/guides/disputes/3d-secure.md).
* **A card network paused at checkout.** When your rate on one network is far over that network's limit, buyers cannot pay with that network's cards. Other cards keep working. See [Dispute monitoring programs](https://docs.bachs.io/guides/account-health/dispute-monitoring-programs.md).

***

## How controls lift

Controls are reviewed all the time, the same as reserves. As your account recovers, they ease and lift on their own. You do not need to contact support.

The fastest way to get there is to bring your dispute rate down. See [Managing dispute rates](https://docs.bachs.io/guides/account-health/managing-dispute-rates.md).

***

## Next steps

* [Managing dispute rates](https://docs.bachs.io/guides/account-health/managing-dispute-rates.md)
* [Reserves](https://docs.bachs.io/guides/account-health/reserves.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.