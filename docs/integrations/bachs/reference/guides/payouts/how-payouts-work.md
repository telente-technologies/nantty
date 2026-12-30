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

# How payouts work

> What a payout needs, how one moves from your balance to your destination, and how to tell when it has arrived.

A payout moves money from your Bachs balance to a bank account or wallet that belongs to you. You save each destination once, then pick a usable one for every payout. You can pay an NGN balance out to your Nigerian bank account, for example, or use your USD balance to send GBP to your UK bank account. [Payout currencies and methods](https://docs.bachs.io/guides/payouts/global-payouts.md) lists every route and the details each one needs.

Payouts are open to every Bachs account that meets the payout requirements, to a destination that has been approved and is usable.

## Before you start

* **The account.** It needs an active `payouts` capability and its identity checks complete. International payouts also need the account holder's name, contact email and address.
* **The balance.** Check the **available** balance, with enough left over for the payout fee, in **Balances** on the dashboard or with [Get Balances](https://docs.bachs.io/api-reference/accounts/get-balances.md).
* **The destination.** It must belong to the account holder. Check that it is approved and usable in the dashboard, or read its `is_usable` field through the API.

International bank and mobile money routes are funded from your available USD balance. An NGN balance cannot fund them. A currency you can pay out to is not always one you can hold as a balance; see [Supported balance currencies](https://docs.bachs.io/for-you/supported-currencies.md#balance-currencies).

> [!NOTE]
>
> The API examples in this section use `https://sandbox-api.bachs.io` and example values. Sandbox payouts are simulated and move no real money, so a sandbox test tells you nothing about live destination approval or bank delivery times.

## Choose how to create payouts

| Method | Use it when | Start here |
| - | - | - |
| Dashboard | You want to pay out and track it without writing code | **Balances → Withdraw**, in the Dashboard tab of [Create a payout](https://docs.bachs.io/guides/payouts/payout-using-api.md) |
| API | Your application creates and tracks payouts | The API tab of [Create a payout](https://docs.bachs.io/guides/payouts/payout-using-api.md) |
| Automatic payouts | You want settled collections paid out on a schedule | [Set up automatic payouts](https://docs.bachs.io/guides/payouts/payout-schedules.md), from the dashboard or the API |

The dashboard flow needs no API key. API integrations use a server-side secret key with the scopes each endpoint needs; keep secret keys out of browser code.

The dashboard labels payout actions and history **Withdraw** and **Withdrawals**. The guides use those labels so you can find the controls.

## How a payout works

**1. Save your destination**

Add your bank account or wallet in the dashboard, or register it with [Create Destination](https://docs.bachs.io/api-reference/payouts/create-payout-destination.md). Reuse the saved destination for later payouts. Funds can only go to it once it is approved and usable.

**2. Get a quote if the currencies differ**

The dashboard prepares the estimate and any conversion quote for you. Through the API, call [Create Payout Quote](https://docs.bachs.io/api-reference/payouts/create-payout-quote.md) right before a cross-currency payout. A same-currency payout needs no quote.

**3. Create the payout**

In the dashboard, confirm the destination, the amount, the rate if there is one, and the total debit. Through the API, call [Create Payout](https://docs.bachs.io/api-reference/payouts/create-payout.md) with `amount` for a same-currency payout, or with `quote_id` and no `amount` for a converted one. Send an `Idempotency-Key` and store the payout ID you get back.

**4. Track the result**

Find the record in **Balances → Withdrawals** on the dashboard. Through the API, listen for [`payout.paid`](https://docs.bachs.io/guides/webhooks/events/payout-paid) and [`payout.failed`](https://docs.bachs.io/guides/webhooks/events/payout-failed), or retrieve the payout with [Get Payout](https://docs.bachs.io/api-reference/payouts/get-payout.md). A payout that has been accepted has not necessarily arrived.

## Amounts, conversion and fees

A payout you create costs a fee **on top** of the amount you send. The amount you choose is what goes out, and your balance pays that amount plus the fee. The fee is charged in the currency of the balance you pay out from:

| Paid from | Sent to | Fee | Example: you send | Leaves your balance |
| - | - | - | - | - |
| NGN balance | A Nigerian bank | NGN 50 a payout | NGN 5,000 | NGN 5,050 |
| USD balance | A bank, in any currency | 1%, at least USD 1.00, at most USD 15.00 | USD 800.00 | USD 808.08 |
| USD balance | Mobile money | 1%, at least USD 1.00, no upper limit | USD 5,000.00 | USD 5,050.51 |
| USD balance | A USDT or USDC wallet | 1%, at least USD 1.00 | USD 80.00 | USD 81.00 |

The 1% is of what leaves your balance: the amount you send plus the fee. So USD 800.00 sent costs USD 8.08. A USD bank payout costs USD 1.00 on any amount up to USD 99.00, and USD 15.00 on any amount from USD 1,485.00. [Fees](https://docs.bachs.io/for-you/fees.md#withdrawal-fees) has the rates for a stablecoin balance and the smallest payout for each balance.

A [scheduled payout](https://docs.bachs.io/guides/payouts/payout-schedules.md) works the other way round: the fee comes out of what it sends. On a connected account, the account's own balance pays the fee unless your platform took on its fees; see [Who pays the payout fee](https://docs.bachs.io/connect/payouts.md#who-pays-the-payout-fee).

In the dashboard, check **To receive**, the fee and **Total debited** before you confirm. Through the API, `amount` means something different in each of these two requests:

| Request | What `amount` means |
| - | - |
| Same-currency Create Payout | What your destination receives. The fee is charged on top. |
| Create Payout Quote | The source amount to convert, before the fee. The quote returns what the destination receives as `to_amount`. |

With a quote, create the payout with `quote_id` and leave `amount` out. The quote fixes both the source and destination amounts.

For example, a `5000.00` NGN payout to a Nigerian bank has a `50.00` NGN fee, so `total_debited` is `5050.00` NGN. Reconcile each payout against `total_debited` in `source_currency`.

A payout from a [schedule](https://docs.bachs.io/guides/payouts/payout-schedules.md) starts from the collections it can send instead, so its `amount` is their total less the fee. NGN 9,000 of collections makes a payout with an `amount` of `8950.00` NGN and a `total_debited` of `9000.00` NGN.

## How long a payout takes

We send a payout to the bank, mobile money network or wallet as soon as you create it. A scheduled payout is sent when its run happens. How long it then takes to arrive depends on the receiving bank, network or wallet, so Bachs does not promise an arrival time.

Three things can hold a payout before we send it:

* **Your first payout.** A first payout of more than USD 300 from a USD balance waits for a one-time check by our team. See [How you get paid](https://docs.bachs.io/for-you/payins-payouts.md#how-you-get-paid).
* **An unclear answer from the bank.** If we can't be sure whether the money left, the payout goes back to `pending` and the money stays held while our team checks. They then complete it or fail it. This stops a payout from being paid twice.
* **A crypto wallet that needs a closer look.** Each crypto payout's wallet is screened before we send it. If the screening flags it, the payout waits for our team.

You know it has arrived when its `status` is `completed`. `completed_at` records the time, and we send [`payout.paid`](https://docs.bachs.io/guides/webhooks/events/payout-paid). For a Nigerian bank, `session_id` then holds the NIP session ID the bank uses to trace the transfer. In the sandbox, a payout completes about two minutes after you create it.

## Accepted is not completed

A successful API response, or the dashboard's **Withdrawal started** screen, means the payout has started. It does not mean your bank account or wallet has the money yet.

A payout's `status` is one of these:

| Status | What your integration should do |
| - | - |
| `pending` | Keep tracking. |
| `processing` | Keep tracking. |
| `completed` | Record the payout as completed. |
| `failed` | Read `failure_reason`. The money is already back in your balance; see [When a payout fails](#when-a-payout-fails). |

To reconcile a period, use the dashboard's payout history or [List Payouts](https://docs.bachs.io/api-reference/payouts/list-payouts.md). API integrations can also retrieve and list payouts to catch up after a missed webhook.

## When a payout fails

A failed payout gives back everything it took, at the moment it fails. The amount goes back to the available balance it came from, and the fee goes back to the balance that paid it: yours, or your platform's when the platform pays the account's fees. You can pay out again straight away.

For example, an NGN 5,000 payout took NGN 5,050 from your NGN balance. When it fails, the full NGN 5,050 is back in your available NGN balance. A USD payout to a GBP bank account gives back US dollars, because dollars are what left.

You learn about it three ways: the payout's `status` becomes `failed`, with `failure_reason` and the time in `failed_at`; we send [`payout.failed`](https://docs.bachs.io/guides/webhooks/events/payout-failed), whose `error` gives the reason; and we email you, unless you turned off withdrawal emails. Your balance activity shows the money coming back. A scheduled payout's collections can be paid out again by a later run.

`failure_reason` says what went wrong and what to do:

| `failure_reason` begins | What to do |
| - | - |
| The recipient's bank account has reached its limit | Ask the recipient to raise their account's limit with their bank, or pay out to a different account. |
| The account number isn't valid for this bank | Check the account number, or save a new destination. |
| This bank can't receive instant (RTP) transfers | Change the US bank destination to ACH or Wire, then pay out again. |
| The address on this account is missing a postal code | Check the address on your account and on the destination, then pay out again. |
| We can't pay out to this bank right now | Pay out to an account at a different bank. |
| We can't send this amount by this payout method right now | Try a different amount, or a different kind of destination. |
| We can't pay out in this currency by this method right now | Pay out to a destination in another currency or by another method. |
| We couldn't send this payout. The recipient's bank account may have reached its limit | Check the account, then try again later. |
| We couldn't send this payout, followed by a colon and more detail | Correct what the detail names, then pay out again. |
| We couldn't send this payout, with no reason given | No reason was recorded. Contact [support](mailto:support@bachs.io) with the payout ID if you can't tell why. |

When our team fails a payout after a review, `failure_reason` carries their message instead.

## Recover from an uncertain request

If a confirmation fails or a request is cut off, you may not know whether the payout was created. It may exist even though you never saw a success response.

In the dashboard, check **Balances → Withdrawals** before you start another payout. If you still cannot tell what happened, contact [support](mailto:support@bachs.io).

After an API timeout or a `5xx` response:

1. Retrieve the payout if you have its ID. If you don't, look through recent payouts and match them against the reference and details you stored.
2. If the payout exists, track it rather than creating another.
3. If you still cannot tell, find out before you send another payout. Contact [support](mailto:support@bachs.io) if you cannot establish what happened.

Use one `Idempotency-Key` per intended payout, and send the same key when you retry that request. A new payout needs a new key. Idempotency stores successful responses; it does not promise that repeating a request after every kind of error can never create a duplicate.

## Connected accounts

When you act for a connected account, send its `X-Account-Id` on every call for its balance, destination and payout. Its `payouts` capability must be active, and the destination must belong to its account holder.

Funding a connected account with a transfer and paying out from that account are two separate operations. See [Connected account payouts](https://docs.bachs.io/connect/payouts.md) and [Onboarding requirements](https://docs.bachs.io/connect/requirements.md).

## Next steps

* [Create a payout](https://docs.bachs.io/guides/payouts/payout-using-api.md): save a destination, send a payout and track it, from the dashboard or the API.
* [Set up automatic payouts](https://docs.bachs.io/guides/payouts/payout-schedules.md): pay out settled collections on a schedule.
* [Payout currencies and methods](https://docs.bachs.io/guides/payouts/global-payouts.md): where you can pay out and the details each route needs.
* [Introducing Global Payouts on Bachs](https://bachs.io/blog/introducing-global-payouts) on the Bachs blog: what launched and who it is for.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.