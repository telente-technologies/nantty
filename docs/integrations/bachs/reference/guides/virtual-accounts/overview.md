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

# Accept bank transfers with a virtual account

> Get a permanent NGN bank account number, receive bank transfers into it, and match each deposit to the customer who sent it.

> [!NOTE]
>
> Moving from the old Connect API? See [Moving to the new Connect](https://docs.bachs.io/connect/migrate/overview.md). The old API stops on 22 December 2026.

A **virtual account** is a permanent NGN bank account number that belongs to your account, or to a connected account you manage. Anyone can send money to it from any Nigerian bank, at any time, and each deposit becomes a payment in the NGN balance of the account that owns the number.

In this guide you'll get your number, share it, test your integration, and match each deposit to the customer who sent it. By the end you'll have a working way to take repeat bank transfers without a checkout.

***

## Is a virtual account right for you?

A virtual account is one number for your whole business. It is the right tool when the same people pay you again and again. It is the wrong tool when you need each payment tied to one order.

| | Virtual account | [Bank-transfer checkout](https://docs.bachs.io/guides/checkout/checkout-sessions.md#restrict-payment-methods) |
| - | - | - |
| Account number | One permanent number per account | A new number for each payment, valid for 30 minutes |
| Amount | Any amount | Fixed to the order |
| Knows which order it pays for | No. You match it yourself | Yes. It carries your `checkout_id` and `reference` |
| Best for | Retainers, rent, school fees, wallet top-ups, regular clients | One-off orders and invoices |
| Fee | 1%, capped at NGN 300 | 1.5%, capped at NGN 2,000 |

The cap is the most one payment can cost. On NGN 20,000, a virtual account deposit costs NGN 200 and a bank-transfer checkout NGN 300. On NGN 250,000, the deposit costs NGN 300 (1% would be NGN 2,500) and the checkout NGN 2,000 (1.5% would be NGN 3,750).

You get **one virtual account per account, per currency**, and it lasts as long as the account: it does not expire and is not replaced. There is no number per customer. If you need a separate number for each seller or client, give each one a [connected account](https://docs.bachs.io/connect/overview.md) and issue the number there. NGN is the only currency available today.

***

## Get your account number

### Before you start

Only an account in Nigeria can have one. To turn on the virtual accounts capability (`ngn_virtual_accounts` on a connected account), the account needs a representative with a first name, a last name and a BVN. A Nigerian bank issues a naira number only to a named person with a matching BVN. In live mode, Bachs asks for the capability for your own account automatically if it is in Nigeria. For a connected account, ask for it yourself.

A connected account you answer for gets it as soon as the BVN matches. An account that also takes payments, or whose losses Bachs covers, owes the full check first, because its holder can move money.

Once the BVN is in, Bachs looks it up in the national BVN register and compares the representative's name. If the register does not hold the number, the BVN comes back as due with a reason you can show. If the name does not match, it waits for our team, who accept it or turn it down with a reason. See [The BVN](https://docs.bachs.io/connect/requirements.md#the-bvn).

When the capability turns on, Bachs emails the account's contact email. If the account asked for virtual accounts itself, Bachs also creates the number then and the email includes it. Either way, you can create or read it yourself, as shown below.

> [tab] Dashboard
>
> **1. Open your NGN balance**
>
> Go to **Balance** and click **Get virtual account** on your NGN balance card.
>
> **2. Create the number**
>
> Click **Request virtual account**. If the panel asks for details instead, your account isn't ready yet. It tells you what it needs.
>
> You need to be an owner, or have permission to manage payins.
>
> **3. Copy the details**
>
> Click **Account details** on the card to see the **Account number**, **Bank name** and **Account name**.

> [tab] API
>
> Your API key needs `virtual_accounts:write` to create the number and `virtual_accounts:read` to read it. Existing keys do not get these scopes automatically. Add them through [Edit scopes](https://docs.bachs.io/developer-portal/api-keys.md#edit-scopes).
>
> **1. Wait for the capability**
>
> Listen for [`capability.updated`](https://docs.bachs.io/guides/webhooks/events/capability-updated) with `data.capability: "virtual_accounts"` (the event still uses this old name) and `data.status: "active"`. Before that, `POST` returns `403 FORBIDDEN`.
>
> **2. Create the number**
>
> Calling it again returns the same number, so it is safe to retry.
>
> ```bash Request theme={"dark"}
> curl -X POST https://sandbox-api.bachs.io/v1/virtual-accounts \
>   -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
>   -H "Content-Type: application/json" \
>   -d '{ "currency": "NGN" }'
> ```
>
> ```json Response theme={"dark"}
> {
>   "id": "va_8Hs2kQ4mZpXv",
>   "currency": "NGN",
>   "account_number": "9902847361",
>   "account_name": "Ada Stores",
>   "bank_name": "Nombank MFB",
>   "bank_code": "090645",
>   "status": "active",
>   "created_at": "2026-09-22T09:14:02.000Z"
> }
> ```
>
> **3. Read it back when you need it**
>
> `GET /v1/virtual-accounts?currency=NGN` returns the same object, or `404 NOT_FOUND` if there is no number yet.

> [tab] Connected account
>
> Each connected account gets its own number, and it belongs to one end user: the person who owns that account. That person has to be verified like any other account holder.
>
> Submit the end user's own first name, last name and BVN. Do not reuse your own details, or another user's, across connected accounts. Bachs checks the name against the BVN register, and the number is not issued until it matches.
>
> **1. Create the account with the capability**
>
> Ask for `ngn_virtual_accounts` in `capabilities`.
>
> If the account only needs a number to be paid into and a way to be paid out, ask for `ngn_virtual_accounts` and `payouts` and nothing else. You answer for such an account, so it owes only what the bank asks: a name and a BVN. It goes live once the BVN matches, with no wait for our team. Asking for a way of taking payments as well means its holder must pass the full check first, because a holder who takes payments from the public is someone we must know.
>
> ```bash theme={"dark"}
> curl -X POST https://sandbox-api.bachs.io/v1/accounts \
>   -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
>   -H "Content-Type: application/json" \
>   -d '{
>     "contact_email": "ada@example.com",
>     "display_name": "Ada Stores",
>     "country": "NG",
>     "capabilities": {
>       "ngn_virtual_accounts": { "requested": true },
>       "payouts": { "requested": true }
>     }
>   }'
> ```
>
> The `display_name` becomes the account name senders see.
>
> **2. Submit the representative**
>
> Send the end user's own name and BVN, and mark the person as the representative. Without `representative: true`, the name and BVN do not count.
>
> ```bash theme={"dark"}
> curl -X POST https://sandbox-api.bachs.io/v1/accounts/acct_3Wq8ZfT1yHnJ5sVe \
>   -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
>   -H "Content-Type: application/json" \
>   -d '{
>     "fields": {
>       "persons": [{
>         "first_name": "Ada",
>         "last_name": "Obi",
>         "bvn": "22345678901",
>         "relationship": { "representative": true }
>       }]
>     }
>   }'
> ```
>
> **3. Get the number**
>
> When the account's `capabilities.ngn_virtual_accounts.status` is `active` (`capability.updated` reports it as `virtual_accounts` for now), call `POST /v1/virtual-accounts` with your platform's key and `X-Account-Id: acct_3Wq8ZfT1yHnJ5sVe`. It returns the number Bachs created, or creates it if it is not there yet.
>
> To choose the bank, send `bank_code` in the same call (see [Choose the bank](#choose-the-bank)). If Bachs already created the number when the capability turned on, it keeps the bank it has.
>
> > [!NOTE]
> >
> > In sandbox, the capability is `active` as soon as you create the account.

### Choose the bank

You can choose which bank holds the number. Send `bank_code` with the currency when you create it:

| Bank | `bank_code` |
| - | - |
| Nombank MFB | `090645` |
| Bank78 MFB | `110072` |

```bash Create the number at Nombank MFB theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/virtual-accounts \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..." \
  -H "Content-Type: application/json" \
  -d '{ "currency": "NGN", "bank_code": "090645" }'
```

* **You get the bank you asked for, or an error.** If that bank is down, `POST` returns `400` with `VIRTUAL_ACCOUNT_REFUSED` and creates nothing. If we have switched it off for now, you get `VIRTUAL_ACCOUNT_BANK_UNAVAILABLE`. We never give you a number at a different bank. Try again later, pick another bank, or leave `bank_code` out.
* **Leave it out and we pick.** Leave `bank_code` out, or send an empty string, and Bachs picks the bank. If that bank is down, we try the next one.
* **It only counts the first time.** Once you have a number, it keeps its bank. Calling `POST` again returns the same number, whatever `bank_code` you send. You can't move a number to another bank.
* **The response tells you the bank.** `bank_code` on the response is the code from the table above, and `bank_name` is the name senders see.

***

## Share the number

Give your customers the **account number**, **bank name** and **account name** together.

* **Account name:** read it from `account_name`. It is your business name.
* **Connected accounts:** the sender sees the connected account's name, not your platform's.
* **No reference needed:** customers don't need a reference to pay. If they add your invoice number in their bank's narration or description field, matching is much easier (see [Match deposits to customers](#match-deposits-to-customers)).

***

## Test your integration in sandbox

A sandbox number looks real but **can never receive money**. It starts with `90` and its `bank_name` is the bank's name followed by `(test)`, such as **Nombank MFB (test)**. Its `bank_code` is still a real code: the one you sent, or the bank we picked. There is no way to simulate a deposit into it today.

In sandbox you can test:

* Creating and reading the number, including the idempotent retry
* Your handler's signature check, by sending a sample event:

  ```bash theme={"dark"}
  bachs trigger collection.succeeded
  ```

The sample event is shaped like a checkout payment, not a deposit. It has a `checkout_id`, no `payment_method_details`, and a lowercase `status`. Test your deposit-parsing code against the [deposit example below](#receive-a-deposit) instead.

> [!WARNING]
>
> Refunds are not blocked in sandbox, but a live deposit cannot be refunded. Don't build a refund path for deposits on the strength of a sandbox test.

***

## Receive a deposit

When a deposit arrives, you get [`collection.succeeded`](https://docs.bachs.io/guides/webhooks/events/collection-succeeded). A deposit is easy to tell apart from a checkout payment because `checkout_id` is `null` and `virtual_account.type` is `permanent`.

```json collection.succeeded for a deposit theme={"dark"}
{
  "id": "evt_3ab4e0d5d27445cf8a52ab3d8cb8f0b1",
  "type": "collection.succeeded",
  "created_at": "2026-09-22T10:41:18.402Z",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {
    "charge_id": "ch_1a2b3c4d5e6f",
    "checkout_id": null,
    "reference": null,
    "status": "SUCCEEDED",
    "amount": "250000.00",
    "currency": "NGN",
    "settlement_amount": "249700.00",
    "settlement_currency": "NGN",
    "processing_fee": "300.00",
    "processing_fee_currency": "NGN",
    "fee_bearer": "merchant",
    "product_cart": null,
    "customer": { "id": null },
    "payment_method_details": {
      "type": "bank_transfer",
      "bank_transfer": {
        "sender_name": "JANE ADEYEMI",
        "sender_bank": "Guaranty Trust Bank",
        "sender_bank_code": "058",
        "sender_account_number": "2294879124",
        "session_id": "000013260922104115000821734502",
        "narration": "INV-1042",
        "virtual_account": {
          "id": "va_8Hs2kQ4mZpXv",
          "account_number": "9902847361",
          "bank_name": "Nombank MFB",
          "type": "permanent",
          "expires_at": null
        }
      }
    },
    "metadata": {}
  }
}
```

* **Fields can be `null`.** Every sender field is always present, but the sending bank can leave any of them out. `narration` in particular is often blank. Code for `null` on each one.
* **Deduplicate on the event `id`.** A redelivered event has the same `id`.
* **The money goes to the account that owns the number.** A deposit into a connected account's number lands in that connected account's NGN balance, not your platform's. Move it on with a [transfer](https://docs.bachs.io/connect/transfers.md) or a payout.
* **The money is available immediately.** NGN deposits move to your available balance as soon as they are confirmed, unless the deposit is over your limit (see [Large deposits are held for review](#what-can-go-wrong)).
* **The fee comes off first.** Each deposit costs 1% of the amount, capped at NGN 300, so a NGN 250,000 deposit settles NGN 249,700. See [Fees](https://docs.bachs.io/for-you/fees.md).

***

## Match deposits to customers

A deposit tells you who sent money and how much. It does not tell you what the money is for. Matching is your job, so decide your rules before you go live.

A reliable order to try:

1. **A known payer.** Save each customer's `sender_account_number` the first time you confirm one of their payments. Later deposits from that account are almost certainly theirs.
2. **An invoice number in the narration.** Ask customers to put your invoice number in their transfer description. Look for it in `narration`.
3. **Amount and timing.** An exact amount from a customer with one open invoice is a strong hint, but treat it as a suggestion.
4. **Everything else goes to a review queue.** Don't guess. Show unmatched deposits to someone who can check them.

```js Match a deposit in your collection.succeeded handler theme={"dark"}
// Run after you have verified the signature and checked the event id is new.
async function matchDeposit(event) {
  const payment = event.data;
  if (payment.checkout_id !== null) return; // a checkout payment, handled elsewhere

  const transfer = payment.payment_method_details?.bank_transfer ?? {};

  const payer = transfer.sender_account_number
    ? await db.payers.findByAccountNumber(transfer.sender_account_number)
    : null;

  const invoice =
    (await db.invoices.findByNumberIn(transfer.narration)) ??
    (payer ? await db.invoices.onlyOpenInvoice(payer.id, payment.amount) : null);

  if (invoice) {
    await db.invoices.markPaid(invoice.id, { chargeId: payment.charge_id });
  } else {
    await db.unmatchedDeposits.add({
      chargeId: payment.charge_id,
      amount: payment.amount,
      senderName: transfer.sender_name ?? null,
      narration: transfer.narration ?? null,
    });
  }
}
```

Amounts are decimal strings. Compare them as strings, or with a decimal library, never as floats.

***

## Catch up on missed deposits

If your endpoint was down, you can find the deposits you missed in two ways.

**Replay the events.** Redeliver a deposit's `collection.succeeded` with `POST /v1/webhooks/replay` and its `charge_id`, or by event ID with `bachs events replay`. See [Replay webhook events](https://docs.bachs.io/guides/webhooks/replay-events.md).

**List your payments.** `GET /v1/payments` has no filter for deposits, so filter the results yourself. A deposit has:

* `payment_method.type: "ngn_bank_transfer"`
* no `source.checkout_id`

The list does not include sender details. Call `GET /v1/payments/{payment_id}` for each deposit to get `payment_method_details`.

```bash List recent payments theme={"dark"}
curl "https://sandbox-api.bachs.io/v1/payments?limit=100" \
  -H "Authorization: Bearer sk_sandbox_abc123xyz..."
```

***

## What can go wrong

> [accordion] Large deposits are held for review
>
> Each account has a limit on a single deposit and on a day's deposits added together. By default both are NGN 5,000,000, with the day counted in UTC. Your account may have its own limits.
>
> A deposit over either limit is **not refused**, because a bank transfer cannot be stopped. It is held for a manual review before it reaches your balance:
>
> * You still receive `collection.succeeded` straight away, with nothing in it to say the deposit is held.
> * The amount appears in neither your pending nor your available balance until we release it.
> * No event is sent on release.
>
> If a large deposit has not reached your balance, contact [support](mailto:support@bachs.io) with the `charge_id`. To raise your limits ahead of time, see [Deposit limits](https://docs.bachs.io/guides/payments/deposit-limits.md#virtual-account-deposits).

> [accordion] The sender details are missing
>
> The sending bank decides what it passes on. Any of `sender_name`, `sender_bank`, `sender_bank_code`, `sender_account_number` and `narration` can be `null`. When they are, the deposit goes to your review queue (see [Match deposits to customers](#match-deposits-to-customers)). The `session_id` is the interbank reference your customer's bank can use to trace the transfer.

> [accordion] A customer sent money by mistake
>
> A deposit cannot be refunded through the API. The payment has `is_refundable: false`, and a refund request returns `400`. Contact [support](mailto:support@bachs.io) with the `charge_id` to return it.

> [accordion] Creating the number fails
>
> If the issuing bank refuses to create the number, `POST` returns `400` with `VIRTUAL_ACCOUNT_REFUSED` and the bank's reason. Fix what the reason names, then try again. If the reason isn't clear, contact [support](mailto:support@bachs.io).
>
> If the reason is "The bank could not make an account number right now. Please try again in a minute.", nothing is wrong with the account. The bank is down or slow. Wait a minute and call `POST` again, or send a different `bank_code`. It never creates a second number.
>
> If you chose a bank we have switched off for now, `POST` returns `400` with `VIRTUAL_ACCOUNT_BANK_UNAVAILABLE`. Pick another bank, or leave `bank_code` out and we pick one.
>
> See [Virtual account errors](https://docs.bachs.io/api-reference/error-reference.md#virtual-accounts) for every code.

> [accordion] Deposits arrive while payouts or transfers are off
>
> A number keeps receiving money whatever the account's other capabilities say. A bank transfer cannot be stopped before it arrives, so a deposit is credited to the account's balance even while its payouts or transfers are restricted. The money then stays in that balance until payouts or transfers are active again. See [When an active capability goes back to restricted](https://docs.bachs.io/connect/capabilities.md#when-an-active-capability-goes-back-to-restricted).

> [accordion] A number shows as inactive
>
> A number can be marked `inactive`. It then no longer appears when you read it, but money sent to it is still received and credited. If you see this, contact [support](mailto:support@bachs.io) before you give out a different number.
>
> The one exception is a closed account. Its numbers are marked `inactive` when it closes, and a deposit into one afterwards is not credited. We send it back to the sender.

***

## Go-live checklist

* [ ] Your live API key has `virtual_accounts:read` and `virtual_accounts:write`.
* [ ] Your webhook endpoint verifies signatures and deduplicates on the event `id`.
* [ ] Your handler copes with `null` in every sender field.
* [ ] You have matching rules and a review queue for deposits you can't match.
* [ ] You know your deposit limits, and who to contact when a large deposit is held.
* [ ] You've told regular customers the account name they'll see in their bank app.

***

## Related

* [The virtual account object](https://docs.bachs.io/api-reference/virtual-accounts/object.md)
* [collection.succeeded](https://docs.bachs.io/guides/webhooks/events/collection-succeeded.md)
* [The payment object](https://docs.bachs.io/api-reference/payments/object.md)
* [Deposit limits](https://docs.bachs.io/guides/payments/deposit-limits.md)
* [Bank-transfer checkout](https://docs.bachs.io/guides/checkout/checkout-sessions.md#restrict-payment-methods)
* [Capabilities](https://docs.bachs.io/connect/capabilities.md) and [Requirements](https://docs.bachs.io/connect/requirements.md)
* [Introducing virtual accounts: an account number your customers can keep](https://bachs.io/blog/virtual-accounts-nigeria-bank-transfer) on the Bachs blog: when a permanent account number beats a checkout


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.