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

# Managing dispute rates

> The steps that bring your dispute rate down.

A refund costs you one sale. A dispute costs you the sale, a dispute fee, and a rise in your dispute rate. Most of the advice on this page follows from that.

Check your rate on the [Payment health](https://docs.bachs.io/guides/account-health/payment-health.md) page. Its **Why customers dispute** section shows which of these steps will help you most.

***

## Refund more, and refund faster

This is the quickest way to bring your rate down.

* **Act on dispute warnings now.** A warning you resolve never becomes a dispute, so it never counts toward your rate. See [Inquiries and early warnings](https://docs.bachs.io/guides/disputes/overview.md#inquiries-and-early-warnings).
* **Refund when the customer is right.** A high dispute rate with a low refund rate means customers are going to their bank instead of to you. Usually that is because getting a refund felt slow or impossible. See [Refunds](https://docs.bachs.io/guides/refunds.md).
* **Keep enough balance to refund at once.**

***

## Set clear expectations before payment

* **Make repeat charges clear.** For a subscription, show the amount, how often it is charged and the next charge date before checkout. Make cancelling easy to find. Customers who forgot about a subscription are a common cause of disputes.
* **Deliver what you describe.** Your product page and your ads must match what the customer gets.
* **Never push a purchase.** Upsells that are ticked by default, and free trials that turn into charges in a confusing way, lead to disputes.

***

## Stay in touch with your customers

* **Tell customers first** when something goes wrong: a delay, an outage, a change to what you offer.
* **Answer messages and refund requests quickly.** Silence leads to "credit not processed" disputes.
* **For physical goods,** add tracking to every order and give honest delivery dates.

***

## Turn on 3D Secure

3D Secure asks the buyer to confirm a card payment with their bank. It cuts the fraud reports Visa counts, keeps you out of Mastercard's fraud programme, and moves the liability for fraud disputes to the buyer's bank. See [Dispute monitoring programs](https://docs.bachs.io/guides/account-health/dispute-monitoring-programs.md) and [3D Secure](https://docs.bachs.io/guides/disputes/3d-secure.md).

***

## Keep strong policies

Publish clear terms of service, and refund and cancellation policies. Show them to customers before checkout.

When you respond to a dispute, send these policies as evidence. See [What makes a strong response](https://docs.bachs.io/guides/disputes/overview.md#what-makes-a-strong-response).

***

## Questions

> [accordion] Do refunds count toward my dispute rate?
>
> No. A refund removes a payment that could have been disputed. But if the customer disputes a payment you already refunded, that dispute still counts.

> [accordion] Will stopping sales fix my rate?
>
> Not right away. Disputes on older payments keep coming in, so your rate can rise for a couple of weeks after you stop selling. The steps on this page are the ones that work.

> [accordion] How do controls come off my account?
>
> As your rate falls and your account recovers, controls ease and lift on their own. You do not need to contact support. See [Payment controls](https://docs.bachs.io/guides/account-health/payment-controls.md).

***

## Next steps

* [Dispute monitoring programs](https://docs.bachs.io/guides/account-health/dispute-monitoring-programs.md)
* [Payment health](https://docs.bachs.io/guides/account-health/payment-health.md)
* [Handle disputes](https://docs.bachs.io/guides/disputes/overview.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.