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

# Payouts

> Move money from your Bachs balance to your own bank account, mobile money wallet or crypto wallet.

## Get started

A payout moves money from your Bachs balance to a bank account or wallet that belongs to you. To withdraw, open **Balances** on the dashboard, click **Withdraw**, enter the amount and pick your bank account or wallet. You can also pay out from your own code, or on a schedule that sends settled collections for you. Before anything moves, you see what arrives, the fee and the total debit.

A payout from an NGN balance to a Nigerian bank costs NGN 50. A payout from a USD balance to a bank, a Nigerian one included, costs 1% of what leaves your balance, at least USD 1.00 and at most USD 15.00. The fee is added on top of the amount you send, and a scheduled payout takes it out of what it sends instead. [Every payout fee, with examples](https://docs.bachs.io/guides/payouts/how-payouts-work.md#amounts-conversion-and-fees).

[Create your first payout →](https://docs.bachs.io/guides/payouts/payout-using-api.md)

*Image: Paying out 500 dollars to a UK bank account: the Select destination step with the UK account chosen, and the Confirm withdrawal summary with the exchange rate, a 5 dollar conversion fee, 370 pounds to receive and 505 dollars debited.*

## Pay out around the world

Global Payouts sends your Bachs balance to bank accounts in nine currencies, to mobile money wallets in Ghana, Kenya and Tanzania, and to USDT and USDC wallets. Each currency pays out by the method its market already uses: local bank transfer in Nigeria, Ghana, Kenya, Tanzania and Uganda, Faster Payments in the UK, SEPA across 20 eurozone countries, ACH, wire or RTP in the US, and EFT or Interac in Canada.

Global Payouts is open to every Bachs account. International bank and mobile money payouts are paid from your USD balance, and you see the rate, the fee and what arrives before you confirm.

[See every currency and method →](https://docs.bachs.io/guides/payouts/global-payouts.md)

Read the launch story: [Introducing Global Payouts on Bachs](https://bachs.io/blog/introducing-global-payouts).

*Image: The Payout destinations card with approved destinations around the world: a UK bank account in pounds, a German bank account in euros, a US bank account in dollars, an M-Pesa wallet in Kenyan shillings and a USDT wallet.*

## Send payouts

> [card] [Create a payout](https://docs.bachs.io/guides/payouts/payout-using-api.md)
>
> Pay out from the dashboard or the API, then track it until it arrives.

> [card] [Set up automatic payouts](https://docs.bachs.io/guides/payouts/payout-schedules.md)
>
> Send settled collections out daily, weekly, monthly or as they settle.

> [card] [Manage payout destinations](https://docs.bachs.io/guides/payouts/destinations.md)
>
> Save bank accounts and wallets, get them approved and choose a default.

> [card] [Understand your balance](https://docs.bachs.io/guides/payouts/balances.md)
>
> What is available to pay out, and when collected money settles.

> [card] [Reconcile payouts](https://docs.bachs.io/guides/payouts/reconcile.md)
>
> Match payouts to your records and trace a transfer with the bank.

> [card] [How payouts work](https://docs.bachs.io/guides/payouts/how-payouts-work.md)
>
> Fees, how long a payout takes, and what happens to the money when one fails.

## Currencies and fees

> [card] [Payout currencies and methods](https://docs.bachs.io/guides/payouts/global-payouts.md)
>
> Where you can pay out, by currency, method and mobile money network.

> [card] [Payout fees](https://docs.bachs.io/for-you/fees.md#withdrawal-fees)
>
> What a payout costs, by the currency you pay out from and the method.

> [card] [Balance currencies](https://docs.bachs.io/for-you/supported-currencies.md#balance-currencies)
>
> The currencies your account can hold, which are not always the ones it can pay out to.

## Platforms and integrations

> [card] [Pay out connected accounts](https://docs.bachs.io/connect/payouts.md)
>
> Fund a connected account and pay out from its own balance.

> [card] [The payout object](https://docs.bachs.io/api-reference/payouts/object.md)
>
> Every field a payout returns, from status to the total debited.

> [card] [Payout events](https://docs.bachs.io/guides/webhooks/events/payout-paid.md)
>
> The webhooks that tell you a payout arrived or failed.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.