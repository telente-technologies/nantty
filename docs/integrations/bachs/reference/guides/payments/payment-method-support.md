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

# Supported payment methods

> Every payment method Bachs supports, the currencies each one accepts, and which products they work with.

Payment methods accept certain currencies and work with certain products. Check that the methods you need cover your customers before you build.

* [Currency support](#currency-support)
* [Smallest payment](#smallest-payment)
* [Product support](#product-support)
* [Why a checkout has no payment method](#why-a-checkout-has-no-payment-method)
* [How methods are named](#how-methods-are-named)

> [!NOTE]
>
> This page describes what the platform supports. Your own account may have fewer methods enabled, and a single checkout can offer fewer still. The `payment_methods` array on a [checkout session](https://docs.bachs.io/guides/checkout/checkout-sessions.md) is the list your customer actually sees.

## Currency support

Each row below is one corridor. A corridor name is the value you send in `payment_method_types`, and for everything except card it is also the value the API returns on `payment_method`. See [How methods are named](#how-methods-are-named) for the card exception.

| Payment method | Corridor | Currency | Type |
| - | - | - | - |
| Card | `USD_CARD` | `USD`, `GBP`, `EUR`, `CAD`, `AUD` | Fiat |
| Card | `NGN_CARD` | `NGN` | Fiat |
| Bank transfer | `NGN_BANK_TRANSFER` | `NGN` | Fiat |
| Pay with OPay | `NGN_OPAY` | `NGN` | Fiat |
| Mobile money | `MOMO_GHS` | `GHS` | Fiat |
| Mobile money | `MOMO_KES` | `KES` | Fiat |
| Mobile money | `MOMO_TZS` | `TZS` | Fiat |
| Mobile money | `MOMO_UGX` | `UGX` | Fiat |
| Mobile money | `MOMO_XAF` | `XAF` | Fiat |
| Mobile money | `MOMO_XOF` | `XOF` | Fiat |
| Mobile money | `MOMO_RWF` | `RWF` | Fiat |
| Mobile money | `MOMO_MWK` | `MWK` | Fiat |
| Mobile money | `MOMO_ZMW` | `ZMW` | Fiat |
| Crypto | `CRYPTO` | `BNB_BEP20`, `CELO_CELO`, `ETH_BASE`, `ETH_ETH`, `SOL_SOL`, `USDC_BASE`, `USDC_BEP20`, `USDC_CELO`, `USDC_ERC20`, `USDC_SOL`, `USDT_BEP20`, `USDT_CELO`, `USDT_ERC20`, `USDT_SOL`, `USDT_TRC20` | Crypto |

`USD_CARD` is the international card. It takes `GBP`, `EUR`, `CAD` and `AUD` as well as `USD`, and the money reaches your balance as described in [Card payments in GBP, EUR, CAD and AUD](https://docs.bachs.io/guides/checkout/any-currency-checkout.md#card-payments-in-gbp-eur-cad-and-aud).

A crypto code names the asset and the network together. The same asset on a different network is a different value, and sending to the wrong network loses the funds.

**Pay with OPay** sends the customer to OPay's own page to approve the payment from their OPay account, then brings them back. It accepts NGN only, and it uses the same account approval as NGN bank transfer. An OPay payment cannot be refunded. It has its own switch, **Pay with OPay**, in **Settings > Checkouts**. Turn it off there and NGN bank transfer stays on.

## Smallest payment

A checkout priced below a method's smallest payment does not offer that method. A method can be enabled and still not appear on a small checkout for that reason.

| Method | Smallest payment |
| - | - |
| NGN bank transfer | NGN 100 |
| NGN card | NGN 100 |
| Pay with OPay | NGN 200 |
| USD card | \$1.00 |
| Crypto | \$0.10, in any coin. The price is measured in USD. |

For example, a NGN 150 checkout can offer NGN bank transfer and NGN card, but not Pay with OPay.

## Product support

| Payment method | One-time payment | Subscription | Save for later | Free trial | Payment links |
| - | - | - | - | - | - |
| Card (`USD`) | ✓ Supported | ✓ Supported | ✓ Supported | ✓ Supported | ✓ Supported |
| Card (`NGN`) | ✓ Supported | Unsupported | While paying only | Unsupported | ✓ Supported |
| Bank transfer | ✓ Supported | Unsupported | Unsupported | Unsupported | ✓ Supported |
| Pay with OPay | ✓ Supported | Unsupported | Unsupported | Unsupported | ✓ Supported |
| Mobile money | ✓ Supported | Unsupported | Unsupported | Unsupported | ✓ Supported |
| Crypto | ✓ Supported | Unsupported | Unsupported | Unsupported | ✓ Supported |

**Subscription** means the method can back a recurring charge. Only cards can, because later cycles are billed without the customer present. Today that means `USD` cards only.

**Save for later** means the method can be stored on a customer and charged again, which a [setup checkout](https://docs.bachs.io/guides/checkout/checkout-sessions.md) collects. Only the card rail matching the checkout's currency can do this, so a setup checkout in USD offers the USD card and nothing else. An `NGN` card can be saved only while the customer pays. It cannot be saved on a checkout that charges nothing. See [Why a checkout cannot save a card](https://docs.bachs.io/guides/payments/charge-a-saved-card.md#why-a-checkout-cannot-save-a-card).

**Free trial** means the method can start a subscription that takes no money up front. It requires saving the method without charging it, so it follows the same rule as Save for later.

## Why a checkout has no payment method

A checkout that cannot offer anything is refused when you create it rather than handed to a customer who cannot pay. Creating it would send that customer to a page with nothing to pay with.

Four error codes cover this, and which one you get tells you where the problem is.

| Code | What it means |
| - | - |
| `ACCOUNT_NOT_ACTIVATED` | The account has methods configured, but is not approved to accept live payments yet. Go to step 2. |
| `ACCOUNT_PAYMENT_METHODS_RESTRICTED` | Every method on the account is restricted. Your own settings cannot lift this. Go to step 2. |
| `CHECKOUT_HAS_NO_PAYMENT_METHOD` | Nothing was available before any restriction of yours was applied, and the account is not the reason. Start at step 1. |
| `CHECKOUT_RESTRICTION_LEAVES_NO_PAYMENT_METHOD` | Your own `payment_method_types` narrowed the checkout to nothing. A subscription checkout restricted to bank transfer is the common way to hit it. |

Work through these in order.

**1. Read what your account has enabled.** Call [`GET /v1/accounts/checkout/settings`](https://docs.bachs.io/api-reference/organizations/get-checkout-settings). At least one corridor in `enabled_payment_methods` needs `"enabled": true`. `CRYPTO` also needs at least one asset set to `true` in its `currencies` map, since a `CRYPTO` entry that is enabled with every asset `false` offers nothing.

**2. Confirm the account can currently use it.** `enabled_payment_methods` is your own configuration. It does not tell you whether the account is able to collect with those methods, and a method can read as enabled while the account cannot offer it. Two things cause that, and they have their own error codes. `ACCOUNT_NOT_ACTIVATED` means the account has not finished verification and is not live yet, which is the most common cause on a new live key: see [Create and verify your account](https://docs.bachs.io/go-live.md), or keep building against a sandbox key, where every method is available. `ACCOUNT_PAYMENT_METHODS_RESTRICTED` means the methods have been restricted on the account, which you cannot change from your own settings: contact [support@bachs.io](mailto:support@bachs.io).

**3. Check the currency you are collecting in.** When `adaptive_pricing` is `false`, the checkout can only be paid in its `base_currency`, so any method that does not accept that currency drops out. Either turn adaptive pricing on, or price the checkout in a currency your enabled methods accept. The [currency support](#currency-support) table above lists which method accepts what.

**4. Check what the checkout is for.** Subscriptions, free trials, and setup checkouts can only be paid by card, as the [product support](#product-support) table sets out. They need a card enabled in a currency you can charge, and enabling bank transfer or mobile money does not help them.

If all four check out and you still cannot create a checkout, send your account ID and the full error response to [support@bachs.io](mailto:support@bachs.io).

## How methods are named

A corridor name is the same wherever it appears, with one exception. The value you use to restrict a checkout in [`payment_method_types`](https://docs.bachs.io/guides/checkout/checkout-sessions#restrict-payment-methods) is the value the API returns as `payment_method` on a `payment` or `checkout` object, for every method except card.

```json theme={"dark"}
{ "payment_method_types": ["USD_CARD"] }
```

That offers `USD_CARD` and drops `NGN_CARD`. A card charge reports `payment_method` as `CARD`, not `USD_CARD` or `NGN_CARD`. Read the charge's currency to tell which card corridor collected it: `NGN` is `NGN_CARD`, and `USD`, `GBP`, `EUR`, `CAD` or `AUD` is `USD_CARD`. Bank transfer, Pay with OPay, mobile money, and crypto have no such exception: the corridor name you restrict with is the value you get back.

| Where it appears | Card | Bank transfer | Pay with OPay | Mobile money | Crypto |
| - | - | - | - | - | - |
| `payment_method_types` value (request) | `USD_CARD` / `NGN_CARD` | `NGN_BANK_TRANSFER` | `NGN_OPAY` | `MOMO_GHS` … `MOMO_ZMW` | `CRYPTO` |
| `payment_method` (response) | `CARD` | `NGN_BANK_TRANSFER` | `NGN_OPAY` | `MOMO_GHS` … `MOMO_ZMW` | `CRYPTO` |

## Related

* [Restrict payment methods](https://docs.bachs.io/guides/checkout/checkout-sessions.md#restrict-payment-methods): limit what one checkout offers
* [Supported currencies](https://docs.bachs.io/for-you/supported-currencies.md): collection, balance, and withdrawal currencies


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.