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
> Visa, Mastercard, and all major networks. Priced in USD or NGN.

> [card] Bank transfer
>
> Direct bank transfer in NGN.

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
> **Your first withdrawal takes a little longer.** The first payout from an account is held for a one-time review before it is sent, so it can take a few minutes longer to complete than the ones after it. This happens once per account: once a payout has completed, later withdrawals, including to a new destination, go through without the extra wait. It applies to any account you set up to hold and move its own money, whether you created it through the API or in the dashboard.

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

If you are building a marketplace or platform, Bachs supports connected accounts. Your sub-merchants collect payments under your platform, with their own balances, payout destinations, and requirements managed through the Bachs API.

**1. Onboard your sub-merchants**

Create connected accounts for each of your sub-merchants via the Organizations API. Each account is isolated with its own balance and settings.

**2. Collect requirements from your sub-merchants**

Use the Requirements API to initiate identity verification for each connected account. Bachs handles the hosted biometric verification flow and notifies you of the result.

**3. Collect payments on their behalf**

Payments made through your platform are routed to the appropriate connected account balance.

**4. Sub-merchants withdraw independently**

Each connected account manages its own withdrawals to its own payout destination. You retain platform-level visibility through the Organizations API.

> [!NOTE]
>
> A connected account completes its requirements before it can process live payments. See [Onboarding](https://docs.bachs.io/connect/onboarding.md) for the full flow.

***

> [card] [Supported Currencies](https://docs.bachs.io/for-you/supported-currencies.md)
>
> Full list of collection and withdrawal currencies.

> [card] [Fees](https://docs.bachs.io/for-you/fees.md)
>
> How processing and withdrawal fees are calculated.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.