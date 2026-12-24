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

# Deposit limits

> Per-payment-method caps on the maximum amount a customer can pay in a single charge.

Each payment method has a largest amount it can take in one payment. Limits can be changed per account. [Virtual account deposits](#virtual-account-deposits) work differently, because a bank transfer cannot be refused once it is sent.

## How limits work

Every payment method has a largest single payment it can take. When you create a checkout, each method is checked against the checkout's price.

* **Some methods can take the amount.** The checkout is created without the ones that cannot. The create checkout session response lists the methods that were dropped in `excluded_payment_methods`, and the ones left in `available_payment_methods`. Both are absent when nothing was dropped.
* **You named the methods, and none of them can take it.** The request fails with `400`, and the message names the method and its limit.
* **No method can take it.** The request fails with `400`, and the message gives the highest limit available and the method it is on.

Each entry in `excluded_payment_methods` looks like this:

```json theme={"dark"}
{
  "payment_method": "USD_CARD",
  "available": false,
  "reason": "amount_exceeds_method_limit",
  "limit": "1000",
  "currency": "USD"
}
```

A payment link is refused only when no method can take its amount.

Some accounts also have an account maximum for a currency. It is checked first, on the price and on each currency option, and a checkout over it fails with `DEPOSIT_LIMIT_EXCEEDED`. See [Handling limit errors](#handling-limit-errors).

## What your limit is

New accounts start with these limits for a single payment:

| Payment method | Corridor | Limit per payment |
| - | - | - |
| International card, charged in USD, GBP, EUR, CAD or AUD | `USD_CARD` | USD 1,000 |
| Card, charged in NGN | `NGN_CARD` | NGN 7,000,000 |
| Bank transfer | `NGN_BANK_TRANSFER` | NGN 7,000,000 |
| Pay with OPay | `NGN_OPAY` | NGN 7,000,000 |
| Mobile money, every currency | `MOMO_GHS` … `MOMO_ZMW` | USD 5,000 equivalent |
| Crypto | `CRYPTO` | USD 5,000 equivalent |

The USD card limit is the lowest because card issuers cap single authorizations lower than other methods. If a customer needs to pay more than USD 1,000, offer them another payment method with a higher limit, or [ask us to raise yours](#request-a-limit-increase).

The card limit is in USD, whatever currency the card pays in. A checkout priced in another currency is measured in USD. For example, a GBP price is over the limit when it comes to more than USD 1,000.

Mobile money and crypto limits are held in USD and converted at live exchange rates when the payment is made, so the cap in the local currency moves with rates.

Your account may have different figures. Limits are reviewed per account, based on your business type, what you sell, the customers you serve, and your risk profile, and they can change as your account builds history with us. To see the limits that apply to you right now, open **Settings → Business → Account limits** in your dashboard.

Do not hardcode a limit in your integration. Read `limit` and `currency` on each entry in `excluded_payment_methods`, or `details.max_allowed_amount` on a `DEPOSIT_LIMIT_EXCEEDED` error. Both give the limit for that account at that moment.

## Request a limit increase

If you need a higher limit, email [support@bachs.io](mailto:support@bachs.io) with the following:

* Your Bachs account email
* Your current limit and the payment method it applies to (from **Settings → Business → Account limits**, or `details.max_allowed_amount`)
* The new limit you're requesting
* Why you need the increase
* What you're selling or the service you provide
* The type of customers you serve
* Your expected payment volume

This helps us understand your business and review your request. We'll get back to you once your request has been reviewed.

## Handling limit errors

When a checkout is over your account maximum for its currency, the API returns HTTP `400` with `DEPOSIT_LIMIT_EXCEEDED`:

```json theme={"dark"}
{
  "detail": "This 600.00 USD payment exceeds your deposit limit of 500.00 USD.",
  "error_code": "DEPOSIT_LIMIT_EXCEEDED",
  "doc_url": "https://docs.bachs.io/guides/payments/deposit-limits#request-a-limit-increase",
  "details": {
    "requested_amount": "600.00",
    "max_allowed_amount": "500.00",
    "currency": "USD"
  }
}
```

The `details` object tells you exactly what was requested and what the cap is, so you can surface a clear message to your customer, offer a payment method with a higher limit, or split the payment into smaller charges.

> [!TIP]
>
> Check `details.max_allowed_amount` and `details.currency` to show your customer the maximum they can pay in a single charge rather than a generic error.

## Connected accounts

A connected account's own limit applies when it has one. When it has none, its platform's limit applies.

## Virtual account deposits

A deposit into a [virtual account](https://docs.bachs.io/guides/virtual-accounts/overview.md) is a bank transfer the customer has already sent, so it is never rejected and never returns `DEPOSIT_LIMIT_EXCEEDED`. Instead:

* **Two limits apply:** one on a single deposit, and one on all deposits into the account in a day, counted in UTC. By default both are NGN 5,000,000. Your account may have its own figures.
* **A deposit over either limit is held for manual review.** You still receive `collection.succeeded` straight away, with nothing in it to say the deposit is held. The money reaches neither your pending nor your available balance until we release it, and no event is sent when we do.

If you expect large deposits, ask for higher limits before they arrive. Email [support@bachs.io](mailto:support@bachs.io) with the details listed under [Request a limit increase](#request-a-limit-increase), and say the limits are for virtual account deposits. If a large deposit has not reached your balance, send us its `charge_id`.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.