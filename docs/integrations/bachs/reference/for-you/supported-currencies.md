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

# Supported currencies

> Currencies accepted for payment collection and available for withdrawals.

Collection currencies and withdrawal currencies are separate. What you can collect from customers is not the same as what you can withdraw.

A third set matters if you run a platform: the currencies an account can **hold** as a balance. It is narrower than either list here. See [Balance currencies](#balance-currencies).

***

## Payment collection

### Card payments

Cards are charged in USD, GBP, EUR, CAD, AUD or NGN. Visa, Mastercard, and all major card networks are supported, along with Apple Pay and Google Pay where available.

A card charge in USD settles to your Bachs balance in USD, whatever country the cardholder is in. On a checkout priced in USD, a card charge in GBP, EUR, CAD or AUD settles in USD as well. See [Card payments in GBP, EUR, CAD and AUD](https://docs.bachs.io/guides/checkout/any-currency-checkout.md#card-payments-in-gbp-eur-cad-and-aud) for how the buyer's price is worked out.

### Fiat

| Currency | Code | Payment Methods |
| - | - | - |
| US Dollar | `USD` | Card |
| British Pound | `GBP` | Card |
| Euro | `EUR` | Card |
| Canadian Dollar | `CAD` | Card |
| Australian Dollar | `AUD` | Card |
| Nigerian Naira | `NGN` | Card, Bank Transfer |
| Ghanaian Cedi | `GHS` | Mobile Money |
| Kenyan Shilling | `KES` | Mobile Money |
| Malawian Kwacha | `MWK` | Mobile Money |
| Rwandan Franc | `RWF` | Mobile Money |
| Tanzanian Shilling | `TZS` | Mobile Money |
| Ugandan Shilling | `UGX` | Mobile Money |
| Central African CFA Franc | `XAF` | Mobile Money |
| West African CFA Franc | `XOF` | Mobile Money |
| Zambian Kwacha | `ZMW` | Mobile Money |

Bank transfer collects in NGN only. Every other local currency here is collected through mobile money.

### Crypto

Crypto is collected on the networks listed below. The token and network together decide the code you send.

| Token | Network | Code |
| - | - | - |
| Tether | Tron (TRC-20) | `USDT_TRC20` |
| Tether | BNB Chain (BEP-20) | `USDT_BEP20` |
| Tether | Ethereum (ERC-20) | `USDT_ERC20` |
| Tether | Solana | `USDT_SOL` |
| Tether | Celo | `USDT_CELO` |
| USD Coin | BNB Chain (BEP-20) | `USDC_BEP20` |
| USD Coin | Ethereum (ERC-20) | `USDC_ERC20` |
| USD Coin | Solana | `USDC_SOL` |
| USD Coin | Base | `USDC_BASE` |
| USD Coin | Celo | `USDC_CELO` |
| Ether | Ethereum | `ETH_ETH` |
| Ether | Base | `ETH_BASE` |
| Solana | Solana | `SOL_SOL` |
| BNB | BNB Chain (BEP-20) | `BNB_BEP20` |
| Celo | Celo | `CELO_CELO` |

> [!NOTE]
>
> To fetch the live list of crypto codes a checkout accepts, call [`GET /v1/payment-methods`](https://docs.bachs.io/api-reference/payments/list-payment-methods) and read the `currencies` of the `CRYPTO` method. `GET /v1/currencies/supported` returns every currency we know, grouped by `fiat` and `crypto`. Its `crypto` group also lists assets a checkout does not accept, such as `BTC_BTC`, so do not use it to decide what to offer.

***

## Balance currencies

A balance currency is one you can **hold** money in. It is a narrower set than what you can collect, because collecting in a currency does not mean we keep a balance in it: a payment in a currency you do not hold is converted into one you do.

| Currency | Code |
| - | - |
| US Dollar | `USD` |
| Nigerian Naira | `NGN` |

USD is always held and cannot be turned off. Any other currency here has to be enabled on the account before it can be used.

Holding a currency decides what an account **settles** in, not what it can charge in. A checkout can be priced in any supported currency, held or not, and converts on the way to the balance. This holds for one-time and recurring (subscription) checkouts alike: a subscription priced in a currency you do not hold still bills each renewal in that currency and settles the proceeds as your settlement currency (USD unless you hold the priced one). A subscription keeps its price currency for its whole life, since renewals run months later without the buyer present.

This matters most if you run a platform. A new account holds only USD, so a connected account that sells in its own market's currency has to be given that currency to keep its takings in it. See [Currencies the account holds](https://docs.bachs.io/connect/reference/fields.md#update-an-account) for the call that does it, and [Charge in any currency](https://docs.bachs.io/guides/checkout/any-currency-checkout.md) for how pricing and settlement differ.

> [!NOTE]
>
> Collecting in a currency that is not on this list still works. The payment converts into a currency you hold, at the rate quoted on the charge. See [How conversion works](#how-conversion-works).

***

## Withdrawals

Global payouts are available to all Bachs users. Account verification, destination approval and sufficient available funds are still required.

### Fiat

| Currency | Code | Withdrawal method | Availability |
| - | - | - | - |
| Nigerian Naira | `NGN` | Local bank transfer | Accounts enabled for payouts |
| Ghanaian Cedi | `GHS` | Local bank transfer, mobile money | Available for withdrawals |
| Kenyan Shilling | `KES` | Local bank transfer, mobile money | Available for withdrawals |
| Tanzanian Shilling | `TZS` | Local bank transfer, mobile money | Available for withdrawals |
| Ugandan Shilling | `UGX` | Local bank transfer | Available for withdrawals |
| British Pound | `GBP` | Faster Payments | Available for withdrawals |
| US Dollar | `USD` | ACH, Wire, Real-Time Payments (RTP) | Available for withdrawals |
| Canadian Dollar | `CAD` | EFT, Interac to email or bank account | Available for withdrawals |
| Euro | `EUR` | SEPA | Available for withdrawals |

EUR destinations include France, Germany, Spain, Italy and the Netherlands. See [Payout currencies and methods](https://docs.bachs.io/guides/payouts/global-payouts.md) for the country list, your bank or wallet details and funding requirements.

International bank and mobile money withdrawals draw from your USD balance. A payout in another currency needs a conversion quote. These destination currencies do not add currencies you can hold as a balance; see [Balance currencies](#balance-currencies).

SWIFT withdrawals are not currently offered. A BIC required for a SEPA destination identifies the bank; it does not select a SWIFT payout.

### Crypto

| Token | Network | Code |
| - | - | - |
| Tether | Tron (TRC-20) | `USDT_TRC20` |
| Tether | BNB Chain (BEP-20) | `USDT_BEP20` |
| Tether | Ethereum (ERC-20) | `USDT_ERC20` |
| Tether | Solana | `USDT_SOL` |
| USD Coin | Ethereum (ERC-20) | `USDC_ERC20` |
| USD Coin | BNB Chain (BEP-20) | `USDC_BEP20` |
| USD Coin | Solana | `USDC_SOL` |
| USD Coin | Base | `USDC_BASE` |

> [!NOTE]
>
> `GET /v1/currencies/payout-supported` lists configured withdrawal currencies, grouped by `fiat` and `crypto`. A currency appearing in the response does not mean every withdrawal method supports it. Use a supported destination type and check `is_usable` before withdrawing.

***

## How conversion works

For a cross-currency payout, create a quote before sending the payout. The quote shows `from_currency`, `to_currency`, `from_amount`, `to_amount`, `exchange_rate` and `expires_at`.

`from_amount` is the source amount to convert; `to_amount` is the amount payable in the destination currency. The withdrawal fee is added to the source amount, so your balance must cover both. The quote request's `amount` is in the source currency.

Send the quote's `quote_id` with the registered destination ID and omit `amount` from the payout request. For a same-currency payout, send `amount` without a quote. That `amount` is what your destination receives. Reconcile the payout using `total_debited`, which includes the fee. See [How payouts work](https://docs.bachs.io/guides/payouts/how-payouts-work.md#amounts-conversion-and-fees) and [Fees](https://docs.bachs.io/for-you/fees.md#withdrawal-fees).

***

## Related

> [card] [Create Payout](https://docs.bachs.io/api-reference/payouts/create-payout.md)
>
> Initiate a withdrawal to a configured payout destination.

> [card] [Withdrawal Webhook Events](https://docs.bachs.io/guides/webhooks/overview.md)
>
> Receive real-time updates on withdrawal status.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.