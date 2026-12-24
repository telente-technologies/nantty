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

# Pay your sellers: build a marketplace on Connect

> Open an account for each seller, take the customer's payment yourself, keep your commission and pay the seller the rest, from first call to going live.

Ojà is a marketplace for Lagos traders. A customer pays Ojà ₦10,000 for a bolt of fabric, Ojà keeps a ₦1,000 commission, and the trader who sold it gets ₦9,000 in their bank. In this guide you build that flow: you open an account for a trader, let them add their bank, take the customer's payment, watch the trader's share arrive and get paid out, and handle a refund. Everything runs in sandbox, so no real money moves.

Use this guide when customers see your name on the order, you decide what each seller gets, and you answer for refunds and disputes. That is the first setup on [Choose your Connect setup](https://docs.bachs.io/connect/choose-your-integration.md).

## Before you start

* A sandbox API key (`sk_sandbox_...`) with `connected_accounts:write`, `payments:write`, `balance:write` and `transfers:write`. See [API keys and authentication](https://docs.bachs.io/authentication.md).
* A registered business on Bachs. Any registered business can use Connect, with nothing to apply for. See [Become a platform](https://docs.bachs.io/connect/become-a-platform.md).
* A webhook endpoint with `event_source` set to `connect` or `all`. Without it you hear nothing about your traders' accounts. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).

Every request goes to `https://sandbox-api.bachs.io`. In sandbox, capabilities switch on at once and payments are simulated.

## Steps

**1. Open an account for the trader**

Create one connected account for each trader. This is the call for this setup, with every field filled in:

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/accounts \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: oja-seller-2231" \
  -d '{
    "contact_email": "bisi@example.com",
    "display_name": "Bisi Fabrics",
    "first_name": "Bisi",
    "last_name": "Adeyemi",
    "country": "NG",
    "entity_type": "individual",
    "capabilities": { "payouts": { "requested": true } },
    "responsibilities": { "losses": { "collector": "platform" } },
    "dashboard": "none"
  }'
```

```json Response theme={"dark"}
{
  "id": "acct_3Wq8ZfT1yHnJ5sVe",
  "name": "Bisi Fabrics",
  "parent_organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "country": "NG",
  "entity_type": "individual",
  "capabilities": {
    "payouts": { "status": "active", "requested": true, "international": false },
    "platform_transfers": { "status": "active", "requested": true }
  },
  "responsibilities": {
    "fees": { "collector": "bachs" },
    "losses": { "collector": "platform" },
    "requirements": { "collector": "platform" }
  },
  "dashboard": "none",
  "is_active": true,
  "livemode": false
}
```

The response is trimmed to the parts this guide uses. What each field is for:

| Field | Value | Why |
| - | - | - |
| `contact_email` | The trader's own email | Bachs writes to the trader here. Your own address, or one on your domain, is refused. |
| `display_name` | The trader's shop name | The account's name, as you see it in Bachs. |
| `first_name`, `last_name` | The trader's name | Names the person behind the account. |
| `country` | `NG` | Where the trader is. It decides the banks they can be paid to. |
| `entity_type` | `individual` | A trader selling on their own. Send `company` for a registered business. |
| `capabilities` | `payouts` only | The trader only receives money from you and pays it out. Asking for nothing else means they owe no details. |
| `responsibilities.losses.collector` | `platform` | You are responsible for this account's negative balances, because the money in it is yours. It is the only value an account like this accepts. |
| `dashboard` | `none` | The trader sees their earnings in Ojà, not in a Bachs dashboard. |

Leave out `responsibilities.fees.collector`. It decides who pays our fees on the account: the processing fee on payments it takes itself, and its payout fees. This account takes no payments, so it only decides who pays the ₦50 on each payout. Left out, it reads `bachs`, and the trader's balance pays it.

Save the `id` against the trader in your database. Every later step uses it.

`platform_transfers` came with `payouts`: it is what lets the account receive the trader's share. In live mode both go on at once too, because you answer for this account.

**2. Let the trader add their bank**

The trader says where they are paid on one Bachs page. Make a `payout_destination` link when they tap **Add your bank** in Ojà, and send them to `url` straight away:

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/accounts/acct_3Wq8ZfT1yHnJ5sVe/account-links \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
  -H "Content-Type: application/json" \
  -d '{
    "type": "payout_destination",
    "refresh_url": "https://oja.example/sellers/bank/refresh",
    "return_url": "https://oja.example/sellers/bank/done"
  }'
```

```json Response theme={"dark"}
{
  "id": "alnk_5e2c7b09a134f6c1d820",
  "object": "connected_account_link",
  "account": "acct_3Wq8ZfT1yHnJ5sVe",
  "type": "payout_destination",
  "created": "2026-12-11T09:20:00.000Z",
  "expires_at": "2026-12-11T09:25:00.000Z",
  "url": "https://connect.bachs.io/setup/c/acct_3Wq8ZfT1yHnJ5sVe/al_p1n8QvZ7kD3xR2yL5mHtNqF9jAbW4es",
  "previous_link_superseded": false
}
```

| Field | Value | Why |
| - | - | - |
| `type` | `payout_destination` | Opens one page, to add a bank account. An `onboarding` link is refused for this account, because it owes us no form. |
| `refresh_url` | A page in Ojà that makes a new link | A link opens once and runs out after a few minutes. If the trader comes back late, we send them here. |
| `return_url` | A page in Ojà | Where the trader lands when they leave our page, finished or not. |

The trader adds a Nigerian bank account and it is approved when they save it. You receive [`payout_destination.approved`](https://docs.bachs.io/guides/webhooks/events/payout-destination-approved): that, not the return to `return_url`, is your sign the bank is in.

> [!NOTE]
>
> Because you are responsible for this account and it has no dashboard, you may also send the bank yourself through the API, if you already hold the trader's details. See [Payouts](https://docs.bachs.io/connect/payouts.md#who-chooses-the-bank).

**3. Take the customer's payment**

The customer pays Ojà, and the checkout names the trader as the seller. This is a destination charge: the sale is yours, and the trader's share moves to them when the payment settles.

*Diagram: A customer pays Ojà 10,000 naira. The seller gets 9,000 naira. Ojà's commission is 1,000 naira, and the Bachs fee of 150 naira comes out of it, so Ojà keeps 850 naira.*

Our processing fee comes out of your commission, because the sale is yours. If the customer pays the ₦10,000 by naira bank transfer at checkout, our fee is ₦150: 1.5%, never more than ₦2,000. By Nigerian card it is ₦200: 2%, never more than ₦2,000. Every rate is on [Fees](https://docs.bachs.io/for-you/fees.md). If we agreed a different rate with you, the payment shows it in `fees.amount`.

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/checkout-sessions \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: oja-order-1042" \
  -d '{
    "pricing": { "currency": "NGN", "amount": "10000.00" },
    "transfer_data": {
      "destination": "acct_3Wq8ZfT1yHnJ5sVe",
      "amount": "9000.00"
    },
    "reference": "ORDER-1042",
    "customer": { "email": "ngozi@example.com" },
    "success_url": "https://oja.example/orders/1042/paid",
    "cancel_url": "https://oja.example/orders/1042"
  }'
```

```json Response theme={"dark"}
{
  "checkout_id": "chk_c48e2a917d3f",
  "status": "open",
  "mode": "payment",
  "amount": "10000.00",
  "currency": "NGN",
  "reference": "ORDER-1042",
  "checkout_url": "https://checkout.bachs.io/c/Fq7mZv2XpN9kRtB",
  "platform_fee": null,
  "destination_amount": "9000.00"
}
```

| Field | Value | Why |
| - | - | - |
| `pricing` | ₦10,000 | What the customer pays. |
| `transfer_data.destination` | The trader's account | Names the seller. It is what makes this a destination charge. |
| `transfer_data.amount` | ₦9,000 | What the trader gets. Ojà keeps the rest, and our fee comes out of that. |
| `reference` | Ojà's order number | Ties the payment to your order. |
| `customer.email` | The customer's email | Where their receipt goes. |
| `success_url`, `cancel_url` | Pages in Ojà | Where the customer lands after paying, or after giving up. |

Send the customer to `checkout_url`. When they have paid, you receive [`checkout.completed`](https://docs.bachs.io/guides/webhooks/events/checkout-completed) with `data.payment_status` set to `paid`. Save `data.charge.id`: you need it for a refund.

> [!TIP]
>
> To state your commission instead of the trader's share, send `platform_fee: "1000.00"` in place of `transfer_data.amount`. The trader gets the same ₦9,000. See [Money fields](https://docs.bachs.io/connect/reference/money.md#platform-fee).

> [!WARNING]
>
> Do not send `X-Account-Id` on this call. The header makes the sale the trader's, and a request with both is refused with `CONTRADICTORY_CHARGE_TYPE`.

**4. The trader's money arrives and is paid out**

When the payment settles, Bachs moves the trader's ₦9,000 to their balance. You do nothing for this. Naira payments settle at once. You receive [`transfer.created`](https://docs.bachs.io/guides/webhooks/events/transfer-created), with `kind` set to `payout` and `source_charge_id` pointing at the customer's payment. Show the trader their earnings from it.

> [!WARNING]
>
> Do not send a transfer of your own for the same sale. The share has already moved, and a second transfer pays the trader twice.

To pay the trader out every day without a call per sale, set a payout schedule on their account. Send `X-Account-Id` to act as the trader:

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/balance_settings \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
  -H "X-Account-Id: acct_3Wq8ZfT1yHnJ5sVe" \
  -H "Content-Type: application/json" \
  -d '{
    "schedule_by_currency": {
      "NGN": { "interval": "daily", "anchor_hour_utc": 16 }
    }
  }'
```

```json Response theme={"dark"}
{
  "schedule_by_currency": {
    "NGN": {
      "currency": "NGN",
      "payout_currency": "NGN",
      "interval": "daily",
      "anchor_hour_utc": 16,
      "minimum_amount": null,
      "next_run_at": "2026-12-11T16:00:00Z",
      "last_run_at": null,
      "last_withdrawal_id": null,
      "disabled_reason": null
    }
  },
  "low_balance_alert_by_currency": {}
}
```

| Field | Value | Why |
| - | - | - |
| `X-Account-Id` | The trader's account | The schedule is set on the trader's balance, not yours. |
| `interval` | `daily` | One payout a day of everything that settled. `instant` pays out as each share lands. |
| `anchor_hour_utc` | `16` | 5pm in Lagos. |

The payout goes to the bank the trader added in step 2. A naira payout to a Nigerian bank costs ₦50. A scheduled payout takes the fee out of what it sends, so the trader's ₦9,000 share sends ₦8,950 to the bank. You receive [`payout.paid`](https://docs.bachs.io/guides/webhooks/events/payout-paid) when the money reaches the bank. If it fails, you receive [`payout.failed`](https://docs.bachs.io/guides/webhooks/events/payout-failed) and the money goes back to the trader's balance. A trader who only receives money from you is not held for a first-payout review.

To pay out on your own timing instead, create a payout as the trader. See [Payouts](https://docs.bachs.io/connect/reference/money.md#payouts).

**5. Handle a refund**

The customer paid Ojà, so a refund comes out of **Ojà's** balance, all ₦10,000. The trader's ₦9,000 stays with the trader, and neither your commission nor our fee is returned.

To get the trader's share back first, act as the trader and send it to yourself. This works only while the money is still in their balance; once it is paid out, it is theirs.

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/transfers \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
  -H "X-Account-Id: acct_3Wq8ZfT1yHnJ5sVe" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: oja-order-1042-takeback" \
  -d '{
    "destination": "self",
    "amount": "9000.00",
    "currency": "NGN",
    "description": "Refund of ORDER-1042"
  }'
```

```json Response theme={"dark"}
{
  "id": "tr_4d7b21c9e8a05f3a6612",
  "source": "acct_3Wq8ZfT1yHnJ5sVe",
  "destination": "acct_7KpQ2mNv4XbR9dLc",
  "amount": "9000.00",
  "currency": "NGN",
  "status": "paid",
  "kind": "manual"
}
```

Then refund the customer, as Ojà, with the charge id from step 3:

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/refunds \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
  -H "Content-Type: application/json" \
  -d '{
    "charge_id": "ch_2f8a71c4e05b",
    "reference": "REFUND-1042",
    "reason": "Fabric arrived damaged"
  }'
```

```json Response theme={"dark"}
{
  "refund_id": "rfnd_4b9c2e7a1d35a0f81c62",
  "charge_id": "ch_2f8a71c4e05b",
  "reference": "REFUND-1042",
  "status": "processing",
  "requested_amount": "10000.00",
  "refunded_amount": null,
  "reason": "Fabric arrived damaged"
}
```

If Ojà's balance cannot cover the refund, it is refused with `Insufficient balance to refund` and nothing moves. A dispute works the same way: it comes out of Ojà's balance, and Ojà answers it. See [Refunds and disputes](https://docs.bachs.io/connect/refunds-and-disputes.md).

**6. Go live**

The calls do not change. Point them at `https://api.bachs.io` with an `sk_live_` key, and check these first:

* Your business is approved in live mode. See [Take Connect live](https://docs.bachs.io/connect/go-live.md).
* Your own account can take each way of paying you offer, such as naira cards. The sale is yours, so the check is on you, not on the trader. See [Capabilities](https://docs.bachs.io/connect/capabilities.md).
* Your live webhook endpoint has `event_source` set to `connect` or `all`, and you have checked its signature against a live delivery.
* Every account, transfer and payout call sends an `Idempotency-Key`, and a `5xx` is checked before it is retried.
* Your team knows refunds and disputes come out of Ojà's balance.

A trader's `payouts` goes on at once in live mode too. They owe nothing, because the money in their account is yours.

## Build it with an AI assistant

Give this prompt to a coding assistant that can work with your app's code. It builds the flow on this page into your own app. For prompts that need nothing from Connect, see [Build with AI](https://docs.bachs.io/build/ai/prompts.md).

```text Prompt theme={"dark"}
Add a marketplace payment flow with Bachs Connect. Our platform takes the
customer's payment, keeps a commission, and pays each seller the rest.
Inspect our onboarding, orders, authentication, database and payment code.
Ask for missing currency, commission or seller-onboarding decisions.

Connect is not in the SDK yet. Use the documented API calls; never invent
SDK methods. A Node.js server can use the SDK's webhooks.constructEvent for
signature verification.

Read:
https://docs.bachs.io/connect/guides/marketplace.md
https://docs.bachs.io/connect/reference/money.md
https://docs.bachs.io/connect/payouts.md
https://docs.bachs.io/connect/refunds-and-disputes.md
https://docs.bachs.io/guides/webhooks/overview.md
https://docs.bachs.io/guides/idempotency.md

Use https://sandbox-api.bachs.io with BACHS_API_KEY on the server.

For each seller, create a connected account with capabilities payouts only,
responsibilities.losses.collector platform and dashboard none, and save its
id. Let the seller add their bank with a payout_destination account link,
made when they tap the button and opened straight away. Create the checkout
as our platform with transfer_data.destination and transfer_data.amount,
chosen on the server from our order. Never send X-Account-Id on it.

Verify X-Bachs-Signature-V2 on the raw body. Confirm payment from verified
checkout.completed events, matched to the order, amount and currency.
Deduplicate events durably and return 5xx on processing failure. Record the
seller's earnings from transfer.created; never send a second transfer for
the same sale. Set a daily payout schedule on each seller's NGN balance and
track payout.paid and payout.failed.

On a refund, take the seller's share back with a transfer to self as the
seller while it is still in their balance, then refund the charge as our
platform. Send an Idempotency-Key on every write.

Test a paid sale, duplicate events, a refund, and a failed payout. Report
which tests used mocks and which ran in sandbox.
```

## Next steps

* [Money fields](https://docs.bachs.io/connect/reference/money.md), for both ways of stating the split and splitting one order between several sellers
* [Payouts](https://docs.bachs.io/connect/payouts.md), for payouts on your own timing and changing a trader's bank
* [Refunds and disputes](https://docs.bachs.io/connect/refunds-and-disputes.md)
* [Take Connect live](https://docs.bachs.io/connect/go-live.md)
* [Setups, field by field](https://docs.bachs.io/connect/reference/setups.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.