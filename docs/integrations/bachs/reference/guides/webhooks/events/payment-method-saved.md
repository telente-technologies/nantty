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

# payment_method.saved

> Occurs when a customer's card is saved and you can charge it.

Sent when a card is saved to a customer and is ready to charge. That happens when the customer finishes a checkout that saves their card, either a setup checkout or a payment with `save_payment_method: true`, and when they start a subscription. See [Charge a saved card](https://docs.bachs.io/guides/payments/charge-a-saved-card.md).

Like other events on an account, the account itself receives it on `event_source` `account` or `all`, and a platform receives it for the accounts it owns on `connect` or `all`. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).

```json Event theme={"dark"}
{
  "id": "evt_9c3a7e1b5d8f2a6c4e0b9d7f1a3c5e8b",
  "type": "payment_method.saved",
  "created_at": "2026-04-27T12:04:00.512000+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "payment_method_id": "pm_4f2c9a1b8e3d5a7c6b04",
    "customer": {
      "customer_id": "cust_1a2b3c4d5e6f",
      "email": "ngozi@example.com",
      "name": "Ngozi Okafor",
      "phone_number": "+2348012345678",
      "metadata": {},
      "billing_address": null,
      "created_at": "2026-04-27T12:00:00+00:00",
      "updated_at": "2026-04-27T12:04:00+00:00"
    },
    "type": "card",
    "card_brand": "visa",
    "card_last4": "4242",
    "card_exp_month": 12,
    "card_exp_year": 2034,
    "currency": "USD",
    "is_default": true,
    "created_at": "2026-04-27T12:04:00+00:00"
  }
}
```

## Event fields

**id** `string`

The event's unique identifier, prefixed `evt_`. Use it to deduplicate deliveries.

**type** `string`

Always `payment_method.saved`.

**created\_at** `string`

When the event occurred, in UTC.

**organization\_id** `string`

The account the customer belongs to.

**account** `string`

The same account id, repeated at the top level. Present only when the account has a parent. This is how a platform tells which of its accounts the event concerns.

**data.payment\_method\_id** `string`

The saved card's ID, prefixed `pm_`. Pass it as `payment_method` when you [charge the card](https://docs.bachs.io/guides/payments/charge-a-saved-card.md).

**data.customer** `object`

The customer the card belongs to, in the same shape as the [`customer.created`](https://docs.bachs.io/guides/webhooks/events/customer-created) event: `customer_id`, `email`, `name`, `phone_number`, `metadata`, `billing_address`, `created_at` and `updated_at`.

**data.type** `string`

The kind of payment method. Almost always `card`, which includes a card saved through Apple Pay or Google Pay. Handle other values, since a new kind arrives as the card processor names it.

**data.card\_brand** `string | null`

The card network, as the card processor reports it, such as `visa` or `mastercard`.

**data.card\_last4** `string | null`

The last four digits of the card number.

**data.card\_exp\_month** `integer | null`

The card's expiry month, from 1 to 12.

**data.card\_exp\_year** `integer | null`

The card's expiry year.

**data.currency** `string`

The currency the card is saved for, as an ISO 4217 code.

**data.is\_default** `boolean`

Whether this is the card a charge uses when you name no card. The first card a customer saves becomes their default.

**data.created\_at** `string | null`

When the card was saved, in UTC.

No full card number or card token is sent.

## When it fires

Once for each new saved card. Saving the same card again for the same customer does not send it a second time. It is not sent when the buyer checked out as a guest, because a guest has no customer ID you can charge later.

## What to do on receipt

Store `payment_method_id` against your own record of the customer. You can now charge the card without the customer present.

## Related

* [Charge a saved card](https://docs.bachs.io/guides/payments/charge-a-saved-card.md)
* [customer.created](https://docs.bachs.io/guides/webhooks/events/customer-created.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.