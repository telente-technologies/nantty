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

# Set a one-off price for a checkout

> Charge a catalog product at a one-off price for a single checkout, without changing your catalog.

Charge a catalog product at a different price for one checkout. You keep selling the same product, and the price for that session is whatever you set on the cart item. Bachs creates no new product, and your catalog price stays as it is.

Reach for it when the price is decided at order time rather than in your catalog: a negotiated deal, a customer-specific rate, a computed or usage-derived amount, or a one-off discount. The catalog stays clean; the override lives on the checkout.

## Before you start

* A **sandbox API key** (`sk_sandbox_...`). See [API keys and authentication](https://docs.bachs.io/authentication.md).
* A **catalog product** to override. See [Create a product](https://docs.bachs.io/guides/products/overview.md).

> [!TIP]
>
> Everything below uses the sandbox base URL, so you can run the whole flow without moving real money.

## How it works

Add a `pricing` object to a `product_cart` item. Bachs charges the override instead of the product's catalog price for that checkout only.

```bash Request theme={"dark"}
curl https://sandbox-api.bachs.io/v1/checkout-sessions \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "product_cart": [
      {
        "product_id": "prod_abc123",
        "quantity": 1,
        "pricing": { "price_type": "fixed", "amount": "19.00" }
      }
    ],
    "customer": { "email": "ngozi@example.com" }
  }'
```

```json Response theme={"dark"}
{
  "checkout_id": "chk_2N3o4P5q6R7s8T9u",
  "status": "open",
  "source_type": "CHECKOUT_SESSION",
  "amount": "19.00",
  "currency": "USD",
  "checkout_url": "https://checkout.bachs.io/c/V8xQ2mZpLj9RfTa",
  "products": [
    {
      "product_id": "prod_abc123",
      "quantity": 1,
      "unit_amount": "19.00",
      "currency": "USD",
      "price_type": "fixed",
      "line_total": "19.00"
    }
  ]
}
```

The override is in the product's primary currency and applies to that checkout only. From here the flow is the ordinary checkout: redirect the customer to `checkout_url` and confirm with the `collection.succeeded` webhook. See [Accept a payment with Checkout](https://docs.bachs.io/guides/checkout/checkout-sessions.md).

## Price types

Ad-hoc pricing supports the same price types as catalog prices, with one exception.

| `price_type` | What it does |
| - | - |
| `fixed` | A set amount. Put it in `pricing.amount`. |
| `custom` | Pay-what-you-want, bounded by `minimum_amount` / `maximum_amount` with an optional `preset_amount`. |
| `free` | No charge. The line is \$0; the checkout completes without payment. On a recurring product it creates a free subscription (no card, renews with no charge). |

A `custom` override lets the buyer choose the amount on the hosted checkout page, within your bounds:

```bash Custom (pay-what-you-want) theme={"dark"}
curl https://sandbox-api.bachs.io/v1/checkout-sessions \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "product_cart": [
      {
        "product_id": "prod_abc123",
        "quantity": 1,
        "pricing": {
          "price_type": "custom",
          "preset_amount": "10.00",
          "minimum_amount": "5.00",
          "maximum_amount": "100.00"
        }
      }
    ],
    "customer": { "email": "ngozi@example.com" }
  }'
```

The response shows the line as `price_type: "custom"` with the bounds, priced at the preset until the buyer changes it on the hosted page.

## One-time vs recurring

The override behaves differently depending on whether the product is one-time or recurring, but in both cases it stays out of your catalog price list.

* **One-time product.** The override is snapshotted on the checkout. No price row is created; nothing changes in your catalog.
* **Recurring product.** The override becomes the subscription's price for its whole life. When the subscription activates, Bachs stores the settled amount as an archived, one-off price the subscription ties to.

> [!NOTE]
>
> An ad-hoc price is a one-off. It is never returned by the product price list and cannot be reused across checkouts. To sell at a price repeatedly, add it to the catalog instead.

## Testing

Use a sandbox key (`sk_sandbox_...`) to run the whole flow against test-mode products without moving real funds. See [Sandbox](https://docs.bachs.io/integrate/sandbox.md).

## Next steps

* [Accept a payment with Checkout](https://docs.bachs.io/guides/checkout/checkout-sessions.md): the full checkout flow ad-hoc pricing plugs into, including [charging a raw amount](https://docs.bachs.io/guides/checkout/checkout-sessions.md#charge-a-raw-amount) with no product at all.
* [How subscriptions work](https://docs.bachs.io/guides/subscriptions/overview.md): how a recurring ad-hoc price renews.
* [The checkout session object](https://docs.bachs.io/api-reference/checkout-sessions/object.md): every field the API accepts and returns.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.