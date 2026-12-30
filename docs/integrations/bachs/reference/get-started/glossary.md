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

# Glossary

> Plain definitions of the terms used across the Bachs docs, each with a link to the page that covers it in full.

The terms that recur across the Bachs docs, in alphabetical order. Each one links to the page that explains it in full.

## A

### Access mode

Whether the person behind a connected account can log in to see their money: `none` (nobody logs in), `express` (they open a simple view of the account from a login link you make) or `full` (they log in to the Bachs dashboard). It is chosen when the account is created and cannot be changed. See [Give an account a dashboard](https://docs.bachs.io/connect/seller-dashboard.md).

### Account verification

The one-time review your account goes through before you can take real payments and withdraw. It covers your product, your identity and your withdrawal account. We can't promise how long it takes. See [Create and verify your account](https://docs.bachs.io/go-live.md).

### Acting as an account

Sending a request on behalf of a connected account by adding its id in the `X-Account-Id` header. Your platform still uses its own API key; the header decides whose balance, charge or payout the request affects. See [Acting as an account](https://docs.bachs.io/connect/reference/fields.md#act-as-an-account).

### API key

The secret key you send in the `Authorization` header of every API request. It tells Bachs which organization is calling and in which environment: a `sk_sandbox_` key works only in the sandbox, and a `sk_live_` key works only in live. See [API keys and authentication](https://docs.bachs.io/authentication.md).

### Automatic payouts

A schedule that pays out your settled customer collections to your default payout destination, for example every day or every week. You set it for each balance currency, and it does not pay out top-ups, transfers you received or conversions. See [Set up automatic payouts](https://docs.bachs.io/guides/payouts/payout-schedules.md).

## B

### Balance

The money Bachs holds for you, with one balance for each currency. A new charge first sits in your pending balance, and only your available balance can fund payouts and transfers. A balance can go below zero after a lost dispute, a dispute fee, or a refund covered by payments that have not settled yet. See [Balances](https://docs.bachs.io/connect/balances.md).

### Balance currency

A currency you can hold money in. Today these are USD and NGN, and USD is always held. A payment in any other currency converts into a currency you hold when it reaches your balance. See [Supported currencies](https://docs.bachs.io/for-you/supported-currencies.md#balance-currencies).

### BVN

A Bank Verification Number: the 11-digit number a Nigerian bank gives each person. We ask for the representative's own BVN on a Nigerian account that takes payments, that Bachs covers, or that wants a naira account number, and look it up in the national register to confirm their name. See [The BVN](https://docs.bachs.io/connect/requirements.md#the-bvn).

## C

### Capability

Permission for a connected account to do one thing with money, such as `usd_card_payments` or `payouts`. You name each one the account needs; what the account owes follows from them. Only a capability whose `status` is `active` can be used. A capability that is `pending` is being checked, and one that is `restricted` (shown as **Inactive** in the dashboard) is off until something changes. See [Capabilities](https://docs.bachs.io/connect/capabilities.md) and [When an active capability goes back to restricted](https://docs.bachs.io/connect/capabilities.md#when-an-active-capability-goes-back-to-restricted).

### Charge

The record of one payment from your customer. Its `status`, such as `open`, `succeeded` or `failed`, tells you where the payment stands and whether to fulfil the order. See [Payment statuses](https://docs.bachs.io/guides/payments/statuses.md).

### Checkout session

A request to collect a payment. It ties a price to a customer and returns a hosted `checkout_url`, where Bachs shows the payment methods and takes the payment. You send your customer to that URL and wait for the webhook. See [Accept a payment with Checkout](https://docs.bachs.io/guides/checkout/checkout-sessions.md).

### Collection

A payment your customer makes to you. Payment events use this name, for example `collection.succeeded`, and the money collected is held in your Bachs balance. See [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md).

### Collection currency

A currency your customer can pay in at checkout. Which currencies are available depends on the payment method, and this set is different from the currencies you can hold or withdraw. See [Supported currencies](https://docs.bachs.io/for-you/supported-currencies.md).

### Connect

The Bachs product for platforms. You create an account for each business or person who sells through you or gets paid by you, and you move money between those accounts and your own. See [Connect](https://docs.bachs.io/connect/overview.md).

### Connected account

A financial identity you create for a seller, creator or contractor through Connect. It has its own balance, capabilities and requirements, and you control it; the person behind it does not sign up for Bachs. You can let them log in to see their money. See [Accounts](https://docs.bachs.io/connect/accounts.md).

### Conversion

Changing money from one currency to another. A payment in a currency you do not hold converts into one you do as it reaches your balance. See [Supported currencies](https://docs.bachs.io/for-you/supported-currencies.md#how-conversion-works).

### Customer

The record of one buyer, which groups their payments, subscriptions and saved payment methods. Bachs creates a customer the first time someone completes a payment, matched by email, or you can create one yourself. See [Manage customers](https://docs.bachs.io/guides/customers.md).

### Customer portal

A hosted page where your customers manage their own billing. Depending on the settings you choose, they can view or cancel subscriptions, switch plans, read past invoices and update their card. See [Set up the customer portal](https://docs.bachs.io/guides/customer-portal/overview.md).

## D

### Destination charge

A split payment where the sale belongs to your platform. You create the checkout as yourself and name the connected account in `transfer_data.destination`; the money lands in your balance, and the seller's share moves to the account at settlement. See [Destination charges](https://docs.bachs.io/connect/guides/marketplace.md).

### Direct charge

A split payment where the sale belongs to the connected account. You create the checkout as the account with `X-Account-Id`, the money lands in its balance, and your platform fee comes to you. See [Direct charges](https://docs.bachs.io/connect/guides/platform-you-manage-risk.md).

### Dispute

A customer's request to their bank or card network to reverse a payment, also called a chargeback. You can respond with evidence until the dispute's `response_deadline_at`, and the evidence decides whether it ends in your favour. See [Handle disputes](https://docs.bachs.io/guides/disputes/overview.md).

## E

### Event

A record of something that happened in your account, such as `collection.succeeded` or `payout.failed`. Bachs sends events to your webhook endpoints. Every event has an `id`, which you use to ignore a delivery you have already handled. See [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md).

## I

### Idempotency key

A value you send in the `Idempotency-Key` header on a `POST` or `PATCH` request, so that a retry of the same operation does not run it twice. Use one key for one operation, and reuse it only to retry that operation. See [Idempotency](https://docs.bachs.io/guides/idempotency.md).

### Invoice

The bill Bachs opens for each billing period of a subscription. Bachs charges your customer's saved card for it, and `invoice.*` events tell you whether it was paid. See [How subscriptions work](https://docs.bachs.io/guides/subscriptions/overview.md).

## L

### Live

The Bachs environment where real money moves, also called production. It uses the base URL `https://api.bachs.io` and `sk_live_` keys, which you get after account verification. See [How Bachs works](https://docs.bachs.io/concepts/overview.md#sandbox-and-live).

### Login link

A link you make for a connected account in `express` mode, so the person behind it can open their dashboard from your app. It works once and lasts five minutes. See [Give an account a dashboard](https://docs.bachs.io/connect/reference/fields.md#dashboard).

## N

### NIN

A National Identification Number: the 11-digit number Nigeria gives each person. A person on a Nigerian account types it during their identity check. See [Requirements](https://docs.bachs.io/connect/requirements.md).

## O

### Onboarding

Collecting a connected account's requirements so its capabilities can turn on. For an account that takes payments, you send it a hosted onboarding link from the dashboard or the API. Where you cover the account's losses and it has no dashboard, you collect the details in your own product and send them through the API instead. See [Onboarding](https://docs.bachs.io/connect/onboarding.md).

## P

### Payment method

The way your customer pays at checkout: card, bank transfer, mobile money or crypto. Every method is in the same checkout, and your customer sees only the ones that fit their currency and location. See [Pay-ins and withdrawals](https://docs.bachs.io/for-you/payins-payouts.md).

### Payment recovery

What Bachs does when a subscription renewal charge fails. The subscription moves to `past_due`, Bachs retries the charge three times over about nine days and emails your customer a link to update their card. If every retry fails, the subscription is canceled or marked unpaid, depending on your setting. See [Recover failed payments](https://docs.bachs.io/guides/subscriptions/failed-payments.md).

### Payout

Moving money from your Bachs balance to your own bank account or wallet. A payout that Bachs has accepted is not yet complete: wait for `payout.paid` or `payout.failed`. The dashboard calls a payout a withdrawal. See [Payouts](https://docs.bachs.io/guides/payouts/overview.md).

### Payout destination

A bank account or wallet you save to receive payouts. It must belong to the account holder and be approved and usable before Bachs can send money to it. You can save more than one and choose a destination for each payout. See [How payouts work](https://docs.bachs.io/guides/payouts/how-payouts-work.md#how-a-payout-works).

### Platform fee

Your platform's cut of a connected account's sale, sent as `platform_fee` on the checkout. It comes out of the account's share, not out of the Bachs processing fee, and it is always an amount, never a percentage. See [Platform fees](https://docs.bachs.io/connect/fees.md).

### Processing fee

The fee Bachs takes from each payment. The rate depends on the payment method and the currency your customer paid in, and every payment shows the fee that was applied to it. See [Fees](https://docs.bachs.io/for-you/fees.md).

### Product

One thing you sell, with a name, a price and a currency. Its price is fixed, free, or custom, where the customer chooses the amount. A product with a `billing_cycle` is recurring and is sold as a subscription; a product without one is a one-time purchase. See [Create and manage products](https://docs.bachs.io/guides/products/overview.md).

### Proration

How Bachs settles the price difference when a subscription changes in the middle of a billing period. The customer is charged or credited for the exact time left, and `proration_behavior` decides whether that happens now, at the next renewal, or not at all. See [How proration works](https://docs.bachs.io/guides/subscriptions/proration.md).

## Q

### Quote

A fixed exchange rate and fixed amounts, valid until its `expires_at` time. You create a quote before a payout in another currency, then send its `quote_id` to carry it out. See [Supported currencies](https://docs.bachs.io/for-you/supported-currencies.md#how-conversion-works).

## R

### Refund

Money returned to your customer from a payment you collected, in full or in part. A USD card payment can take several partial refunds, up to the amount paid. Most other payments take one. A `refund.*` webhook tells you the result. See [Issue a refund](https://docs.bachs.io/guides/refunds.md).

### Requirement

Information a connected account must provide, and Bachs must accept, before a capability turns on. The capabilities you request decide which requirements apply, so request only what the account needs. A requirement that is due is one the account owes now; one that is past due has passed its deadline. See [Requirements](https://docs.bachs.io/connect/requirements.md).

### Representative

The one person who acts for a business, such as a director or the owner. They give their name, date of birth, home address and an identity check, and in some cases on a Nigerian account their BVN. For an individual, the representative is the person themselves. See [Requirements](https://docs.bachs.io/connect/requirements.md).

### Reserve

Part of a balance held until a set date, to cover disputes on payments already taken. It moves to available on its date. See [Connect balances](https://docs.bachs.io/connect/balances.md).

### Restricted

The API status of a capability that is off and cannot be used. The dashboard shows it as **Inactive**. Its `status_details` say why: details owed, a review, or a decision about the account. See [When an active capability goes back to restricted](https://docs.bachs.io/connect/capabilities.md#when-an-active-capability-goes-back-to-restricted).

## S

### Sandbox

A separate Bachs environment where payments are simulated and no real money moves. It has its own base URL, keys and data, and it works the same way as live, so you can test every flow before your account is verified. See [Test your integration](https://docs.bachs.io/integrate/sandbox.md).

### Scope

A permission on an API key, written as `<resource>:<action>`, such as `payments:read`. A key can only call the endpoints its scopes allow, so give each key only the scopes it needs. See [API keys and authentication](https://docs.bachs.io/authentication.md#scopes).

### Settlement

The point at which the money from a charge becomes available to move. A charge first sits in your pending balance and moves to your available balance on settlement, and your balance shows the date for each pending amount. See [How money moves](https://docs.bachs.io/connect/money-movement.md).

### Split payment

A customer's payment that is shared between your platform and your users. It comes in three kinds: a destination charge, separate charges and transfers, and a direct charge. See [Three kinds of charge](https://docs.bachs.io/connect/money-movement.md#three-kinds-of-charge).

### Sweep

A dashboard action that moves all of a connected account's available money in one currency back to your platform. Only a platform that is responsible for the account's negative balances can take it all. See [Transfers](https://docs.bachs.io/connect/transfers.md).

### Sub account

Another name for a connected account. See [Connected account](#connected-account).

### Subscription

The ongoing relationship between one customer and one recurring product. It starts when the customer completes a checkout and renews at the end of each billing cycle until you or the customer cancel it. See [How subscriptions work](https://docs.bachs.io/guides/subscriptions/overview.md).

## T

### Transfer

A move of money from one available balance to another, between your platform and a connected account, in either direction. It happens at once, uses one currency and cannot be reversed; to get the money back you send a transfer in the other direction. See [Transfers](https://docs.bachs.io/connect/transfers.md).

### Trial

A free period at the start of a subscription. Your customer's card is saved at checkout but not charged until the trial ends. You add a trial to a product with `trial_period`. See [Offer a free trial](https://docs.bachs.io/guides/subscriptions/trials.md).

## V

### Virtual account

A permanent NGN bank account number for your account or for a connected account. Anyone can pay into it by bank transfer at any time, and each deposit becomes a payment in your balance that you match to a customer yourself. See [Accept bank transfers with a virtual account](https://docs.bachs.io/guides/virtual-accounts/overview.md).

## W

### Webhook

A `POST` request Bachs sends to your server when an event happens. Check its `X-Bachs-Signature` with your endpoint's signing secret before you trust it, and use the webhook, not the redirect, as the signal to fulfil an order. See [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md).

### Withdrawal

The name the dashboard uses for a payout. See [Payout](#payout).

### Withdrawal currency

A currency you can send to your own bank account or wallet. This set is separate from the currencies you collect and the currencies you hold, and international bank and mobile money withdrawals are paid from your USD balance. See [Supported currencies](https://docs.bachs.io/for-you/supported-currencies.md#withdrawals).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.