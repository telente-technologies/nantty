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

# Refunds and disputes: who gives the money back

> A refund or a lost dispute comes out of whoever the customer paid. This page shows whose balance pays, what happens when it is short, and how to take back a share you already sent.

A refund or a lost dispute comes out of **whoever the customer paid**: your platform on a destination charge or separate charges and transfers, your user on a direct charge.

*Diagram: Whoever the customer paid gives the money back. A customer who paid Ojà 10,000 naira is refunded from Ojà's balance. A customer who paid a Shopwise store 20,000 naira is refunded from the store's balance.*

***

## Why it follows the payment

The customer paid one party, so getting their money back comes out of that party. Nothing reaches into a balance the customer never paid. This is decided once, when the payment is taken, by who the checkout belongs to.

***

## Two refunds, two balances

**At Ojà,** a customer paid Ojà ₦10,000 by card, the trader got ₦9,000, and Ojà kept ₦800 after our ₦200 fee. The fabric arrives damaged. The refund of ₦10,000 comes out of **Ojà's** balance. The trader keeps their ₦9,000, unless Ojà takes it back with a transfer while it is still in the trader's balance. If Ojà does, it ends ₦200 down on the sale. If the trader was already paid out, Ojà ends ₦9,200 down. See [One payment, from sale to refund](https://docs.bachs.io/connect/money-movement.md#one-payment-from-sale-to-refund).

**At Shopwise,** a customer paid a store ₦20,000 by card, and Shopwise's fee was ₦600. The customer disputes the payment and wins. ₦20,000 comes out of the **store's** balance, and the store also pays the dispute fee. Shopwise keeps its ₦600, and our fee is not returned either.

That second case is worth working out before your users ask: on a refund, the party who was paid gives back more than they kept.

***

## When the balance is short

A refund comes out of the paid party's available balance in the payment's settlement currency.

* **A refund you ask for can go below zero, up to a limit.** The balance may go below zero by up to what that party's unsettled payments will pay it in that currency, plus any money held there for open disputes. Past that, the refund is refused with `INSUFFICIENT_BALANCE` and nothing moves. Wait for payments to settle, then try again.
* **A dispute does not wait.** An amount the card network takes back, a lost dispute and the dispute fee leave the balance whether or not it covers them, so the balance can go below zero.

**Example.** A store's available USD balance is \$20.00. Its unsettled card sales will pay it \$150.00 after fees. A refund of \$100.00 goes through, and the balance shows \$-80.00 until those sales settle. A refund of \$200.00 is refused, because \$20.00 + \$150.00 is \$170.00. Its NGN balance does not count toward a USD refund.

What happens next depends on who is responsible for the account's negative balances:

* **You are responsible:** we take the missing amount from your balance at once, and the account is back at zero.
* **Bachs is responsible:** the account stays below zero, and its next sales fill the gap.

While a balance is below zero in any currency, that party cannot send transfers or payouts in any currency. See [Who is responsible for negative balances](https://docs.bachs.io/connect/responsibilities.md).

***

## What changes it

* **Disputed money leaves the paid party's balance when the dispute opens.** Depending on the card route, it is held in the balance or taken out at once. Either way it cannot be paid out, and a won dispute gives it back. See [Handle disputes](https://docs.bachs.io/guides/disputes/overview.md#what-happens-to-the-money).
* **A disputed payment cannot be refunded** unless the dispute was won. The dispute decides whether the customer gets their money back.
* **Your users can refund.** A user with a dashboard can refund their own payments there, if you allow it, or always where Bachs is responsible for them.
* **Who hears about a dispute.** We email your platform about disputes on its own sales. We do not email your users about disputes on theirs. Listen for the dispute events and tell them yourself, because the response deadline is the same either way.

***

## In the API

* `POST /v1/refunds` refunds a payment. Send `X-Account-Id` to refund a sale that belongs to your user.
* A refund is one at a time per payment. Some payments take several partial refunds, others take one. See [One refund or several](https://docs.bachs.io/guides/refunds.md#one-refund-or-several).
* [`dispute.created`](https://docs.bachs.io/guides/webhooks/events/dispute-created), [`dispute.updated`](https://docs.bachs.io/guides/webhooks/events/dispute-updated), [`dispute.won`](https://docs.bachs.io/guides/webhooks/events/dispute-won), [`dispute.lost`](https://docs.bachs.io/guides/webhooks/events/dispute-lost) and [`dispute.alert.created`](https://docs.bachs.io/guides/webhooks/events/dispute-alert-created) go to two places. Your user's own endpoints receive them on `event_source` `account` or `all`. Your platform's endpoints receive them for your users on `connect` or `all`. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).

The fields and errors are on [Money fields](https://docs.bachs.io/connect/reference/money.md#refunds-and-disputes). Which payments can be refunded, and how long it takes, is on [Issue a refund](https://docs.bachs.io/guides/refunds.md).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.