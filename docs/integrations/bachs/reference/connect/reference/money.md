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

# Money fields: charges, fees, balances, transfers and payouts

> Every field and rule for moving money on Connect: the three kinds of charge, platform fees and processing fees, balances, transfers, payouts, refunds and disputes.

The complete reference for moving money on Connect. The ideas are on [How money moves](https://docs.bachs.io/connect/money-movement.md), [Balances](https://docs.bachs.io/connect/balances.md), [Fees](https://docs.bachs.io/connect/fees.md), [Transfers](https://docs.bachs.io/connect/transfers.md), [Payouts](https://docs.bachs.io/connect/payouts.md) and [Refunds and disputes](https://docs.bachs.io/connect/refunds-and-disputes.md). Every error is on [Connect errors](https://docs.bachs.io/connect/reference/errors.md#money).

## Charges

A charge is made by a checkout, `POST /v1/checkout-sessions`. How you send it decides whose sale it is.

| | Direct charge | Destination charge | Charge, then transfers |
| - | - | - | - |
| How | `X-Account-Id` set to the account | `transfer_data.destination` set to the account | Neither; then `POST /v1/transfers` |
| Whose sale | The account's | Yours | Yours |
| Lands in | The account's balance | Yours; the share moves to the account on settlement | Yours; you transfer shares |
| Your cut | `platform_fee` | `platform_fee` or `transfer_data.amount` | What you do not transfer |
| Capability for the payment method | On the account | On your platform | On your platform |

A request with both `X-Account-Id` and `transfer_data` is refused with `400 CONTRADICTORY_CHARGE_TYPE`. `transfer_data` takes `destination` and `amount` and nothing else; an unknown key is `VALIDATION_ERROR`. A direct charge's events come from the account, so your endpoint needs `event_source` set to `connect` or `all`.

### Charge an amount without a product

You do not need a product or a `product_cart`, on a direct charge or any other. Send the amount in `pricing`:

```json theme={"dark"}
{
  "pricing": { "currency": "NGN", "amount": "5000.00" }
}
```

A checkout takes exactly one of `pricing`, `product_cart` or `product_collection_id`. There is no top-level `amount` or `currency`: one sent there is not read, and the request is refused with "Provide exactly one pricing source". `X-Account-Id` changes whose sale it is, not the shape of the request.

### Metadata on a direct charge

The `metadata` you set when you create the checkout comes back in `data.metadata` on the `checkout.completed` webhook. This holds on a direct charge too, made with `X-Account-Id`. The event's top-level `account` is the connected account, and your platform's endpoint receives it on `event_source` `connect` or `all`.

## Fees

### Platform fee

| Field | Means |
| - | - |
| `platform_fee` | Top level. What your platform keeps, as an amount in the currency the price is set in. On a direct or a destination charge. |
| `transfer_data.amount` | What the account gets, on a destination charge. Your platform keeps the rest. |

* Send one of the two, never both (`VALIDATION_ERROR`). A destination charge needs one (`INVALID_PLATFORM_FEE`). On a direct charge, use `platform_fee`.
* Each must be more than zero and less than the gross amount (`INVALID_PLATFORM_FEE`).
* Amounts are rounded half-up to the currency's precision (two decimals for USD and NGN, six on a stablecoin rail). A value that rounds to zero is refused.
* It is always an amount, never a percentage, and it never changes our processing fee.

**On a direct charge,** your fee is credited to you when the account's charge settles.

**On a destination charge,** your share stays in your balance. With `platform_fee`, the `payout` transfer to the account carries the sale's gross, and your fee is its own record, so the account's net is the transfer minus the fee. With `transfer_data.amount`, the transfer carries exactly that amount and no fee record is made.

**Read it back.** Checkouts and payments carry `platform_fee` and `destination_amount`; the one you did not send is `null`, and both are `null` on a sale with no split. A `platform_fee` split makes a record at `GET /v1/platform_fees` and `GET /v1/platform_fees/{fee_id}` (scope `transfers:read`, filter with `charge`), with `id` (`pf_…`), `charge`, `collected_from` (the account), `earned_by` (your platform), `amount`, `currency`, `amount_refunded` and `refunded`. `GET /v1/transfers?kind=platform_fee` returns `400`: the old transfer kind is retired.

### Processing fee

There is no single rate: it depends on the payment method and currency, and can be set per account. Read it on each payment: `fees.amount` and `fees.currency` on [Retrieve a payment](https://docs.bachs.io/api-reference/payments/get-payment.md), `fee` on the list. Standard rates are on [Fees](https://docs.bachs.io/for-you/fees.md).

**Who bears it.** `fee_handling` on an account is `account_pays_fee` or `customer_pays_fee` (added on top of the price). Write it as `fee_preference`: `org_pays` or `customer_pays`. A new account starts with your platform's setting. `customer_bears_fee` on one checkout overrides it. A direct charge uses the account's setting; a destination charge uses yours.

**Who pays it.** On a direct charge, `responsibilities.fees.collector`:

* `bachs`: taken from the charge.
* `platform`: taken from your available balance when the charge settles. If your balance cannot cover it, it is taken from the charge instead, with no warning.

On a destination charge, our fee is taken from your balance as its own line, after your share lands. It can take your balance below zero, and the account's share is never reduced. `fees.collector` does not apply.

`fee_paid_by` on a payment says what happened: `merchant` (from the charge) or `platform` (from your balance). It is `null` until the charge settles. On a destination charge it never reads `platform`.

## Balances

`GET /v1/balances` · scope `balance:read` · send `X-Account-Id` for an account's balance, from the moment it exists

| Field | Means |
| - | - |
| `balances[].available_balance` | Settled money. The only part transfers and payouts draw on. |
| `balances[].pending_balance` | Charged money not yet settled. |
| `balances[].reserve_balance` | Charged money held until a release date. Not part of pending. |
| `pending_settlements_by_day` | When each pending amount becomes available, per currency. |
| `reserve_releases_by_day` | When each reserve amount is released, per currency. |
| `total_balance_usd` | A display total of all three parts. No call accepts it. |

The list covers the currencies the account holds (always USD) and any currency with activity. A currency with neither is absent, not zero. To show what an account is owed, add all three parts.

A transfer or payout never takes a balance below zero. A lost dispute or dispute fee can, and so can a refund, up to a limit. See [Refunds and disputes](#refunds-and-disputes) below. While any currency is below zero, every transfer and payout for that party is refused with `ORGANIZATION_IN_DEBT`, in every currency, until it is back to zero.

## Transfers

`POST /v1/transfers` · scope `transfers:write`

| Field | Notes |
| - | - |
| `destination` | A connected account id, to send to it. `self`, sent with `X-Account-Id`, to send from the account back to your platform. |
| `amount` | A decimal string, more than zero. |
| `currency` | Held by both balances. A transfer never converts. |
| `description`, `metadata` | Yours. |
| `transfer_group` | Yours, to tie the transfers for one order together, such as the charge id. Store it: the list cannot filter on it. |

The response adds `id` (`tr_…`), `source`, `status` (`paid` once recorded on both balances, else `pending`), `kind`, `source_charge_id` and `created_at`.

| `kind` | Made by |
| - | - |
| `manual` | You, on this endpoint |
| `payout` | Bachs, moving an account's share of a destination charge on settlement. `source_charge_id` names the charge. |
| `negative_balance` | Bachs, paying an account's balance below zero from yours when you cover its losses, or returning that money when the loss is undone |

**Rules**

* Your platform is on exactly one side. Two accounts never transfer to each other (`400`). An account that is not yours returns `404`.
* The account needs `platform_transfers` active in both directions (`403`). On an account that takes payments, it goes on with `payouts`; while payouts are paused, transfers fail with `403 PAYOUTS_PAUSED`.
* Sending to an account needs your platform to be able to use Connect. Taking money back does not, so you can always recover money you answer for.
* Where Bachs covers the account's losses, you can take back only what you sent it, less what you already took back, per currency (`403 TRANSFER_BEYOND_WHAT_WAS_SENT`).
* The source needs the amount in `available_balance` (`400 INSUFFICIENT_BALANCE`), and no currency below zero (`400 ORGANIZATION_IN_DEBT`).

`GET /v1/transfers` lists transfers your platform was a party to, newest first. Filter with `connected_account_id` and `kind` (`payout`, `manual` or `negative_balance`). Each transfer sends [`transfer.created`](https://docs.bachs.io/guides/webhooks/events/transfer-created) to both sides.

## Payouts

`POST /v1/payouts` with `X-Account-Id` · scope `payouts:write` · needs `payouts` active on the account

| Field | Notes |
| - | - |
| `amount` | What the destination receives. The fee is on top: the balance must cover `total_debited`. |
| `destination` | A registered payout destination. Its currency, rail and method decide the rest. |
| `quote_id` | In place of `amount` when the destination's currency differs from the balance's. Make the quote with `POST /v1/payouts/quotes` just before. |
| `reference` | Yours, unique for the account. |

`status` goes `pending` (the balance is already debited), `processing`, then `completed` or `failed`. A payout that fails at the destination can be held at `pending` for review. You receive `payout.paid` and `payout.failed`; a failed payout returns the money to the balance. There is no cancel.

**Destinations.** `POST /v1/payouts/destinations` with `X-Account-Id`, or a `payout_destination` account link, or `fields.payout_destination` where you collect. Bank accounts, mobile money wallets and crypto wallets can be used as soon as they are added. The first destination in a currency becomes its default; change it with `PATCH /v1/payouts/destinations/{id}` and `"is_default": true`. A destination can be added before `payouts` is active.

**Schedules.** `POST /v1/balance_settings` with `X-Account-Id` sets `schedule_by_currency`, for example `{"NGN": {"interval": "daily", "anchor_hour_utc": 16}}`. `interval` `instant` pays out as each amount lands.

**Fees.** A naira payout to a Nigerian bank is ₦50. A dollar bank payout is 1%, at least $1.00 and at most $15.00. The fee is added on top of `amount`, so a ₦5,000 payout has a `total_debited` of ₦5,050. A scheduled payout takes the fee out of what it sends instead: ₦9,000 of collections sends ₦8,950. The account's balance pays the fee, unless `responsibilities.fees.collector` is `platform`: then your balance pays it, and a scheduled payout sends the account's money whole. Every rate is on [Fees](https://docs.bachs.io/for-you/fees.md).

**Smallest payout.** ₦100 from a naira balance and \$1.20 from a dollar balance, before the fee (`AMOUNT_BELOW_MINIMUM`).

**First payout review.** An account's first payout is held for a one-time review when it is funded from USD and is more than \$300, or when the account is an individual who went live on the identity check alone. We can't promise how long the review takes. While one is held, later payouts wait too. If the first payout fails or is turned down, the next one is reviewed again. An account that only receives money from you is never held, and sandbox never holds.

**Abroad.** A payout to mobile money or a bank outside Nigeria needs `payouts.international` on (`INTERNATIONAL_PAYOUTS_NOT_ENABLED`) and a name, email and address on file (`PAYOUT_RECIPIENT_INCOMPLETE`). The account's `contact_email` counts as its email.

## Refunds and disputes

| Charge | A refund or lost dispute comes out of |
| - | - |
| Direct | The account |
| Destination | Your platform |
| Charge, then transfers | Your platform |

* A refund debits `available_balance` in the settlement currency. It may take it below zero by up to what the account's unsettled payments will pay it, plus money held for open disputes, in that currency. Past that it is refused with `400 INSUFFICIENT_BALANCE`, "Insufficient balance to refund", and nothing moves. A disputed charge cannot be refunded (`409 CHARGE_DISPUTED`).
* A lost dispute is never refused, and can take the balance below zero. So can the dispute fee, which is taken when a dispute opens, win or lose.
* When a dispute opens, the disputed amount is set aside out of `available_balance`, or taken from it, depending on the card route. A won dispute gives it back.
* Nothing else is returned: not your platform fee, not our processing fee, not a share already transferred.
* To refund a direct charge, send `X-Account-Id`. A person on a dashboard with `refunds` switched on can refund there.
* We do not email a connected account about its disputes. The account's own endpoints receive dispute events on `event_source` `account` or `all`. You receive `dispute.created`, `dispute.updated`, `dispute.won` and `dispute.lost` on an endpoint with `event_source` `connect` or `all`, and can work disputes with `X-Account-Id`. See [List Disputes](https://docs.bachs.io/api-reference/disputes/list-disputes.md).

Who pays when the balance goes below zero is in [Responsibilities](https://docs.bachs.io/connect/reference/fields.md#responsibilities).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.