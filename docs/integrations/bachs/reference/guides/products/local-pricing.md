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

# Sell in local currencies

> Set prices in your customers' local currencies to build trust and improve payment acceptance.

In this guide you'll set local-currency prices on a product so customers see and pay in their own currency. Charging in a familiar currency builds trust, avoids the FX fees a customer's bank would add, and gets more payments approved.

Bachs gives you two levers that work together:

* **Adaptive pricing** automatically converts your price into a customer's local currency at checkout, using the live exchange rate.
* **Currency options** let you set your own exact price per currency, overriding the automatic conversion for markets you care about.

## Before you start

* A **sandbox API key** (`sk_sandbox_...`). See [API keys and authentication](https://docs.bachs.io/authentication.md).
* Know your product's **primary currency**. It can be any supported currency and is the currency of your base price. See [Charge in any currency](https://docs.bachs.io/guides/checkout/any-currency-checkout.md) for the full list and how settlement works.

## How pricing resolves at checkout

Adaptive Pricing works with a primary price in `USD` or `NGN`. When it’s enabled, Bachs can suggest a currency based on the customer’s location and the payment methods available. The hosted checkout shows a picker when it has more than one fiat currency to display.

If the customer pays in the primary currency, Bachs uses your base price. If they pay in another currency, Bachs uses your fixed currency option for that currency when one is available. Otherwise, it converts your base price at checkout.

With Adaptive Pricing off, or with a primary price in another supported currency such as `GHS`, the checkout uses the primary currency for fiat payments. See [How the customer's currency is chosen](https://docs.bachs.io/guides/checkout/any-currency-checkout.md#how-the-customers-currency-is-chosen).

## Steps

**1. Set your own price per currency**

Add `currency_options` to the product's price. Each entry sets an exact amount for one additional currency, so you control the price in that market instead of relying on the live rate.

```bash Create a product with local prices theme={"dark"}
curl https://sandbox-api.bachs.io/v1/products \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Pro plan",
    "price": {
      "price_type": "fixed",
      "amount": "10.00",
      "currency": "USD",
      "currency_options": [
        { "currency": "GHS", "amount": "150.00" },
        { "currency": "KES", "amount": "1300.00" }
      ]
    }
  }'
```

```json Response (price) theme={"dark"}
{
  "price_type": "fixed",
  "amount": "10.00",
  "currency": "USD",
  "currency_options": [
    { "currency": "GHS", "amount": "150.00" },
    { "currency": "KES", "amount": "1300.00" }
  ]
}
```

When a customer pays in GHS, the product price is GH₵150.00. When they pay in KES, it’s KES 1,300.00.

> [!WARNING]
>
> Currency options cannot include the product's primary currency, and each currency can appear only once. Amounts are decimal strings, like all Bachs money.

**2. Turn on adaptive pricing**

For a product priced in `USD` or `NGN`, turn on Adaptive Pricing in your dashboard under checkout settings so checkout can offer your currency options.

**3. Check out and confirm the currency**

Send the customer to a [checkout](https://docs.bachs.io/guides/checkout/checkout-sessions.md). To test an eligible currency option, use `billing_currency` to open checkout in that currency.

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

If your product has a USD base price and the customer pays its converted NGN equivalent, Bachs credits your USD balance. If they pay a fixed NGN price you set, Bachs credits your NGN balance when you hold one. See [NGN checkout settlement](https://docs.bachs.io/guides/checkout/any-currency-checkout.md#ngn-checkout-settlement).

## Supported currencies

You can set currency options in any of these:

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

Your primary currency can be any of these too. It cannot also be a currency option on the same product.

GBP, EUR, CAD and AUD are paid by card only. On a USD product, a GBP, EUR, CAD or AUD option you set is the price the customer pays in that currency. Without one, we convert your USD price. See [Card payments in GBP, EUR, CAD and AUD](https://docs.bachs.io/guides/checkout/any-currency-checkout.md#card-payments-in-gbp-eur-cad-and-aud).

## Custom and free products

Currency options carry the same pricing shape as the base price:

* **Fixed** products: set `amount` per currency (as above).
* **Custom** (pay-what-you-want) products: set `preset_amount`, `minimum_amount`, and `maximum_amount` per currency instead of `amount`.
* **Free** products: no amounts needed.

## Update the currencies later

Update a product's price to change its `currency_options`. Send the complete set you want to keep; the list is replaced, so omitting a currency removes it.

## Next steps

* [Create and manage products](https://docs.bachs.io/guides/products/overview.md): pricing, currencies, and recurring products.
* [The product object](https://docs.bachs.io/api-reference/products/object.md): the full `currency_options` field reference.
* [Accept a payment](https://docs.bachs.io/guides/checkout/checkout-sessions.md): send the customer to checkout.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.