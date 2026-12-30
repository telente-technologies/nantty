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

# Issue a refund

> Refund a payment in full or in part, see which payments can be refunded and how many times, which balance pays, and when the money reaches the customer.

In this guide you'll issue a refund against a payment you already collected, then track it to completion. You can refund the full amount or part of it.

A refund returns money to the customer. You request it in the currency your payment settled in, and the customer is paid back in the currency they paid. Refunds are asynchronous: you create one, then a `refund.*` webhook tells you the outcome.

## Before you start

* A **sandbox API key** (`sk_sandbox_...`) with the `refunds:write` scope. See [Permissions](https://docs.bachs.io/api-reference/permissions.md).
* A **payment to refund**. Its `charge_id` comes from the [payment](https://docs.bachs.io/api-reference/payments/object.md) or the `collection.succeeded` webhook.
* A **webhook endpoint** to receive the result. See [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md).

## What can be refunded

Check `is_refundable` on the payment. When it is `false`, the refund is refused, so there is no point in trying. When it is `true`, the refund is accepted, with two exceptions:

* **Your balance cannot pay for it.** See [Which balance pays](#which-balance-pays).
* **The payment converted currencies and has not settled yet.** The amount to give back is decided at settlement. The error names the day you can refund it, for example "This payment can be refunded from 14 Dec, once it settles."

A payment can be refunded when all of this is true:

* Its status is `succeeded`, `accepted`, or `underpaid`, or `partially_refunded` on a payment that takes several refunds. A payment that is still `created` or `processing`, or that already `failed`, cannot be refunded.
* Its payment method supports refunds. See the table below.
* The customer has not disputed it. A payment with a dispute cannot be refunded unless you won the dispute. See [Disputed payments](#disputed-payments).
* Some of it is still left to refund, and no other refund on it is still `processing`.

> [!NOTE]
>
> A refund that **failed** does not count. Nothing moved, so you can create a new refund for the payment.

### Supported refund currencies

| Payment method | Currencies | Can be refunded |
| - | - | - |
| Card | USD, NGN | Yes |
| Bank transfer | NGN | No |
| Mobile money | GHS, KES, TZS, UGX, XAF, XOF, RWF, MWK, ZMW | Yes |
| Crypto | USDT, USDC, ETH, SOL, BNB, CELO on their supported networks | Yes, with a `refund_address` |

### One refund or several

Some payments take several partial refunds, up to the amount the customer paid. Others take one refund, full or partial, and are then finished.

| Payment method | Refunds per payment |
| - | - |
| Card, USD | Several partial refunds, up to the amount paid. |
| Card, NGN | One. |
| Mobile money | One for most payments. A few take several, and they still show `is_refundable: true` after the first refund. |
| Crypto | One, for the whole payment. Do not send `amount` on a crypto refund. |

The table is a guide. After a partial refund, read `is_refundable` on the payment: `true` means you can refund it again.

Two refunds on one payment never run at the same time. While a refund is `processing`, `is_refundable` is `false` and a new refund is refused with `409 CONFLICT`. Wait for `refund.paid` or `refund.failed`, then send the next one.

**Example, a USD card payment.** A customer paid USD 100.00.

1. You refund USD 30.00. When it succeeds, the payment is `partially_refunded` and `is_refundable` is `true`. USD 70.00 is left.
2. You refund USD 20.00. USD 50.00 is left.
3. You ask for USD 60.00. It is refused with `400 BAD_REQUEST`: "Refund amount 60.00 exceeds refundable balance: 50.00". Ask for USD 50.00 or less.

**Example, an NGN card payment.** A customer paid NGN 20,000.00. You refund NGN 5,000.00. When it succeeds, the payment is `partially_refunded` and `is_refundable` is `false`. A second refund is refused with `400 BAD_REQUEST`: "Charge is not refundable in status partially\_refunded". Decide the amount before you send a refund on a payment that takes one.

### Disputed payments

You cannot refund a payment the customer has disputed with their bank. The dispute decides whether they get their money back, and a refund on top of it would pay them twice. The refund is refused with `409 CHARGE_DISPUTED`, and `is_refundable` is `false` while the dispute exists. A won dispute lifts this. Answer the dispute instead. See [Handle disputes](https://docs.bachs.io/guides/disputes/overview.md).

An early dispute warning is not a dispute. It does not block a refund.

## Steps

**1. Create the refund**

Call `POST /v1/refunds` with the payment you're refunding and a unique `reference`. Omit `amount` for a full refund, or pass a decimal string for a partial one.

```bash Full refund theme={"dark"}
curl https://sandbox-api.bachs.io/v1/refunds \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "charge_id": "ch_1a2b3c4d5e6f",
    "reference": "refund_9876",
    "reason": "Customer requested cancellation"
  }'
```

```json Response theme={"dark"}
{
  "refund_id": "rfnd_4bK9c2Ea7d1Q5xZp",
  "charge_id": "ch_1a2b3c4d5e6f",
  "reference": "refund_9876",
  "status": "processing",
  "requested_amount": "29.00",
  "refunded_amount": null,
  "refund_fee_amount": "0.00",
  "currency": "USD",
  "fee_bearer": "org",
  "reason": "Customer requested cancellation",
  "created_at": "2026-04-27T12:00:00Z",
  "updated_at": "2026-04-27T12:00:00Z",
  "completed_at": null
}
```

The refund starts in `processing`, and your balance is reserved for it straight away. When a refund succeeds, the payment becomes `refunded` for a full refund or `partially_refunded` for a partial refund. `is_refundable` stays `true` only when the payment takes several refunds and some of it is left. When someone other than you refunds a payment in full, such as the customer's bank after a dispute, it becomes `auto_refunded` instead, so you can tell the two apart.

For a **partial refund**, add an `amount` in the payment's settlement currency:

```bash Partial refund theme={"dark"}
curl https://sandbox-api.bachs.io/v1/refunds \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{ "charge_id": "ch_1a2b3c4d5e6f", "reference": "refund_9877", "amount": "10.00" }'
```

> [!TIP]
>
> Pass a unique `reference` per refund (max 128 characters). Reusing one returns `409 CONFLICT`. Add an `idempotency_key` (max 255 characters) to make retries safe: the same key on the same payment returns the refund you already created, for 24 hours.

**2. Track it with a webhook**

Refunds finish asynchronously. Listen for the `refund.*` events to know the outcome.

```json refund.paid theme={"dark"}
{
  "id": "evt_5c4b3a2f1e",
  "type": "refund.paid",
  "created_at": "2026-04-27T12:03:00Z",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "refund_id": "rfnd_4bK9c2Ea7d1Q5xZp",
    "charge_id": "ch_1a2b3c4d5e6f",
    "reference": "refund_9876",
    "status": "success",
    "requested_amount": "29.00",
    "refunded_amount": "29.00",
    "refund_fee_amount": "0.00",
    "fee_bearer": "org",
    "reason": "Customer requested cancellation"
  }
}
```

You get `refund.created` when the refund is accepted, `refund.paid` when it goes through, and `refund.failed` if it does not.

| Event | `status` in the payload | What it means |
| - | - | - |
| `refund.created` | `processing` | Accepted. Your balance is reserved and the outcome is not known yet. |
| `refund.paid` | `success` | The route that collected the payment has sent the money back to the customer. Final. The customer's bank, wallet or card issuer then takes its own time to show it. See [How long a refund takes](#how-long-a-refund-takes). |
| `refund.failed` | `failed` | Nothing moved. Your reserved balance is released and you can try again. Final. |

A refund refused for your balance sends no event: it was never created.

**3. Check the status any time**

Retrieve a refund by ID to see where it is, or list refunds for reconciliation.

```bash Retrieve theme={"dark"}
curl https://sandbox-api.bachs.io/v1/refunds/rfnd_4bK9c2Ea7d1Q5xZp \
  -H "Authorization: Bearer $BACHS_API_KEY"
```

```bash List theme={"dark"}
curl https://sandbox-api.bachs.io/v1/refunds \
  -H "Authorization: Bearer $BACHS_API_KEY"
```

> [!WARNING]
>
> If a create call fails with a network error (500, 502, 503, 504), do not assume the refund was not created. Retrieve it with [the by-charge endpoint](https://docs.bachs.io/api-reference/refunds/object.md) before you try again, or a blind retry answers `409 CONFLICT`.

## Which balance pays

A refund comes out of your available balance in the payment's settlement currency, as soon as you create it. It does not wait for the payment itself to settle.

If your available balance is too small, the refund can still go through. Your balance may go below zero by up to:

* what your payments that have not settled yet will pay you in that currency, after our fee, and
* any money held in that currency for an open dispute.

Past that, the refund is refused with `400 INSUFFICIENT_BALANCE`, "Insufficient balance to refund". Nothing is written and nothing moves. Each currency is checked on its own: your NGN balance does not pay for a USD refund.

**Example.** Your available balance is USD 50.00. Payments that have not settled yet will pay you USD 180.00 after our fee. Another USD 40.00 is held for an open dispute.

* You can refund up to USD 270.00 now (50.00 + 180.00 + 40.00).
* A refund of USD 200.00 is accepted. Your available balance shows USD -150.00 until those payments settle and fill it back up.
* A refund of USD 300.00 is refused with `INSUFFICIENT_BALANCE`. Nothing moves.

While your balance is below zero in any currency, you cannot withdraw or transfer in any currency. This clears as your payments settle.

## How long a refund takes

A refund passes through two stages, and only the first one is ours.

1. **With us.** We reserve your balance and send the refund to the route that collected the payment. This is where `refund.created` reaches you.
2. **With the customer's bank, wallet, or card issuer.** We report `refund.paid` when the money has left us. How long it then takes to appear in the customer's account is set by their bank, not by us.

Tell customers the second stage exists. A `refund.paid` webhook is not the same as money the customer can see.

| Payment method | When the customer sees the money |
| - | - |
| Card (USD and NGN) | 5 to 7 working days |
| Bank transfer (NGN) | 1 to 7 working days |
| Mobile money | 1 to 7 working days |
| Crypto | As soon as the network confirms the transaction |

These windows start from `refund.paid`, not from the moment you created the refund. They are what the banks and wallets take, so quote them as a range and not as a promise.

## What a refund costs you

* **You request the amount in the settlement currency**, the currency the payment paid you in. The customer gets back the currency they paid, converted at the rate the original payment settled at.
* **A full refund returns everything the customer paid.** Our fee on the payment stays charged, so a full refund takes more from your balance than the payment paid you. Say a USD 20.00 card payment paid you USD 18.60 after our fee. A full refund takes USD 20.00 from your balance.
* **If the payment converted currencies, you fund the conversion at today's rate.** Buying back the customer's currency can cost more or less than you were paid, and the difference is yours. If we sold you a guaranteed rate on the payment, that rate stands and the movement is ours.
* **Fees already charged are not returned.** Our processing fee on the original payment stays charged, and on Connect the platform fee is not reversed either. See [Refunds and disputes](https://docs.bachs.io/connect/refunds-and-disputes.md).
* **Bachs does not charge a fee to refund.** Only a crypto refund can carry a fee: the network fee for sending the crypto back, shown in `refund_fee_amount`. `fee_bearer` decides who absorbs it: `org` (you) or `customer` (taken out of what the customer receives). If you omit it, your account's fee handling decides. `refund_fee_amount` is `"0"` when no refund fee applies.

## Crypto refunds

For a payment made in crypto, pass `refund_address`, the wallet the money goes back to, on the same network as the original payment. Without it the refund is refused. A crypto refund always returns the whole payment, so leave out `amount`.

```bash theme={"dark"}
{ "charge_id": "ch_...", "reference": "refund_9878", "refund_address": "0xabc...def" }
```

> [!WARNING]
>
> A crypto refund cannot be recalled. Check the address with the customer before you create it.

## When a refund is refused

| Status and `error_code` | Message | What happened | What to do |
| - | - | - | - |
| `400` `BAD_REQUEST` | Refunds are not supported for this charge | The route that collected the payment cannot return money. | Send a [payout](https://docs.bachs.io/guides/payouts/overview.md) instead. |
| `400` `BAD_REQUEST` | Charge is not refundable in status `...` | The payment never completed, it is already refunded in full, or it takes one refund and already has one. | Read the payment's status and `is_refundable`. |
| `400` `INSUFFICIENT_BALANCE` | Insufficient balance to refund | Your balance, with what unsettled payments will pay you and money held for disputes, cannot fund the refund. Nothing was written and nothing moved. | Wait for payments to settle, then create the refund again. See [Which balance pays](#which-balance-pays). |
| `400` `REFUND_AMOUNT_NOT_KNOWN_YET` | This payment can be refunded from 14 Dec, once it settles. | The payment converted currencies and has not settled, so the amount to give back is not decided. Without a known day, the message is "This payment can be refunded once it has settled." | Create the refund again on or after the day named. |
| `400` `BAD_REQUEST` | Refund amount `...` exceeds refundable balance: `...` | The `amount` is more than is left to refund on the payment. Refunds still `processing` count as taken. | Ask for the amount named at the end of the message, or less. |
| `400` `BAD_REQUEST` | Nothing is left to refund on this payment | Earlier refunds already returned the whole payment. | Nothing to do. |
| `400` `BAD_REQUEST` | Requested amount must be greater than zero | `amount` is `"0"` or negative. | Send a positive amount, or omit `amount` for a full refund. |
| `400` `BAD_REQUEST` | refund\_address is required for crypto refunds | A crypto payment was refunded without `refund_address`. | Add the customer's wallet address. |
| `400` `BAD_REQUEST` | fee\_bearer must be ORG or CUSTOMER | `fee_bearer` has another value. | Send `org` or `customer`, or omit it. |
| `400` `BAD_REQUEST` | Refunds are not supported at the moment | Refunds are turned off across the platform. | Nothing on your side. Contact support. |
| `403` `ACCOUNT_CANNOT_MOVE_MONEY` | This account cannot move money right now. Contact support for help. | Your account, or its platform, cannot move money right now. | Contact support. |
| `404` `NOT_FOUND` | Charge not found | No payment with that `charge_id` belongs to this account. | Check the ID and the environment. |
| `409` `CHARGE_DISPUTED` | This payment cannot be refunded because the customer has disputed it with their bank. The dispute decides whether they get their money back. | The payment has a dispute you have not won. | Answer the dispute. See [Handle disputes](https://docs.bachs.io/guides/disputes/overview.md). |
| `409` `CONFLICT` | A refund already exists for this charge | The payment takes one refund, and a refund on it is still `processing`. | Wait for `refund.paid` or `refund.failed`. |
| `409` `CONFLICT` | A refund already exists for this charge and is still processing. Try again once it has finished. | Another refund on this payment is still `processing`. | Wait for `refund.paid` or `refund.failed`, then send the next one. |
| `409` `CONFLICT` | Refund reference already exists | You reused a `reference`. | Send a new one. |
| `409` `CONFLICT` | This payment has already been refunded | The route that collected the payment already refunded it, outside this request. The refund is recorded as `failed` and your balance is released. | Retrieve the payment. Do not refund it again. |
| `409` `CONFLICT` | Idempotency key already used for a different charge | You reused an `idempotency_key` on another payment. | Use a new key for each payment. |
| `409` `CONFLICT` | Refund request is being processed. Please retry shortly. | A request with the same `idempotency_key` is still running. | Retry after a few seconds. You get the same refund back. |
| `409` `REFUND_FAILED` | Unable to refund this payment at this time. | The route that collected the payment refused the refund. The refund is recorded as `failed`, `refund.failed` is sent, and your balance is released. | Try again later. If it keeps failing, contact support with the `charge_id`. |

Every code is also in the [Error reference](https://docs.bachs.io/api-reference/error-reference.md#refunds).

## From the dashboard

You can refund without writing code. Open **Payments**, open the payment, press **Refund**, then **Confirm refund**. The dashboard refunds the whole payment. For a partial refund, use the API.

The button is offered on any payment with `is_refundable: true`, with the same two exceptions as the API. The refund appears in the same list and fires the same webhooks.

## Testing

In the sandbox, force an outcome with `simulated_outcome`:

```bash theme={"dark"}
{ "charge_id": "ch_...", "reference": "refund_test", "simulated_outcome": "success" }
```

Values are `success` and `failed`. Without it, a sandbox refund succeeds. A sandbox refund stays `processing` for 120 seconds, then finishes and sends its webhook. Sandbox refunds move no real money.

## Next steps

* [The payment object](https://docs.bachs.io/api-reference/payments/object.md): find a payment's `charge_id` and `is_refundable`.
* [The refund object](https://docs.bachs.io/api-reference/refunds/object.md): every field on a refund.
* [Refunds and disputes](https://docs.bachs.io/connect/refunds-and-disputes.md): which balance a refund debits on a direct or destination charge.
* [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md): receive `refund.*` events.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.