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

# Platform: your users take payments, and you manage their risk

> Open an account for each user, collect their details in your own product, take payments as them with direct charges and a fee for you, and pay their negative balances, from first call to going live.

Ledger is software that small businesses use to run payroll and send invoices. Chioma runs Mama Put Kitchen, a Lagos caterer, on Ledger. A client pays her ₦50,000 by bank transfer for an event. The money is Chioma's, Ledger takes a ₦1,000 fee, and Ledger pays our fee so Chioma keeps ₦49,000. In this guide you build that flow: you open Chioma's account, run your own onboarding through the API in Ledger's screens, get her through the identity check, take her client's payment with a direct charge, and see what happens when her balance goes negative. Everything runs in sandbox, so no real money moves.

Use this guide when your users sell to their own customers, you want to control their money, and you are responsible for their negative balances: when a refund or lost dispute takes more than a user has, you pay the difference. That is the second setup on [Choose your Connect setup](https://docs.bachs.io/connect/choose-your-integration.md).

## Before you start

* A sandbox API key (`sk_sandbox_...`) with `connected_accounts:write`, `connected_accounts:read`, `payments:write` and `transfers:read`. See [API keys and authentication](https://docs.bachs.io/authentication.md).
* A registered business on Bachs. See [Become a platform](https://docs.bachs.io/connect/become-a-platform.md).
* A webhook endpoint with `event_source` set to `connect` or `all`. Your users' payments and capabilities come from their accounts, so without it you hear nothing. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).
* Money in your own NGN balance. You pay our fee on your users' payments from it.

Every request goes to `https://sandbox-api.bachs.io`. In sandbox, capabilities switch on at once and payments are simulated, but the account still owes the same details as in live mode, so you can build your screens.

## Steps

**1. Open an account for your user**

Create one connected account for each business. This is the call for this setup, with every field filled in:

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/accounts \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: ledger-business-5512" \
  -d '{
    "contact_email": "chioma@mamaputkitchen.example",
    "display_name": "Mama Put Kitchen",
    "first_name": "Chioma",
    "last_name": "Eze",
    "country": "NG",
    "entity_type": "individual",
    "capabilities": { "ngn_bank_transfer_payments": { "requested": true } },
    "responsibilities": {
      "losses": { "collector": "platform" },
      "fees": { "collector": "platform" }
    },
    "dashboard": "none"
  }'
```

```json Response theme={"dark"}
{
  "id": "acct_8Hn2VqR5tLw3XcPe",
  "name": "Mama Put Kitchen",
  "parent_organization_id": "acct_2LdG9kWm7QsT4vNb",
  "country": "NG",
  "entity_type": "individual",
  "capabilities": {
    "ngn_bank_transfer_payments": { "status": "active", "requested": true },
    "payouts": { "status": "active", "requested": true, "international": false },
    "platform_transfers": { "status": "active", "requested": true }
  },
  "responsibilities": {
    "fees": { "collector": "platform" },
    "losses": { "collector": "platform" },
    "requirements": { "collector": "platform" }
  },
  "dashboard": "none",
  "livemode": false
}
```

The response is trimmed to the parts this guide uses. What each field is for:

| Field | Value | Why |
| - | - | - |
| `contact_email` | Chioma's own email | Bachs writes to her here. Your own address, or one on your domain, is refused. |
| `display_name` | Her business name | The account's name, as you see it. |
| `first_name`, `last_name` | Chioma's name | Names the representative, the person who acts for the business. |
| `country` | `NG` | Where she trades. It decides what she owes and where she can be paid. |
| `entity_type` | `individual` | She trades in her own name. Send `company` for a registered company, which owes its company details too. |
| `capabilities` | `ngn_bank_transfer_payments` | Her clients pay her by bank transfer in naira. `payouts` and `platform_transfers` come with it. |
| `responsibilities.losses.collector` | `platform` | You are responsible for her negative balances, and you manage her risk. If a dispute takes more than she has, you pay the rest. |
| `responsibilities.fees.collector` | `platform` | Bachs bills your platform: you pay our fee on her payments, from your balance. Because you are responsible for her, it is the only value accepted. |
| `dashboard` | `none` | She sees everything in Ledger. Because she never logs in to Bachs, you collect her details. |

`responsibilities.requirements.collector` reads `platform`: you ask her for her details. Save the `id` against her business in your database. These choices are fixed for the life of the account.

In live mode the three capabilities read `restricted` until her details are in and checked, and our team has decided.

**2. Read what she owes**

Build your form from the account's `requirements`, not from a fixed list. What is owed can change, and a new field arrives here before it arrives in your code.

```bash cURL theme={"dark"}
curl https://sandbox-api.bachs.io/v1/accounts/acct_8Hn2VqR5tLw3XcPe \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..."
```

```json Response theme={"dark"}
{
  "id": "acct_8Hn2VqR5tLw3XcPe",
  "requirements": {
    "currently_due": [
      "business_profile.url",
      "business_profile.product_description",
      "business_profile.product_category",
      "tos_acceptance.date",
      "persons.per_7c21e5a0.dob",
      "persons.per_7c21e5a0.address.line1",
      "persons.per_7c21e5a0.address.city",
      "persons.per_7c21e5a0.address.state",
      "persons.per_7c21e5a0.bvn",
      "persons.per_7c21e5a0.nin",
      "persons.per_7c21e5a0.identity_check"
    ],
    "eventually_due": ["persons.per_7c21e5a0.proof_of_address"],
    "past_due": [],
    "pending_verification": [],
    "errors": [],
    "current_deadline": null,
    "entries": [
      {
        "field": "persons.per_7c21e5a0.bvn",
        "status": "currently_due",
        "restricts_capabilities": ["ngn_bank_transfer_payments", "payouts"],
        "errors": [],
        "resolution": "api",
        "deadline": null
      }
    ]
  }
}
```

`entries` has one row for each field; only one is shown. `per_7c21e5a0` is Chioma, made from the name you sent. Label each input with `restricts_capabilities`, so she sees what it unlocks. Every field key is on [Account fields](https://docs.bachs.io/connect/reference/fields.md#what-an-account-owes).

**3. Send what she gives you**

Save as she fills in your form. A field you leave out is not touched.

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/accounts/acct_8Hn2VqR5tLw3XcPe \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
  -H "Content-Type: application/json" \
  -d '{
    "fields": {
      "business_profile": {
        "url": "https://instagram.com/mamaputkitchen",
        "product_description": "Catering for weddings and office events in Lagos",
        "product_category": "catering_and_small_chops"
      },
      "tos_acceptance": { "date": "2026-12-11T10:02:00Z", "ip": "102.89.34.17" },
      "persons": [
        {
          "id": "per_7c21e5a0",
          "dob": "1988-03-02",
          "address": { "line1": "14 Bode Thomas Street", "city": "Surulere", "state": "Lagos" },
          "bvn": "22222222222"
        }
      ],
      "payout_destination": {
        "type": "bank_account",
        "currency": "NGN",
        "account_number": "0123456789",
        "account_name": "Chioma Eze",
        "bank_code": "058"
      }
    }
  }'
```

```json Response theme={"dark"}
{
  "id": "acct_8Hn2VqR5tLw3XcPe",
  "requirements": {
    "currently_due": ["persons.per_7c21e5a0.nin", "persons.per_7c21e5a0.identity_check"],
    "eventually_due": ["persons.per_7c21e5a0.proof_of_address"],
    "past_due": [],
    "pending_verification": ["persons.per_7c21e5a0.bvn"],
    "errors": []
  }
}
```

| Field | Value | Why |
| - | - | - |
| `business_profile` | Her social page, what she sells, its category | We check what a business sells before it takes payments. |
| `tos_acceptance` | When and from where she accepted, in your form | You may accept our terms for her, because you collect. Both `date` and `ip` are required, or we cannot show she agreed. |
| `persons[].id` | `per_7c21e5a0` | Names Chioma, so the details join her and do not make a new person. |
| `persons[].bvn` | Her BVN | A Nigerian representative's BVN is checked against her name. It is never sent back. |
| `payout_destination` | Her own bank account | Where she is paid. It is not on the list of what she owes, but a payout needs it. You may send it because you are responsible for her and she never logs in. |

A key we do not know is refused with `400 INVALID_REQUIREMENT_FIELD`, one entry per key. A detail that fails its check, such as a BVN whose name does not match, comes back in `requirements.errors` with a `reason` you can show her, and is due again.

**4. Get her through the identity check**

Only Chioma can take her own selfie, so she does the identity check on a Bachs page, on her phone, and types her NIN there. Get her link:

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/accounts/acct_8Hn2VqR5tLw3XcPe/persons/per_7c21e5a0/identity_link \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..."
```

```json Response theme={"dark"}
{
  "person_id": "per_7c21e5a0",
  "link": "https://connect.bachs.io/verify/p_Lq8rT2wZ5nKc"
}
```

Show it in Ledger, or send it to her by email or message: unlike an onboarding link, it lets only this one person do only her own check. The link stays the same until she is verified. To have us email it, call [`.../identity_link/email`](https://docs.bachs.io/api-reference/identity-checks/email-a-person-their-identity-link); to replace it, call [`.../identity_link/rotate`](https://docs.bachs.io/api-reference/identity-checks/replace-a-persons-identity-link).

For a company, every owner with 5% or more of the business does the same, each with their own link. Add them with `POST /v1/accounts/{account_id}/persons`.

**5. Know when she can take payments**

You receive `account.updated` whenever what she owes changes, and `capability.updated` when a capability changes status. Re-read the account on each `account.updated`, and show the first screen that matches:

| When | Ledger shows |
| - | - |
| `requirements.errors` is not empty | "Fix these", one row per error with its `reason`. |
| `currently_due` or `past_due` is not empty | "Give these", one input per field. Show `current_deadline` when it is set. |
| Only `pending_verification` is left | "We are checking your details", with no inputs. |
| Everything is empty | "Submitted". Not yet "start selling". |

Turn on payments in Ledger only when `capability.updated` says so:

```json capability.updated theme={"dark"}
{
  "type": "capability.updated",
  "account": "acct_8Hn2VqR5tLw3XcPe",
  "data": {
    "account": "acct_8Hn2VqR5tLw3XcPe",
    "capability": "bank_transfer",
    "status": "active",
    "requested": true
  }
}
```

> [!WARNING]
>
> For now this event names capabilities as they were called before: `bank_transfer` here is `ngn_bank_transfer_payments`. Accept both names. See [Account fields](https://docs.bachs.io/connect/reference/fields.md#capabilities).

Our team sometimes asks a question that is not a requirement, such as what a client bought. Read them at [`GET /v1/accounts/{account_id}/rfis`](https://docs.bachs.io/api-reference/requests-for-information/list-requests-for-information) when you read the account. Nothing is held while one is open. See [Requests for information](https://docs.bachs.io/connect/reference/fields.md#requests-for-information).

**6. Take her client's payment**

The client pays Chioma, not Ledger. Create a **direct charge**: the checkout **as her account**, with `X-Account-Id`. That makes it her sale: the money lands in her balance, and a refund comes out of it.

*Diagram: A customer pays the caterer 50,000 naira by bank transfer. The caterer keeps 49,000 naira and Ledger's fee is 1,000 naira. Ledger pays the 750 naira Bachs fee from its own balance, so Ledger nets 250 naira.*

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/checkout-sessions \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
  -H "X-Account-Id: acct_8Hn2VqR5tLw3XcPe" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: ledger-invoice-0091" \
  -d '{
    "pricing": { "currency": "NGN", "amount": "50000.00" },
    "platform_fee": "1000.00",
    "reference": "INV-0091",
    "customer": { "email": "events@adeolaoffices.example" },
    "success_url": "https://ledger.example/invoices/0091/paid",
    "cancel_url": "https://ledger.example/invoices/0091"
  }'
```

```json Response theme={"dark"}
{
  "checkout_id": "chk_7a3d19e2c4b8",
  "status": "open",
  "mode": "payment",
  "amount": "50000.00",
  "currency": "NGN",
  "reference": "INV-0091",
  "checkout_url": "https://checkout.bachs.io/c/Wp4nT8cX2mLqRvA",
  "platform_fee": "1000.00",
  "destination_amount": null
}
```

| Field | Value | Why |
| - | - | - |
| `X-Account-Id` | Chioma's account | Makes the sale hers. Without it the money lands in your balance. A misspelled header is not an error, so check it. |
| `pricing` | ₦50,000 | What the client pays. |
| `platform_fee` | ₦1,000 | Ledger's fee, taken from her payment and moved to you when it settles. It is an amount, never a percentage. |
| `reference` | Ledger's invoice number | Ties the payment to the invoice. |
| `customer.email` | The client's email | Where the receipt goes. |
| `success_url`, `cancel_url` | Pages in Ledger | Where the client lands after paying, or giving up. |

Our fee for a naira bank transfer at checkout is 1.5%, never more than ₦2,000 a payment: ₦750 here. Because `fees.collector` is `platform`, it comes out of **your** balance when the payment settles, not out of Chioma's ₦50,000. If your balance cannot pay it, it comes out of her payment instead, without a warning. Keep your balance funded.

Send the client to `checkout_url`. When they have paid, you receive [`checkout.completed`](https://docs.bachs.io/guides/webhooks/events/checkout-completed) with `account` set to Chioma's account and `data.payment_status` set to `paid`.

**7. Check who paid our fee**

Read your fee and the payment once it settles. Naira bank transfers settle at once.

```bash cURL theme={"dark"}
curl "https://sandbox-api.bachs.io/v1/platform_fees?charge=ch_5c9e21a7d40f" \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..."
```

```json Response theme={"dark"}
{
  "items": [
    {
      "id": "pf_3e7a90c1d25b4f86a1c0",
      "charge": "ch_5c9e21a7d40f",
      "collected_from": "acct_8Hn2VqR5tLw3XcPe",
      "earned_by": "acct_2LdG9kWm7QsT4vNb",
      "amount": "1000.00",
      "currency": "NGN",
      "amount_refunded": "0.00",
      "refunded": false
    }
  ]
}
```

On the payment itself, `fee_paid_by` reads `platform` when your balance paid our fee, and `merchant` when it came out of Chioma's payment because your balance was short. It is `null` until the payment settles.

**8. When her balance goes negative**

A client disputes a payment and wins, and the dispute takes more than Chioma has, so her balance goes negative. Say she holds ₦5,000 and loses a ₦20,000 dispute. At that moment we move the missing ₦15,000 from Ledger's balance to hers, and you receive:

```json transfer.created theme={"dark"}
{
  "type": "transfer.created",
  "account": "acct_8Hn2VqR5tLw3XcPe",
  "data": {
    "transfer_id": "tr_9b4e2d7c1a06f5e83b21",
    "source": "acct_2LdG9kWm7QsT4vNb",
    "destination": "acct_8Hn2VqR5tLw3XcPe",
    "amount": "15000.00",
    "currency": "NGN",
    "kind": "negative_balance"
  }
}
```

You are charged once, however many times the dispute reaches us, and even if it takes your own balance below zero. If the loss is undone, the money comes back to you the same way. We do not repay you from Chioma's later sales: you control her money, so you can take it back yourself with a transfer sent with `X-Account-Id` and `destination: "self"`. See [Who is responsible for negative balances](https://docs.bachs.io/connect/responsibilities.md).

**9. Go live**

The calls do not change. Point them at `https://api.bachs.io` with an `sk_live_` key, and check these first:

* Your business is approved in live mode. See [Take Connect live](https://docs.bachs.io/connect/go-live.md).
* Your screens handle `restricted` and `pending`. In live mode, Chioma's capabilities wait for her details, our checks and our team.
* Your form is built from `requirements.entries`, so a new field shows up without a release.
* Your NGN balance can pay our fee on your users' payments, and a dispute your users cannot cover.
* Your live webhook endpoint has `event_source` set to `connect` or `all`, and you have checked its signature on a live delivery.

## Build it with an AI assistant

Give this prompt to a coding assistant that can work with your app's code.

```text Prompt theme={"dark"}
Add Bachs Connect so each business on our platform takes its own payments,
and our platform manages their risk. Inspect our onboarding, invoices,
database and webhook code. Ask for missing decisions.

Connect is not in the SDK yet. Use the documented API calls; never invent
SDK methods.

Read:
https://docs.bachs.io/connect/guides/platform-you-manage-risk.md
https://docs.bachs.io/connect/reference/fields.md
https://docs.bachs.io/connect/reference/money.md
https://docs.bachs.io/guides/webhooks/overview.md

Use https://sandbox-api.bachs.io with BACHS_API_KEY on the server.

Create each account with the payment capability it needs,
responsibilities.losses.collector platform, fees.collector platform and
dashboard none. Build the details form from requirements.entries and send
answers in fields, including tos_acceptance date and ip. Show each person
their identity_link. Re-read the account on account.updated; unlock
payments only on capability.updated with status active, accepting old
capability names. Create checkouts with X-Account-Id and platform_fee.
Record transfer.created events with kind negative_balance as losses we
covered. Send an Idempotency-Key on every write and verify webhook
signatures on the raw body.
```

## Next steps

* [Who is responsible for negative balances](https://docs.bachs.io/connect/responsibilities.md)
* [Fees](https://docs.bachs.io/connect/fees.md)
* [Account fields](https://docs.bachs.io/connect/reference/fields.md) and [Money fields](https://docs.bachs.io/connect/reference/money.md)
* [Take Connect live](https://docs.bachs.io/connect/go-live.md)
* [Setups, field by field](https://docs.bachs.io/connect/reference/setups.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.