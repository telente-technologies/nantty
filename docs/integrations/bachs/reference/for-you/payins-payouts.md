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

# How payments work

> How customers pay you, and how you receive your funds.

Your customer pays at checkout in their own currency, by card, bank transfer, mobile money or crypto. The money lands in your Bachs balance, and you withdraw it to your own payout destination whenever you choose. This page walks through both halves.

## How customers pay you

Your customer chooses one of these methods at checkout.

> [card] Card
>
> Visa, Mastercard, and all major networks. Paid in USD, GBP, EUR, CAD, AUD or NGN.

> [card] Bank transfer
>
> Direct bank transfer in NGN, or Pay with OPay from an OPay account.

> [card] Mobile money
>
> MTN, M-Pesa, Airtel, Vodafone, and more. Available in GHS, KES, MWK, RWF, TZS, UGX, XAF, XOF, and ZMW.

> [card] Crypto
>
> USDT, USDC, ETH, SOL, and BNB across multiple networks.

All payment methods are available through a single checkout. Your customers see only the methods relevant to their currency and location.

***

## How you get paid

Funds collected through Bachs are held in your Bachs balance. You initiate withdrawals to your configured payout destination whenever you choose.

> [!NOTE]
>
> **Your first large dollar payout is checked by our team.** If your first payout comes from your USD balance and is more than $300, our team checks it once before it is sent. We can't promise how long the check takes. A first payout from your NGN balance, or of $300 or less, is not held.
>
> * Once one payout has completed, later payouts are not held for this check, including to a new destination.
> * While a payout waits for this check, any new payout you ask for waits with it, whatever its size.
> * If your first payout fails or is turned down, your next one is checked again.
> * A [connected account](https://docs.bachs.io/connect/payouts.md) for a person who went live on the identity check alone has its first payout checked whatever its size or currency.

### Fiat withdrawals

You can withdraw NGN to your registered Nigerian bank account. You can also withdraw to your own bank accounts in GHS, KES, TZS, UGX, GBP, USD, CAD and EUR, and your mobile money wallets in GHS, KES and TZS.

International routes use your USD balance. Payouts are available to all Bachs users. The payout method depends on the destination currency, and account verification and destination approval still apply. See [Supported currencies](https://docs.bachs.io/for-you/supported-currencies.md#withdrawals) for the full currency and method table, and [Payout currencies and methods](https://docs.bachs.io/guides/payouts/global-payouts.md) for the bank or wallet details you need.

### Crypto withdrawals

| Token | Network |
| - | - |
| USDT | Tron, Ethereum, BNB Chain, Solana |
| USDC | Ethereum, BNB Chain, Solana, Base |

Crypto withdrawals are sent to your configured wallet address. You set up your payout destination once in your dashboard under **Payouts**, and all future withdrawals go there.

***

## For marketplaces built on Bachs

If you collect money that belongs partly to other businesses, such as sellers on a marketplace, use Connect. You open a Bachs account for each of them, pay them their share, and choose when they are paid out. See [Connect](https://docs.bachs.io/connect/overview.md) and [Choose your Connect setup](https://docs.bachs.io/connect/choose-your-integration.md).

***

> [card] [Supported Currencies](https://docs.bachs.io/for-you/supported-currencies.md)
>
> Full list of collection and withdrawal currencies.

> [card] [Fees](https://docs.bachs.io/for-you/fees.md)
>
> How processing and withdrawal fees are calculated.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.