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

# Reserves

> Why part of your card payments can be held in reserve, how a reserve works, and when the held money is released.

A reserve holds back part of your card payments for a set number of days before it reaches your balance. The held money is still yours. A reserve is not a fee, and the money is released on its own when the hold ends.

***

## Why reserves exist

When a customer disputes a payment, the disputed amount and the dispute fee come out of your balance. See [Handle disputes](https://docs.bachs.io/guides/disputes/overview.md#what-happens-to-the-money).

If your balance might not cover the disputes and refunds that are coming, a reserve holds money back to cover them. If those losses do not happen, the money is released in full and the reserve is lifted.

***

## When a reserve is placed

Every account is reviewed all the time, and a reserve is sized to the account's risk. A reserve can be placed or raised when:

* your account is new, or has little sales history;
* refunds and disputes are high compared with your sales, or your dispute rate is moving toward a card network's limit (see [Dispute monitoring programs](https://docs.bachs.io/guides/account-health/dispute-monitoring-programs.md));
* you deliver long after the customer pays, for example pre-orders, bookings or services that run for months;
* your sales change suddenly in a way that raises the risk.

It works the other way too. A reserve gets smaller and comes off as things improve: your dispute rate falls, or older sales pass the period in which they can still be disputed.

The [Payment health](https://docs.bachs.io/guides/account-health/payment-health.md) page shows the reserve on your account: the share held and for how many days.

***

## How a reserve works

A share of each card payment is held for a set number of days, then released. Each held amount belongs to its own payment, so money comes back every day as each payment reaches the end of its hold.

For example, with a 10% reserve held for 90 days:

| Payment date | Amount | Held | Released on |
| - | - | - | - |
| 1 March | 1,000.00 USD | 100.00 USD | 30 May |
| 15 March | 500.00 USD | 50.00 USD | 13 June |
| 1 April | 2,000.00 USD | 200.00 USD | 30 June |

* **If the share is lowered,** the new share applies to new payments only. Money already held keeps its release date.
* **If the reserve is removed,** all the held money is released at once.

The hold period covers the time it takes you to deliver, plus the time in which refunds and disputes usually arrive. If you deliver at once, the period is short. If customers pay months before you deliver, it is longer.

***

## Next steps

* [Managing dispute rates](https://docs.bachs.io/guides/account-health/managing-dispute-rates.md)
* [Payment controls](https://docs.bachs.io/guides/account-health/payment-controls.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.