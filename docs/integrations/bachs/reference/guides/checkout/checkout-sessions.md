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

# Accept a payment with Checkout

> Create a hosted checkout, send your customer to it, and confirm the payment with a webhook.

In this guide you'll create a checkout session, redirect a customer to the hosted checkout page, and confirm the payment through a webhook. By the end you'll have a working one-time purchase flow that you can drop into your app.

A checkout session ties a price to a customer and returns a hosted `checkout_url`. Bachs resolves pricing, handles currency conversion, selects payment methods, and processes the payment. You send the customer to the URL and listen for the result.

`customer` is optional. Pass one and it's attached at creation; omit it and the hosted page collects the buyer's email and name before they can pay. See [Attach a customer](#attach-a-customer).

You price a session in one of two ways, and supply exactly one:

* `product_cart`: one or more catalog products (each item may override its price with `pricing`).
* `pricing`: a raw amount and currency, with no product. See [Charge a raw amount](#charge-a-raw-amount) below.

## Before you start

* A **sandbox API key** (`sk_sandbox_...`). See [API keys and authentication](https://docs.bachs.io/authentication.md).
* At least one **product** to sell. See [Create a product](https://docs.bachs.io/guides/products/overview.md).
* A **webhook endpoint** to receive the result. See [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md).
* For the Node.js examples, the [Bachs SDK](https://docs.bachs.io/sdks/node.md) and a `bachs` client created with your sandbox key.

> [!TIP]
>
> Everything below uses the sandbox base URL, so you can run the whole flow without moving real money.

## Steps

**1. Create the checkout session**

Call `POST /v1/checkout-sessions` with the products the customer is buying and their details. You get back a `checkout_url`.

```bash cURL theme={"dark"}
curl https://sandbox-api.bachs.io/v1/checkout-sessions \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "product_cart": [
      { "product_id": "prod_abc123", "quantity": 1 }
    ],
    "customer": { "email": "ngozi@example.com", "name": "Ngozi Okafor" },
    "success_url": "https://shop.example.com/thanks",
    "cancel_url": "https://shop.example.com/cart"
  }'
```

```ts Node.js theme={"dark"}
const checkout = await bachs.checkoutSessions.create(
  {
    product_cart: [{ product_id: "prod_abc123", quantity: 1 }],
    customer: { email: "ngozi@example.com", name: "Ngozi Okafor" },
    success_url: "https://shop.example.com/thanks",
    cancel_url: "https://shop.example.com/cart",
  },
  { idempotencyKey: `checkout-${order.id}` },
);
```

```python Python theme={"dark"}
checkout = bachs.checkout_sessions.create(
    product_cart=[{"product_id": "prod_abc123", "quantity": 1}],
    customer={"email": "ngozi@example.com", "name": "Ngozi Okafor"},
    success_url="https://shop.example.com/thanks",
    cancel_url="https://shop.example.com/cart",
    idempotency_key=f"checkout-{order.id}",
)
```

```json Response theme={"dark"}
{
  "checkout_id": "chk_2N3o4P5q6R7s8T9u",
  "checkout_url": "https://checkout.bachs.io/c/V8xQ2mZpLj9RfTa",
  "status": "open",
  "expires_at": "2026-04-27T13:00:00Z",
  "created_at": "2026-04-27T12:00:00Z"
}
```

The total charged is the sum of `unit_amount × quantity` across the cart. All products in the cart must share the same primary currency.

**2. Redirect the customer**

Send the customer to the `checkout_url` from the response. Bachs renders the hosted page, collects payment, and handles currency conversion.

```bash Redirect theme={"dark"}
HTTP/1.1 302 Found
Location: https://checkout.bachs.io/c/V8xQ2mZpLj9RfTa
```

When the customer finishes, Bachs redirects them to your `success_url` with `?checkout_id=` appended. If they cancel or abandon the checkout, they are sent to your `cancel_url`.

**3. Confirm the payment with a webhook**

Don't rely on the redirect alone. When the checkout is paid, Bachs sends [`checkout.completed`](https://docs.bachs.io/guides/webhooks/events/checkout-completed) and [`collection.succeeded`](https://docs.bachs.io/guides/webhooks/events/collection-succeeded) to your webhook endpoint. Either can arrive first: fulfil the order on whichever arrives first, once. A free checkout sends only `checkout.completed`. For a worked example that also checks the amount paid, see [Sell digital products](https://docs.bachs.io/build/use-cases/digital-products.md).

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
    "amount": "29.00",
    "currency": "USD"
  }
}
```

> [!WARNING]
>
> Redirects can be lost if the customer closes the tab. Treat the webhook as the source of truth for fulfillment, and verify its signature before trusting it. See [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md).

> [!NOTE]
>
> Provide exactly one pricing source: `product_cart` or `pricing`. Never both, and never neither.

## Charge a raw amount

When your pricing is computed at order time and you have no product to reference, pass a `pricing` object instead of a cart. Bachs creates the checkout from the amount alone, with no products and no catalog. It's the right choice when your pricing is dynamic, computed at order time, or when you want to accept a payment without defining products in Bachs first.

```bash cURL theme={"dark"}
curl https://sandbox-api.bachs.io/v1/checkout-sessions \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "pricing": { "currency": "USD", "amount": "42.00" },
    "customer": { "email": "ngozi@example.com" }
  }'
```

```ts Node.js theme={"dark"}
const checkout = await bachs.checkoutSessions.create({
  pricing: { currency: "USD", amount: "42.00" },
  customer: { email: "ngozi@example.com" },
});
```

```python Python theme={"dark"}
checkout = bachs.checkout_sessions.create(
    pricing={"currency": "USD", "amount": "42.00"},
    customer={"email": "ngozi@example.com"},
)
```

The rest of the flow is identical: you get a `checkout_url`, redirect the customer, and confirm with the `collection.succeeded` webhook.

### Pricing intent

With Adaptive Pricing on, a price in `USD` or `NGN` can be paid in another currency your payment methods take. Your price is converted into the customer's currency. An `NGN` price is not converted into `GBP`, `EUR`, `CAD` or `AUD`; see [Card payments in GBP, EUR, CAD and AUD](https://docs.bachs.io/guides/checkout/any-currency-checkout.md#card-payments-in-gbp-eur-cad-and-aud).

A price in any other currency is paid in that currency. So is every price when Adaptive Pricing is off. Crypto is the one exception: if your account takes crypto, it is offered whatever the price currency.

Add `currency_options` to lock in exact amounts for specific currencies instead of relying on the live FX rate. Bachs uses the override when the customer selects that currency, and falls back to FX for any currency not listed. Keys must be fiat currency codes you support, and cannot include `currency` itself.

```json theme={"dark"}
{
  "pricing": {
    "currency": "USD",
    "amount": "50.00",
    "currency_options": {
      "NGN": "75000.00",
      "GHS": "620.00"
    }
  }
}
```

See the [create checkout session reference](https://docs.bachs.io/api-reference/payments/create-checkout-session.md) for the full `pricing` field list, including per-currency minimums.

## Override a product price

To sell a catalog product at a different price for one checkout, set `pricing` on the cart item. Bachs charges the override instead of the catalog price, without creating a new product. It works on any product, including fixed-price ones, and supports the same price types as catalog prices (`fixed`, `custom`, and `free`). The override is in the product's primary currency and applies to that checkout only.

```bash Fixed override theme={"dark"}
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

```bash Custom (pay-what-you-want) override theme={"dark"}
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

A `custom` override lets the buyer pick the amount on the hosted page, within your bounds.

> [!NOTE]
>
> For a **one-time** product the override is snapshotted on the checkout, so it never enters your price list. For a **recurring** product it becomes the subscription's price for its whole life; Bachs mints an archived, one-off price the subscription ties to when it activates, kept out of your catalog price list.

## Attach a customer

For a new customer, provide `email`; `name` is optional and must not be blank when supplied. For an existing customer, provide `customer_id`.

Pass a new customer by email (Bachs creates or matches one), an existing customer by ID, or omit `customer` entirely and let the buyer identify themselves on the hosted page.

> [tab] New customer
>
> ```json theme={"dark"}
> {
>   "customer": {
>     "email": "ngozi@example.com",
>     "name": "Ngozi Okafor",
>     "phone_number": "+2348012345678"
>   }
> }
> ```

> [tab] Existing customer
>
> ```json theme={"dark"}
> { "customer": { "customer_id": "cust_1a2b3c4d5e6f" } }
> ```

> [tab] No customer (guest)
>
> ```json theme={"dark"}
> {
>   "product_cart": [
>     { "product_id": "prod_abc123", "quantity": 1 }
>   ],
>   "success_url": "https://shop.example.com/thanks",
>   "cancel_url": "https://shop.example.com/cart"
> }
> ```

`customer` is required for **recurring products**. A cart containing a product with a `billing_cycle` becomes a subscription checkout, which needs a durable identity to bill on renewal, and there is no opportunity to collect one later. Omitting `customer` returns `400`.

### Guest checkout

Omit `customer` on a standard hosted checkout and Bachs collects the buyer's email and name on the checkout page itself. By default they do not join your customer directory: you receive their email and name on `customer_details`, and `customer` stays `null`. Send `customer_creation: "always"` if you want them on file as a customer.

Until the buyer supplies their identity, `GET /v1/checkout-sessions/{checkout_id}` and the list endpoint return `"customer": null` and `"customer_details": null`, and the hosted page's own pricing and payment calls return `400`, since there is no one to bill yet. A malformed email returns `400` with `error_code: "VALIDATION_ERROR"`.

### Whether a guest becomes a customer: `customer_creation`

`customer_creation` decides whether collecting an identity on the hosted page also creates a customer record. Send it when you create the checkout.

| Value | What happens |
| - | - |
| `if_required` (default) | The buyer does not join your customer directory. `customer` stays `null` on every response and webhook, and no `customer.*` event fires. Their identity reaches you on `customer_details`, and their purchases group together in your dashboard so you can still look them up. |
| `always` | The buyer becomes a customer in your directory. You receive it on `customer`, and a [`customer.created`](https://docs.bachs.io/guides/webhooks/events/customer-created) or [`customer.updated`](https://docs.bachs.io/guides/webhooks/events/customer-updated) webhook fires. |

```json theme={"dark"}
{ "customer_creation": "always" }
```

The default keeps your directory to people you have an ongoing relationship with, which is usually what you want for one-time sales. Reach for `always` when you want every buyer on file, for example to look them up through the API or to bill them again by hand.

> [!NOTE]
>
> Under `always`, a buyer whose email already matches a customer you hold attaches to **that** record rather than creating a second one, so their payment history stays in one place. Matching is on the email alone, and an email typed on the checkout page is not verified, so anyone who knows one of your customers' addresses can have their purchase recorded against that customer. Under `if_required` this cannot happen: a buyer who shares an email with one of your customers stays entirely separate from them.

> [!WARNING]
>
> `customer_creation` is ignored for a subscription or a `setup`-mode checkout. Both always create a customer, whatever you pass, because recurring billing needs a durable record to keep the renewal card on. If you set `customer_creation: "if_required"` everywhere and still see new customers appearing, this is why.

See [`customer` vs `customer_details`](https://docs.bachs.io/api-reference/checkout-sessions/object#customer-vs-customer-details) for exactly which of the two you get in each case.

## Recurring products

You don't create subscriptions directly. If a product in the cart has a `billing_cycle`, Bachs turns the checkout into a subscription checkout automatically: when the customer pays, it saves their card, bills the first cycle (or defers it for a [trial](https://docs.bachs.io/guides/subscriptions/trials.md)), and creates the subscription.

On completion you receive `collection.succeeded` **and** `customer.subscription.created` + `invoice.paid`. Subscriptions are USD card only today. See [How subscriptions work](https://docs.bachs.io/guides/subscriptions/overview.md) for how they renew and how to manage them.

## Discounts and promo codes

A checkout can take money off the price. Send at most one of these fields:

* `allow_promo_codes`: `true` shows the buyer a box on the hosted page to type a promo code.
* `promo_code_id`: you apply a promo code yourself. Its limits still apply.
* `discount_id`: you apply a discount yourself, with no code and no limits.

The response then has `subtotal`, the price before the discount, and a `discount` object. `amount` is what the buyer pays. Discounts don't work on recurring products yet. See [Discounts and promo codes](https://docs.bachs.io/guides/payments/discounts.md).

## Common options

| Option | What it does |
| - | - |
| `pricing` | Per cart item. Overrides that product's price for this checkout (`fixed` or `custom`), in its primary currency. Leaves the catalog price untouched. |
| `success_url` | Where the customer lands after paying. `?checkout_id=` is appended. Must be a public `http` or `https` address: `localhost` and private network addresses are refused, in the sandbox too. |
| `cancel_url` | Where the customer is sent if they cancel or abandon. |
| `billing_currency` | Sets the currency checkout opens in. The customer can still switch to another currency the checkout offers. The checkout must already be priced in it, and a payment method must be able to charge it. See [Charge in any currency](https://docs.bachs.io/guides/checkout/any-currency-checkout.md#choose-the-starting-currency-with-billing_currency). |
| `payment_method_types` | Restricts which payment methods appear. See [Restrict payment methods](#restrict-payment-methods). |
| `reference` | Your own order or charge ID. Unique per organization for good, including checkouts that expired. Max 128 chars. |
| `customer_creation` | `if_required` (default) or `always`. Whether a buyer who identifies themselves on the hosted page becomes a customer record. See [Whether a guest becomes a customer](#whether-a-guest-becomes-a-customer-customer-creation). |
| `metadata` | Up to 20 key/value pairs, returned in webhooks. Max 10 KB. For a subscription checkout, this metadata is copied onto the subscription when the checkout succeeds. |
| `expires_in_minutes` | Session lifetime, 1 to 1440. Defaults to 60. |

## Restrict payment methods

By default a checkout offers every payment method your account is enabled for. Pass `payment_method_types` to show less than that.

Each entry is an exact payment-method **corridor**, not a payment type. Card, bank transfer, and mobile money are split into corridors: `USD_CARD` and `NGN_CARD` are separate corridors, as is each of the nine mobile money corridors. You restrict to a currency by choosing which corridors to list, not by filtering a shared `card` entry. A corridor you leave out is not offered at all. To narrow `USD_CARD` to some of its currencies, see [Limit a corridor to some currencies](#limit-a-corridor-to-some-currencies).

```bash theme={"dark"}
curl https://sandbox-api.bachs.io/v1/checkout-sessions \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "product_cart": [
      { "product_id": "prod_abc123", "quantity": 1 }
    ],
    "customer": { "email": "ngozi@example.com", "name": "Ngozi Okafor" },
    "payment_method_types": ["USD_CARD", "NGN_BANK_TRANSFER"]
  }'
```

That checkout offers USD cards and NGN bank transfer, and nothing else. NGN cards are not offered, because `NGN_CARD` is not listed. Mobile money and crypto do not appear at all, because no corridor for them is named.

A restriction only ever narrows. It cannot offer a corridor your account is not enabled for, and listing only corridors you cannot accept leaves the checkout with no way to pay, so the request fails with `CHECKOUT_RESTRICTION_LEAVES_NO_PAYMENT_METHOD`.

### The corridors

| Corridor | Method | Currency |
| - | - | - |
| `USD_CARD` | International card | USD, GBP, EUR, CAD, AUD |
| `NGN_CARD` | Card | NGN |
| `NGN_BANK_TRANSFER` | Bank transfer | NGN |
| `NGN_OPAY` | Pay with OPay | NGN |
| `MOMO_GHS` | Mobile money | GHS |
| `MOMO_KES` | Mobile money | KES |
| `MOMO_TZS` | Mobile money | TZS |
| `MOMO_UGX` | Mobile money | UGX |
| `MOMO_XAF` | Mobile money | XAF |
| `MOMO_XOF` | Mobile money | XOF |
| `MOMO_RWF` | Mobile money | RWF |
| `MOMO_MWK` | Mobile money | MWK |
| `MOMO_ZMW` | Mobile money | ZMW |
| `CRYPTO` | Crypto | all supported assets |

Do not guess which corridors your account can accept. [Supported payment methods](https://docs.bachs.io/guides/payments/payment-method-support.md) lists every corridor and whether it is enabled for you.

`CRYPTO` is one corridor covering every asset and network we support. The customer picks the one they want to pay with; whichever they choose, you are credited in USD.

> [!WARNING]
>
> Restricting only ever removes options. It cannot add a corridor or a currency your account is not already enabled for, and it cannot bring back something another rule has already ruled out. If you restrict a checkout to a corridor your account is not enabled for, that corridor stays absent and the request still succeeds.
>
> If the restriction leaves nothing payable, the request fails with `400` rather than creating a checkout the customer cannot complete.

### Limit a corridor to some currencies

`USD_CARD` takes five currencies. To offer a card in only some of them, send `payment_method_options` instead of `payment_method_types`. Each key is a corridor, and `currencies` lists the currencies to offer in it.

```json theme={"dark"}
{
  "payment_method_options": {
    "USD_CARD": { "currencies": ["GBP"] }
  }
}
```

That checkout offers a card in GBP and nothing else. A corridor you leave out is not offered, the same as with `payment_method_types`. A corridor sent as `{}` is offered in all its currencies. Send one of the two fields, not both.

GBP on a checkout priced in USD also needs Adaptive Pricing on. See [Card payments in GBP, EUR, CAD and AUD](https://docs.bachs.io/guides/checkout/any-currency-checkout.md#card-payments-in-gbp-eur-cad-and-aud).

Naming a currency the corridor cannot process is rejected with `422`, as is an empty `currencies` array. To turn a corridor off, leave its key out rather than passing an empty list.

Payment links you create in the dashboard support the same restriction, and it applies to every checkout the link creates.

## Testing

Use a sandbox key (`sk_sandbox_...`) to run the whole flow against test-mode products without moving real funds. See [Sandbox](https://docs.bachs.io/integrate/sandbox.md).

## Next steps

* [Discounts and promo codes](https://docs.bachs.io/guides/payments/discounts.md): take money off a checkout, or let buyers type a code.

* [Live demo](https://snapkit.bachs.io): a storefront running this exact flow on the sandbox, overlay and hosted page both.

* [Charge in any currency](https://docs.bachs.io/guides/checkout/any-currency-checkout.md): price in a currency you do not hold, and see what settles.

* [The checkout session object](https://docs.bachs.io/api-reference/checkout-sessions/object.md): every field the API returns and accepts.

* [Manage customers](https://docs.bachs.io/guides/customers.md): the customer object, and when a checkout creates one for you.

* [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md): receive and verify the result.

* [How subscriptions work](https://docs.bachs.io/guides/subscriptions/overview.md): sell recurring products.

* [Refunds](https://docs.bachs.io/guides/refunds.md): refund a completed payment.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.