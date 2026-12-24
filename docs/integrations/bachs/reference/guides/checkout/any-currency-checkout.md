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

# Charge in any currency

> Price a product in your customer's currency, collect on a local payment method, and settle to the balance you hold.

You can price a product in a currency your Bachs account doesn’t hold. A single checkout can involve three currencies.

| Currency | What it means |
| - | - |
| **Price currency** | The currency you set on the product or in `pricing.currency` when you create a checkout with a raw amount. |
| **Payment currency** | The currency the customer pays in. The `collection.succeeded` webhook reports this as `data.currency`. |
| **Settlement currency** | The currency Bachs credits to your balance, either `USD` or `NGN`. |

For example, you can set a price of GH₵150, collect GH₵150 from the customer, and settle to your USD balance.

## Before you start

* A **sandbox API key** (`sk_sandbox_...`). See [API keys and authentication](https://docs.bachs.io/authentication.md).
* A **webhook endpoint** to receive the result. See [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md).

> [!TIP]
>
> Everything below uses the sandbox base URL, so you can run the whole flow without moving real money.

## Currencies you can price in

| Code | Currency | Code | Currency |
| - | - | - | - |
| USD | United States Dollar | RWF | Rwandan Franc |
| NGN | Nigerian Naira | TZS | Tanzanian Shilling |
| GBP | British Pound | UGX | Ugandan Shilling |
| EUR | Euro | XAF | Central African CFA |
| CAD | Canadian Dollar | XOF | West African CFA |
| AUD | Australian Dollar | ZMW | Zambian Kwacha |
| GHS | Ghanaian Cedi | KES | Kenyan Shilling |
| MWK | Malawian Kwacha | | |

Any of these can be a product's primary currency, a `pricing.currency` on a raw amount, or a `currency_options` entry. Crypto asset codes such as `USDT_TRC20` are not currencies you price in; they are how a customer can choose to pay. See [Local pricing](https://docs.bachs.io/guides/products/local-pricing.md) for setting several prices on one product.

## Steps

**1. Price the product in the local currency**

Set `price.currency` to the currency you want to sell in. Nothing about your account needs to change first.

```bash Create a GHS product theme={"dark"}
curl https://sandbox-api.bachs.io/v1/products \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Pro plan",
    "price": {
      "price_type": "fixed",
      "amount": "150.00",
      "currency": "GHS"
    }
  }'
```

```json Response (price) theme={"dark"}
{
  "price_type": "fixed",
  "amount": "150.00",
  "currency": "GHS",
  "currency_options": []
}
```

**2. Create the checkout**

Nothing extra is needed. The checkout takes its currency from the cart.

```bash Request theme={"dark"}
curl https://sandbox-api.bachs.io/v1/checkout-sessions \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "product_cart": [
      { "product_id": "prod_abc123", "quantity": 1 }
    ],
    "customer": { "email": "kwame@example.com", "name": "Kwame Mensah" }
  }'
```

```json Response theme={"dark"}
{
  "checkout_id": "chk_2N3o4P5q6R7s8T9u",
  "checkout_url": "https://checkout.bachs.io/c/V8xQ2mZpLj9RfTa",
  "mode": "payment",
  "amount": "150.00",
  "currency": "GHS",
  "billing_currency": "GHS",
  "status": "open",
  "expires_at": "2026-04-27T13:00:00Z"
}
```

**3. Send the customer to the checkout**

The hosted page shows `GH₵ 150.00` and offers the payment methods that can charge Cedi. A `GHS` price keeps the checkout in Cedi, even when Adaptive Pricing is enabled. See [How the customer's currency is chosen](#how-the-customers-currency-is-chosen).

**4. Receive the payment and the settlement**

The `collection.succeeded` webhook reports the currency the customer paid in.

```json collection.succeeded theme={"dark"}
{
  "id": "evt_3ab4e0d5d2",
  "type": "collection.succeeded",
  "created_at": "2026-04-27T12:04:00Z",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "charge_id": "ch_1a2b3c4d5e6f",
    "checkout_id": "chk_2N3o4P5q6R7s8T9u",
    "status": "SUCCEEDED",
    "amount": "150.00",
    "currency": "GHS"
  }
}
```

Bachs converts the GHS amount to your USD or NGN balance currency at settlement. See [What lands in your balance](#what-lands-in-your-balance).

## How the customer's currency is chosen

| Price currency | What the customer sees | Currency chooser |
| - | - | - |
| `USD` or `NGN` with Adaptive Pricing on | The price in an available payment currency | Yes, if more than one fiat currency is available |
| `USD` or `NGN` with Adaptive Pricing off | The price in the currency you set | No |
| Any other supported currency | The price in the currency you set | No |

For example, say you price a product at ₦15,000 and turn on Adaptive Pricing. If checkout offers a payment method in `GHS`, the customer can pay the Cedi equivalent. If you set a [fixed GHS price](https://docs.bachs.io/guides/products/local-pricing.md), checkout uses that price when the customer pays in GHS.

A price in `GBP`, `EUR`, `CAD` or `AUD` is one of the "any other" currencies. The customer pays in that currency, and only by card, because card is the only method that takes them.

## Card payments in GBP, EUR, CAD and AUD

A card can pay in `GBP`, `EUR`, `CAD` or `AUD` as well as `USD`. On a checkout priced in `USD`, the customer sees these currencies only when Adaptive Pricing is on. With it off, they pay in `USD`.

**The customer's price.** Your `USD` price is converted into the customer's currency, and you are paid your `USD` price in `USD`.

If you set your own price in that currency with a [currency option](https://docs.bachs.io/guides/products/local-pricing.md), the customer pays your price instead. Nothing is converted.

**Our fee.** The card fee is worked out on what the customer pays, in their currency. See [Fees](https://docs.bachs.io/for-you/fees.md#international-card-payments). If your customers pay the processing fee, it is added to their total. If you pay it, it comes out of what you are paid.

**What does not convert.** Only a `USD` price is converted into these four currencies. A checkout priced in `NGN` is never converted into them: the customer can pay in one only at a price you set for it with a currency option. A checkout priced in `GBP`, `EUR`, `CAD` or `AUD` is paid in that currency only.

**Who has them.** If you had International Cards on, the four currencies were switched on for you on 14 December 2026. A new account gets them by default.

**Turning them off.** The four currencies come with international cards. Turn **International Cards** off in **Settings > Checkouts** and none of the five card currencies is offered. To limit one checkout to a single card currency, see [Limit a corridor to some currencies](https://docs.bachs.io/guides/checkout/checkout-sessions.md#limit-a-corridor-to-some-currencies).

## Choose the starting currency with `billing_currency`

Set `billing_currency` to choose the currency checkout opens in. Choose the primary price currency or a currency with an eligible price option.

It does not lock the checkout. The customer can still switch to any other currency the checkout offers, on hosted checkout and in Elements. To take one currency only, see [Take one currency only](#take-one-currency-only).

```bash theme={"dark"}
curl https://sandbox-api.bachs.io/v1/checkout-sessions \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "product_cart": [{ "product_id": "prod_abc123", "quantity": 1 }],
    "customer": { "email": "kwame@example.com" },
    "billing_currency": "GHS"
  }'
```

Two conditions must both hold, and each has its own error:

1. **The checkout must be priced in that currency**, as its primary currency or as a `currency_options` entry. Otherwise the request fails with `BILLING_CURRENCY_NOT_AVAILABLE`, and the message lists the currencies that are priced.
2. **A payment method on the checkout must be able to charge it.** Otherwise the request fails with `BILLING_CURRENCY_HAS_NO_PAYMENT_METHOD`, and the message lists the currencies that can be charged.

The second condition is the one that catches people out on subscriptions. A monthly product can carry a `GHS` price, but subscriptions are card only and no card corridor charges Cedi, so `billing_currency: "GHS"` on a subscription checkout is refused. Requesting a currency nothing can collect fails at creation rather than producing a checkout the customer cannot complete.

## Take one currency only

To make one checkout take a single currency, list only the payment methods that charge it in `payment_method_types`. This checkout takes naira and nothing else:

```json theme={"dark"}
{
  "pricing": { "currency": "NGN", "amount": "15000.00" },
  "payment_method_types": ["NGN_CARD", "NGN_BANK_TRANSFER", "NGN_OPAY"]
}
```

`USD_CARD` takes five currencies, so name the one you want with `payment_method_options` instead. See [Limit a corridor to some currencies](https://docs.bachs.io/guides/checkout/checkout-sessions.md#limit-a-corridor-to-some-currencies).

Leave `CRYPTO` out too, because a customer can pay with crypto whatever the price currency.

To do this for every checkout on your account, turn Adaptive Pricing off. Customers then pay in the currency you priced in. Crypto is still offered if your account takes it.

## What lands in your balance

Bachs determines settlement from the price used for the payment. If the customer pays a fixed currency option you set, that option is the price used for settlement. If checkout converted the base price for the customer, settlement still follows the base price.

If your account holds the currency of that price, Bachs settles to that balance. Otherwise, Bachs converts the amount to your default settlement currency when the payment settles. Use [Get balances](https://docs.bachs.io/api-reference/accounts/get-balances.md) to check the amount credited.

## NGN checkout settlement

In the dashboard, use **Balance currencies** in [withdrawal settings](https://app.bachs.io/settings?tab=withdrawals) to manage whether your organization holds an NGN balance.

*Image: The Balance currencies card in withdrawal settings: US dollar balances always enabled, and a switch turning on Nigerian naira balances.*

| Price used for the payment | Customer pays | Settlement currency |
| - | - | - |
| NGN base price | NGN or an available converted equivalent | NGN if you hold it, otherwise your default settlement currency |
| USD base price converted at checkout | NGN | USD |
| Fixed NGN currency option on a USD product | NGN | NGN if you hold it, otherwise your default settlement currency |

For processing fees and conversion charges, see [Fees](https://docs.bachs.io/for-you/fees.md).

## Recurring products

A subscription is priced the same way as a one-time checkout: in any supported currency, whether or not you hold it. Each renewal charges the saved card in that currency and the proceeds settle into your settlement currency (USD unless you hold the priced currency), the same conversion a one-time charge makes. The one thing that stays fixed is the price currency: a subscription bills in the currency it was created with for its whole life, since renewals run months later without the buyer present.

The subscribe page only offers the methods that can bill the price currency off-session, so a `USD` plan shows the USD card and nothing that cannot renew it.

> [!NOTE]
>
> Today a recurring checkout priced in a currency you do not hold is still refused at creation with `BASE_CURRENCY_NOT_HELD_BY_ORG`, while the settle-to-USD path above is rolled out for renewals. Until then, hold the price currency (or price the plan in one you hold) to create the subscription. One-time checkouts are unaffected and already price in any currency.

See [How subscriptions work](https://docs.bachs.io/guides/subscriptions/overview.md) for how renewals work.

## Errors

| Code | Status | Cause and resolution |
| - | - | - |
| `BILLING_CURRENCY_NOT_AVAILABLE` | 400 | Nothing in the checkout is priced in the requested currency. Add a price in that currency, or request one that is listed in the message. |
| `BILLING_CURRENCY_HAS_NO_PAYMENT_METHOD` | 400 | The checkout is priced in that currency, but no payment method it offers can charge it. Request one of the currencies listed in the message. |
| `BASE_CURRENCY_NOT_HELD_BY_ORG` | 422 | A recurring checkout was priced in a currency you do not hold. A current limitation until renewals settle to USD like one-time charges: for now, price the recurring product in a currency you hold. |
| `BASE_CURRENCY_NOT_COLLECTIBLE` | 422 | Nothing can collect the currency the checkout is priced in. Crypto asset codes are refused here: an asset code names a rail, not a price. |
| `BASE_CURRENCY_NOT_ENABLED` | 422 | The currency is collectible, but not enabled for your organization. Enable it in your checkout settings. |
| `BASE_CURRENCY_NOT_CONVERTIBLE` | 422 | The currency can be collected, but there is no rate to settle it into your settlement currency. The checkout is refused rather than created with money that could not be paid out. |
| `CART_CURRENCY_MISMATCH` | 400 | Every product in one checkout must share the same primary currency. Split the cart, or give the products a common currency. |

## Next steps

* [Local pricing](https://docs.bachs.io/guides/products/local-pricing.md): set several prices on one product.
* [Accept a payment with Checkout](https://docs.bachs.io/guides/checkout/checkout-sessions.md): the full checkout flow.
* [Supported payment methods](https://docs.bachs.io/guides/payments/payment-method-support.md): which corridors your account can accept.
* [Get balances](https://docs.bachs.io/api-reference/accounts/get-balances.md): what has settled and in which currency.
* [How money moves through Bachs, from checkout to your bank account](https://bachs.io/blog/how-money-moves-through-bachs) on the Bachs blog: accepting many currencies and settling in yours, without the jargon.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.