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

# Payments

> Accept payments online in your customer's currency, with the methods they already use, and settle in yours.

## Get started

Take payments through a hosted checkout or an overlay on your own site. Your customer sees a price in their currency and pays by bank transfer, mobile money, crypto or card. The money settles in the currency you choose, and a webhook tells your server the moment a payment succeeds.

Not sure which flow fits your product? Start from a use case.

[Find your use case →](https://docs.bachs.io/build/overview.md)

![The Bachs overlay checkout open on a merchant page: a price in US dollars, the customer paying in naira, and bank transfer, card and crypto to pay with](https://mintcdn.com/bachs/_pb_CgFktm5esfJr/images/product/overlay-checkout.webp?fit=max\&auto=format\&n=_pb_CgFktm5esfJr\&q=85\&s=f4835b09eb957e2da27d42b570bf1e10)

## Payment options

> [card] [Accept a payment](https://docs.bachs.io/guides/checkout/checkout-sessions.md)
>
> Send a customer to the hosted checkout and confirm the payment with a webhook.

> [card] [Add an overlay checkout](https://docs.bachs.io/guides/checkout/overlay-checkout.md)
>
> Open the same checkout in a modal on your own site.

> [card] [Charge in your customer's currency](https://docs.bachs.io/guides/checkout/any-currency-checkout.md)
>
> Price in a currency you don't hold and settle in one you do.

> [card] [Set a one-off price](https://docs.bachs.io/guides/checkout/adhoc-pricing.md)
>
> Charge a catalog product at a different price for a single checkout.

> [card] [Charge a saved card](https://docs.bachs.io/guides/payments/charge-a-saved-card.md)
>
> Save a card at checkout and charge it later with no one on the page.

> [card] [Sell subscriptions](https://docs.bachs.io/guides/subscriptions/overview.md)
>
> Recurring plans, trials and upgrades. See the Billing tab.

## Payment methods

> [card] [Supported payment methods](https://docs.bachs.io/guides/payments/payment-method-support.md)
>
> Which methods take which currencies, and why one might not appear.

> [card] [Request a capability](https://docs.bachs.io/guides/payments/request-a-capability.md)
>
> See which payment methods and payouts are on, and how each one is turned on.

> [card] [Accept bank transfers](https://docs.bachs.io/guides/virtual-accounts/overview.md)
>
> A permanent NGN account number, with each deposit matched to a customer.

> [card] [Manage customers](https://docs.bachs.io/guides/customers.md)
>
> Group a buyer's payments, subscriptions and saved cards.

## After a payment

> [card] [Payment statuses](https://docs.bachs.io/guides/payments/statuses.md)
>
> What each charge status means and what to do about it.

> [card] [Issue a refund](https://docs.bachs.io/guides/refunds.md)
>
> Refund in full or in part, and know when the money arrives.

> [card] [Handle disputes](https://docs.bachs.io/guides/disputes/overview.md)
>
> What a chargeback costs you and how to respond in time.

## Use cases

> [card] [Sell digital products](https://docs.bachs.io/build/use-cases/digital-products.md)
>
> Sell downloads at a fixed price or pay what you want, and deliver only once the payment is confirmed.

> [card] [Sell SaaS subscriptions](https://docs.bachs.io/build/use-cases/saas-subscriptions.md)
>
> Monthly and yearly plans, with access driven by webhooks.

> [card] [Find your use case](https://docs.bachs.io/build/overview.md)
>
> Every end-to-end build, from first checkout to go-live.

## Platforms and marketplaces

> [card] [Build a marketplace](https://docs.bachs.io/connect/guides/marketplace.md)
>
> Collect the sale and pay each seller its share.

> [card] [Platform, Bachs manages risk](https://docs.bachs.io/connect/guides/platform-bachs-manages-risk.md)
>
> Let businesses on your platform sell, and take a fee.

> [card] [Direct and destination charges](https://docs.bachs.io/connect/money-movement.md)
>
> Split a charge between your platform and one connected account.

## Fees, currencies and limits

> [card] [Fees](https://docs.bachs.io/for-you/fees.md)
>
> Processing, withdrawal and conversion fees, shown before you confirm.

> [card] [Supported currencies](https://docs.bachs.io/for-you/supported-currencies.md)
>
> What you can collect, hold and withdraw.

> [card] [Deposit limits](https://docs.bachs.io/guides/payments/deposit-limits.md)
>
> The largest single payment your account can take, per currency.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.