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

# Platform: your users take payments, and Bachs manages their risk

> Open an account for each user, send them through Bachs-hosted onboarding, take payments as them with direct charges and a fee for you, and give them the Express dashboard, while Bachs manages their risk.

Shopwise is a store builder. Adunni sells shoes on a Shopwise store. A customer pays her ₦20,000 by naira card, Shopwise takes a ₦600 fee, our fee is ₦400, and Adunni keeps ₦19,000. In this guide you build that flow: you open Adunni's account, send her through Bachs-hosted onboarding, take her customer's payment, give her a dashboard to see her money, and see who pays when her balance goes negative. Bachs checks Adunni and manages her risk: Bachs is responsible for her negative balances, so you never collect her ID or answer for her losses. Everything runs in sandbox, so no real money moves.

Use this guide when your users sell to their own customers, run their own business, and you do not want to be responsible for their negative balances. That is the third setup on [Choose your Connect setup](https://docs.bachs.io/connect/choose-your-integration.md).

## Before you start

* A sandbox API key (`sk_sandbox_...`) with `connected_accounts:write`, `connected_accounts:read`, `payments:write` and `transfers:read`. See [API keys and authentication](https://docs.bachs.io/authentication.md).
* A registered business on Bachs. See [Become a platform](https://docs.bachs.io/connect/become-a-platform.md).
* A webhook endpoint with `event_source` set to `connect` or `all`. Your users' payments and capabilities come from their accounts, so without it you hear nothing. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).
* Two pages on your site for the onboarding link: one to come back to, and one that makes a new link.

Every request goes to `https://sandbox-api.bachs.io`. In sandbox, capabilities switch on at once and payments are simulated.

## Steps

**1. Open an account for your user**

Create one connected account for each store. This is the call for this setup, with every field filled in:

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/accounts \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: shopwise-store-7781" \
  -d '{
    "contact_email": "adunni@adunnishoes.example",
    "display_name": "Adunni Shoes",
    "first_name": "Adunni",
    "last_name": "Bello",
    "country": "NG",
    "entity_type": "individual",
    "capabilities": { "ngn_card_payments": { "requested": true } },
    "responsibilities": {
      "losses": { "collector": "bachs" },
      "fees": { "collector": "bachs" }
    },
    "dashboard": "express"
  }'
```

```json Response theme={"dark"}
{
  "id": "acct_5Rt7YbK2nWq9MzHd",
  "name": "Adunni Shoes",
  "parent_organization_id": "acct_9FgS3hVx6CpN1kTe",
  "country": "NG",
  "entity_type": "individual",
  "capabilities": {
    "ngn_card_payments": { "status": "active", "requested": true },
    "payouts": { "status": "active", "requested": true, "international": false },
    "platform_transfers": { "status": "active", "requested": true }
  },
  "responsibilities": {
    "fees": { "collector": "bachs" },
    "losses": { "collector": "bachs" },
    "requirements": { "collector": "bachs" }
  },
  "dashboard": "express",
  "dashboard_features": {
    "view_payments": true,
    "payout_schedule": true,
    "manual_payouts": true,
    "change_payout_destination": true,
    "refunds": true
  },
  "dashboard_access": "not_invited",
  "livemode": false
}
```

The response is trimmed to the parts this guide uses. What each field is for:

| Field | Value | Why |
| - | - | - |
| `contact_email` | Adunni's own email | Bachs writes to her here, and sends her dashboard login codes here. Your own address, or one on your domain, is refused. |
| `display_name` | Her store's name | The account's name, as you see it. |
| `first_name`, `last_name` | Adunni's name | Names the representative. It is pre-filled on our page for her to confirm. |
| `country` | `NG` | Where she trades. It decides what she owes and where she can be paid. |
| `entity_type` | `individual` | She trades in her own name. Send `company` for a registered company. |
| `capabilities` | `ngn_card_payments` | Her customers pay with Nigerian cards in naira. `payouts` and `platform_transfers` come with it. |
| `responsibilities.losses.collector` | `bachs` | Bachs is responsible for her negative balances and manages her risk. If a dispute takes more than she has, you are not charged. |
| `responsibilities.fees.collector` | `bachs` | Bachs bills your user: our fee comes out of her payments, because the sales are hers. |
| `dashboard` | `express` | The Express dashboard: she logs in at connect.bachs.io to see her money, with Shopwise's name and logo. Send `full` to give her the full Bachs dashboard instead. |

`responsibilities.requirements.collector` reads `bachs`: we ask her for her details. Every `dashboard_features` switch reads `true` and cannot be turned off, because Bachs is responsible for her and she controls her own money. Save the `id` against her store. These choices are fixed for the life of the account.

**2. Send her through Bachs-hosted onboarding**

Adunni gives her details on Bachs-hosted onboarding: her business, her identity check, our terms and her bank. Make a link when she taps **Start selling** in Shopwise, and send her to `url` straight away:

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/accounts/acct_5Rt7YbK2nWq9MzHd/account-links \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
  -H "Content-Type: application/json" \
  -d '{
    "type": "onboarding",
    "refresh_url": "https://shopwise.example/payments/setup/refresh",
    "return_url": "https://shopwise.example/payments/setup/done"
  }'
```

```json Response theme={"dark"}
{
  "id": "alnk_2f9c4e71b0a35d6e8c14",
  "object": "connected_account_link",
  "account": "acct_5Rt7YbK2nWq9MzHd",
  "type": "onboarding",
  "created": "2026-12-11T10:00:00.000Z",
  "expires_at": "2026-12-11T10:05:00.000Z",
  "url": "https://connect.bachs.io/setup/c/acct_5Rt7YbK2nWq9MzHd/al_Hk3mQ9vB7xZ2tR5wLn8pYc4FsD6gJe1",
  "previous_link_superseded": false
}
```

| Field | Value | Why |
| - | - | - |
| `type` | `onboarding` | Opens the full page: everything she owes, the identity check, terms and bank. Use `update` later if she has more to give. |
| `refresh_url` | A page in Shopwise that makes a new link | A link opens once and runs out after five minutes. If she comes back late, or opens it twice, we send her here. |
| `return_url` | A page in Shopwise | Where she lands when she leaves our page, finished or not. It confirms nothing. |

Never email the link or make it ahead of time. Do not build the URL yourself.

You may send details you already hold, such as her store's address, with `fields` on `POST /v1/accounts/{account_id}`. She confirms them on our page. Only she can accept our terms and name her bank: sending those is refused.

> [!TIP]
>
> If Adunni already has a Bachs login, she can sign in on our page and reuse her identity check, business details and bank from her other account. Turn this on in **Settings → Connect**. It does not appear on a sandbox link.

**3. Know when she can take payments**

When she comes back to `return_url`, show "We are checking your details". Then wait for our events. `account.updated` arrives whenever what she owes changes; `data.outstanding` lists what is still asked for. If something is outstanding, offer a button that makes a new `update` link.

Turn on card payments in her store only when `capability.updated` says so:

```json capability.updated theme={"dark"}
{
  "type": "capability.updated",
  "account": "acct_5Rt7YbK2nWq9MzHd",
  "data": {
    "account": "acct_5Rt7YbK2nWq9MzHd",
    "capability": "ngn_card_collection",
    "status": "active",
    "requested": true
  }
}
```

> [!WARNING]
>
> For now this event names capabilities as they were called before: `ngn_card_collection` here is `ngn_card_payments`. Accept both names. An empty list of what she owes does not mean she can sell: wait for `active`.

In live mode, a way of taking payments also waits for our team to decide. Dollar cards wait longer still: our team approves the account, she gives a second ID, and our card partner approves it too. See [Capabilities](https://docs.bachs.io/connect/capabilities.md).

**4. Take her customer's payment**

The customer pays Adunni. Create a **direct charge**: the checkout **as her account**, with `X-Account-Id`. That makes it her sale: the money lands in her balance, and a refund comes out of it.

*Diagram: A customer pays a Shopwise store 20,000 naira by naira card. The Bachs fee is 400 naira, Shopwise's fee is 600 naira, and the store keeps 19,000 naira.*

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/checkout-sessions \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
  -H "X-Account-Id: acct_5Rt7YbK2nWq9MzHd" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: shopwise-order-3307" \
  -d '{
    "pricing": { "currency": "NGN", "amount": "20000.00" },
    "platform_fee": "600.00",
    "reference": "SW-3307",
    "customer": { "email": "tolu@example.com" },
    "success_url": "https://adunnishoes.shopwise.example/orders/3307/paid",
    "cancel_url": "https://adunnishoes.shopwise.example/cart"
  }'
```

```json Response theme={"dark"}
{
  "checkout_id": "chk_4e8b27d1a9c3",
  "status": "open",
  "mode": "payment",
  "amount": "20000.00",
  "currency": "NGN",
  "reference": "SW-3307",
  "checkout_url": "https://checkout.bachs.io/c/Rm6vK2xP9nTqLwB",
  "platform_fee": "600.00",
  "destination_amount": null
}
```

| Field | Value | Why |
| - | - | - |
| `X-Account-Id` | Adunni's account | Makes the sale hers. Without it the money lands in your balance. A misspelled header is not an error, so check it. |
| `pricing` | ₦20,000 | What the customer pays. |
| `platform_fee` | ₦600 | Shopwise's fee, taken from her payment and moved to you when it settles. It is an amount, never a percentage. |
| `reference` | The store's order number | Ties the payment to the order. |
| `customer.email` | The customer's email | Where the receipt goes. |
| `success_url`, `cancel_url` | Pages in her store | Where the customer lands after paying, or giving up. |

Our fee for a Nigerian card is 2%, never more than ₦2,000, so ₦400 here, taken from her payment. Every rate is on [Fees](https://docs.bachs.io/for-you/fees.md), and who pays each fee is on [Connect fees](https://docs.bachs.io/connect/fees.md). If we agreed a different rate with Adunni's account, the payment shows it in `fees.amount`.

Send the customer to `checkout_url`. When they have paid, you receive [`checkout.completed`](https://docs.bachs.io/guides/webhooks/events/checkout-completed) with `account` set to Adunni's account and `data.payment_status` set to `paid`. Your ₦600 reaches your balance when her payment settles; read it at `GET /v1/platform_fees?charge=<charge id>`.

**5. Open her Express dashboard**

Put an **Open dashboard** button in Shopwise. When Adunni taps it, make a login link and send her to it:

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/accounts/acct_5Rt7YbK2nWq9MzHd/login_links \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..."
```

```json Response theme={"dark"}
{
  "url": "https://connect.bachs.io/login/ll_7Tq3nV8wK2xR5mZ9",
  "expires_at": "2026-12-11T11:05:00Z"
}
```

The link works once and lasts five minutes, so make it on the tap. We email her a six-digit code, and she stays logged in for up to 12 hours. She sees her balance, payments and payouts, and can change her payout timing, her bank and refund her own payments. It works only once she has finished onboarding.

With `dashboard: "full"` there is no login link: we email her an invite to app.bachs.io when her account goes live. See [Give your users a dashboard](https://docs.bachs.io/connect/seller-dashboard.md).

**6. When money goes back**

A refund or lost dispute on Adunni's sale comes out of **her** balance, because the customer paid her. Shopwise keeps its ₦600, and our fee is not returned.

If a lost dispute takes more than she has, her balance goes below zero and her next sales fill it. You are not charged, because Bachs is responsible for her negative balances. While she is below zero, she cannot be paid out or send transfers.

You can take back only money you sent her yourself, with a transfer sent with `X-Account-Id` and `destination: "self"`. Taking more is refused with `TRANSFER_BEYOND_WHAT_WAS_SENT`: the rest is her own money. See [Refunds and disputes](https://docs.bachs.io/connect/refunds-and-disputes.md).

We do not email her about a dispute on her sale. You receive `dispute.created`, `dispute.updated`, `dispute.won` and `dispute.lost` on an endpoint with `event_source` `connect` or `all`.

**7. Go live**

The calls do not change. Point them at `https://api.bachs.io` with an `sk_live_` key, and check these first:

* Your business is approved in live mode. See [Take Connect live](https://docs.bachs.io/connect/go-live.md).
* Your store screens handle `restricted` and `pending`. In live mode, her capabilities wait for her details, our checks and our team.
* Your refresh page makes a new link and redirects, and your return page waits for events instead of trusting the redirect.
* Your live webhook endpoint has `event_source` set to `connect` or `all`, and you have checked its signature on a live delivery.

## Build it with an AI assistant

Give this prompt to a coding assistant that can work with your app's code.

```text Prompt theme={"dark"}
Add Bachs Connect so each store on our platform takes its own payments and
Bachs manages their risk. Inspect our onboarding, orders, database and
webhook code. Ask for missing decisions.

Connect is not in the SDK yet. Use the documented API calls; never invent
SDK methods.

Read:
https://docs.bachs.io/connect/guides/platform-bachs-manages-risk.md
https://docs.bachs.io/connect/reference/fields.md
https://docs.bachs.io/connect/reference/money.md
https://docs.bachs.io/guides/webhooks/overview.md

Use https://sandbox-api.bachs.io with BACHS_API_KEY on the server.

Create each account with the payment capability it needs,
responsibilities.losses.collector bachs, fees.collector bachs and dashboard
express. Make an onboarding account link when the user taps the button and
redirect at once; the refresh_url handler makes a new link. Unlock payments
only on capability.updated with status active, accepting old capability
names. Create checkouts with X-Account-Id and platform_fee. Make a login
link when the user taps Open dashboard. Send an Idempotency-Key on every
write and verify webhook signatures on the raw body.
```

## Next steps

* [Onboarding](https://docs.bachs.io/connect/onboarding.md)
* [Give your users a dashboard](https://docs.bachs.io/connect/seller-dashboard.md)
* [Fees](https://docs.bachs.io/connect/fees.md)
* [Account fields](https://docs.bachs.io/connect/reference/fields.md) and [Money fields](https://docs.bachs.io/connect/reference/money.md)
* [Take Connect live](https://docs.bachs.io/connect/go-live.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.