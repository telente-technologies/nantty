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

# Handle disputes

> When a customer disputes a card payment with their bank, we record a dispute, take or hold the amount, charge a USD 15.00 fee and tell you. You have until the deadline to submit evidence.

## What is a dispute?

A dispute (also called a chargeback) occurs when a customer contacts their bank or card network to reverse a payment they made to you. The network then notifies us, and we create a dispute record against the original charge.

Disputes are initiated entirely by the customer and their bank. You cannot prevent one from being opened. What you can control is whether you respond with evidence, and the quality of that evidence determines whether the dispute is resolved in your favour or against you.

You can also [ask buyers to confirm card payments with their bank using 3D Secure](https://docs.bachs.io/guides/disputes/3d-secure.md).

To see how your disputes compare with each card network's limit, open [Payment health](https://docs.bachs.io/guides/account-health/payment-health.md).

***

## What happens to the money

Each stage below says what moves in your balance. The amounts are in the payment's settlement currency.

### When a dispute opens

Two things leave your balance:

* **The disputed amount.** For some card payments it is held in your balance as soon as the dispute opens. For others it is taken out of your balance when the card network takes the money back. Either way you cannot pay it out, and it comes back if you win.
* **The dispute fee**, USD 15.00, charged once. See [The dispute fee](#the-dispute-fee).

The fee, and an amount the card network takes back, can take your balance below zero. While any balance is below zero, you cannot withdraw or transfer.

**Example.** A customer disputes a USD 120.00 card payment. Your available balance drops by USD 135.00: USD 120.00 for the dispute and USD 15.00 for the fee.

* You win: the USD 120.00 comes back. The USD 15.00 fee does not.
* You lose: the USD 120.00 goes to the customer. No second fee is charged.

A disputed payment cannot be refunded unless you won the dispute, so the customer is never paid back twice. See [Disputed payments](https://docs.bachs.io/guides/refunds.md#disputed-payments).

### When you win (`won`)

The dispute was resolved in your favour. The disputed amount returns to your available balance. The dispute fee is not refunded.

### When you lose (`lost`)

The dispute was resolved against you. The disputed amount goes back to the customer. When the whole payment went back, the payment's status becomes `auto_refunded`. The dispute fee is not charged again, since it was charged when the dispute opened.

### When a dispute is closed (`closed`)

The dispute ended without a won or lost ruling, typically because the customer withdrew the claim or the network closed it for procedural reasons. Bachs reviews the case and releases any amount set aside. It is not released automatically, so contact [support@bachs.io](mailto:support@bachs.io) if you are waiting on it.

### When a dispute is prevented (`prevented`)

The customer's bank refunded the customer itself, before any ruling. The disputed amount goes back to the customer, the payment's status becomes `auto_refunded`, and nothing else is set aside. The dispute does not count toward your dispute rate.

### The dispute fee

Each dispute costs USD 15.00. It is charged once, as soon as we record the dispute, whatever its status, inquiries included. It is not charged again at the outcome, and it is not refunded when you win. See [Fees](https://docs.bachs.io/for-you/fees.md).

* **The fee is taken in the payment's settlement currency.** For a payment that settles in NGN, we convert USD 15.00 to NGN at the day's rate, with no markup. For example, at NGN 1,500.00 to USD 1.00, the fee is NGN 22,500.00.
* **There is no fee when the customer's bank refunded the customer itself.** That is a refund, not a chargeback. The payment shows `auto_refunded`.

***

## Inquiries and early warnings

**An inquiry** is a dispute that starts as a question from the customer's bank. It has `inquiry: true` and status `needs_response`, and you answer it the same way, before `response_deadline_at`. For some card payments an inquiry moves no money at all, but the dispute fee is still charged. If the bank goes on to open a full dispute, `inquiry` becomes `false` on the same dispute. An inquiry never counts toward your dispute rate.

**An early dispute warning** comes from the card network before any dispute exists. It sends [`dispute.alert.created`](https://docs.bachs.io/guides/webhooks/events/dispute-alert-created). A warning gives you a window to resolve the issue with the customer directly, often by issuing a refund, before it becomes a dispute. The warned amount is held in your balance, unless the customer has already been refunded. A warning does not block a refund: refunding releases the hold first.

An early dispute warning has its own fee, charged once per payment. If a warned payment goes on to become a dispute, both fees apply. See [Fees](https://docs.bachs.io/for-you/fees.md). Treat a warning with the same urgency as a dispute.

***

## Dispute reasons

The `reason` field says why the customer disputed the payment. It is always one of the values below. A reason we do not recognise arrives as `other`.

| Reason | What the customer or their bank says |
| - | - |
| `fraudulent` | The customer did not authorise the payment. This is the most common reason and the hardest to win without strong evidence. |
| `unrecognized` | The customer does not recognise the payment on their statement. |
| `declined_authorization` | The payment went through without a valid approval from the card issuer. |
| `product_not_received` | The product or service was not delivered. |
| `product_unacceptable` | The product arrived but was significantly different from what was described. |
| `subscription_canceled` | The customer cancelled their subscription but was still charged. |
| `credit_not_processed` | A refund was promised but not issued. |
| `duplicate` | The customer was charged more than once for the same purchase. |
| `processing_error` | The payment was processed wrongly, for example with the wrong amount or currency. |
| `documentation_request` | The bank wants records about the payment, such as a receipt. |
| `bank_cannot_process` | The customer's bank could not process the payment. |
| `other` | Any other reason. |

Two more fields give the card network's own words:

* `network_reason_code` is the code the card network used, such as `10.4` on Visa or `4837` on Mastercard.
* `reason_description` names it in words, with the network and code, such as "Other Fraud-Card Absent Environment (Visa 10.4)". It is `null` when we do not know the code.

The reason decides which evidence matters most. See [What makes a strong response](#what-makes-a-strong-response) below.

***

## Timeline

Count the days from the moment we record the dispute (`created_at`).

| When | What happens | Your money |
| - | - | - |
| Day 0 | Status `needs_response`. We send [`dispute.created`](https://docs.bachs.io/guides/webhooks/events/dispute-created) and email the account, with a subject that starts "Dispute raised on your account". | The disputed amount is held or taken, and the USD 15.00 fee is charged. |
| Day 5, then every 5 days | While the status is still `needs_response` and the deadline has not passed, we email a reminder with a subject that starts "Reminder: a dispute still needs your response". | No change. |
| Before `response_deadline_at` | You submit evidence. It is locked, and the status becomes `under_review` while the network reviews it. | No change. |
| The outcome | Status `won` or `lost`. We send [`dispute.updated`](https://docs.bachs.io/guides/webhooks/events/dispute-updated), then [`dispute.won`](https://docs.bachs.io/guides/webhooks/events/dispute-won) or [`dispute.lost`](https://docs.bachs.io/guides/webhooks/events/dispute-lost). | Won: the disputed amount comes back. Lost: it goes to the customer. The fee stays charged. |

The first email goes to your account's contact email. The reminders go to the account owner's email, or to the contact email when there is no owner. We do not email a connected account about its disputes. Its platform hears through the webhook events. See [Refunds and disputes](https://docs.bachs.io/connect/refunds-and-disputes.md).

### Response deadlines

Every dispute has a `response_deadline_at` timestamp, in UTC. This is the hard deadline by which you must call [Submit Dispute](https://docs.bachs.io/api-reference/disputes/submit-dispute.md). Saving or submitting evidence after the deadline returns `410` with `error_code: DEADLINE_PASSED`, and your evidence is not accepted.

The card network sets the deadline, and it differs from one dispute to the next. Read it from the dispute and build alerting around it. Do not rely on checking disputes manually.

The deadline can also move earlier after a dispute is created. If this happens, we update `response_deadline_at` on the dispute. No webhook is sent when it moves, so read it again with [Get Dispute](https://docs.bachs.io/api-reference/disputes/get-dispute.md) rather than caching it.

> [!WARNING]
>
> Missing the `response_deadline_at` window means the network will not accept
> any further evidence for that dispute. Make sure you have monitoring and
> alerts in place so you never miss this deadline.

***

## What makes a strong response

The evidence you submit should directly address the reason for the dispute. A submission with no evidence, or evidence that does not speak to the stated reason, is unlikely to succeed.

**For `fraudulent` disputes:**

* Proof of delivery or service fulfilment
* IP address and device data from checkout (include in `notes`)
* Signed agreements or terms acceptance records
* Prior non-disputed charges from the same customer

**For `product_not_received` disputes:**

* Delivery confirmation, tracking numbers, or access logs
* The date the product or service was provided (`service_date`)
* Communication with the customer confirming receipt

**For `subscription_canceled` disputes:**

* Your cancellation policy as it was presented to the customer at purchase (`cancellation_policy_disclosure`)
* Proof that the cancellation was not received or processed before the billing date

**For `credit_not_processed` disputes:**

* Your refund policy (`refund_policy_disclosure`)
* Explanation of why a refund was not issued (`refund_refusal_explanation`)
* Any communication with the customer about the refund request

**For all disputes:**

* The customer's name and email (`customer_name`, `customer_email_address`)
* Their billing address (`billing_address`)
* A clear product or service description (`product_description`)

> [!NOTE]
>
> When we have them on file, `customer_email_address`, `customer_name`, and `billing_address` arrive already filled in from the customer record attached to the disputed charge. See [Update Dispute Evidence](https://docs.bachs.io/api-reference/disputes/update-dispute-evidence.md). They're ordinary editable evidence: review them and overwrite or clear any of them like any other field before you submit.

Upload supporting documents (receipts, screenshots, email threads, signed agreements) via [Upload Dispute Document](https://docs.bachs.io/api-reference/disputes/upload-dispute-document.md) and attach them using `customer_communication_attachment_id`, `cancellation_policy_attachment_id`, `refund_policy_attachment_id`, or `uncategorized_attachment_id`.

***

## How it works

**1. Dispute is created**

We receive the dispute and create a record with status `needs_response`.

**2. You are notified**

We send a [`dispute.created`](https://docs.bachs.io/guides/webhooks/events/dispute-created) webhook event and
email your account's contact address. A connected account gets the event but no email.

**3. Retrieve dispute details**

Call [Get Dispute](https://docs.bachs.io/api-reference/disputes/get-dispute.md) to review reason, amount,
and deadline.

**4. Optionally upload supporting documents**

Use [Upload Dispute Document](https://docs.bachs.io/api-reference/disputes/upload-dispute-document.md) and
collect `document_id` references.

**5. Save evidence draft**

Send text and document references with [Update Dispute
Evidence](https://docs.bachs.io/api-reference/disputes/update-dispute-evidence.md). You can update multiple
times before submit.

**6. Submit final evidence**

Call [Submit Dispute](https://docs.bachs.io/api-reference/disputes/submit-dispute.md) to lock and submit
your evidence.

**7. Track final outcome**

Dispute moves to `under_review`, then resolves to `won`, `lost`, or
`closed`. Listen for [`dispute.won`](https://docs.bachs.io/guides/webhooks/events/dispute-won) and
[`dispute.lost`](https://docs.bachs.io/guides/webhooks/events/dispute-lost), or read the status with
[Get Dispute](https://docs.bachs.io/api-reference/disputes/get-dispute.md).

***

## Dispute statuses

| Status | Description |
| - | - |
| `needs_response` | A dispute has been opened and is awaiting your evidence. `is_response_editable` is `true`. Includes inquiries (`inquiry: true`). |
| `under_review` | You have submitted evidence and the dispute is being reviewed. `is_response_editable` is `false`. |
| `won` | The dispute was resolved in your favour. The disputed amount returns to your available balance. |
| `lost` | The dispute was resolved against you. The disputed amount has gone back to the customer. |
| `closed` | The dispute was closed without a ruling, for example because the customer withdrew it. |
| `prevented` | The customer's bank refunded the customer itself, before any ruling. It does not count toward your dispute rate, and no dispute fee is charged. |

***

## Prerequisites

* An API key with `disputes:read` to read disputes and `disputes:write` to upload documents, save evidence and submit. See [Permissions](https://docs.bachs.io/api-reference/permissions.md).
* To act on a connected account's disputes, send its ID in the `X-Account-Id` header. See [Acting as an account](https://docs.bachs.io/connect/reference/fields.md#act-as-an-account).
* An endpoint subscribed to [dispute.created](https://docs.bachs.io/guides/webhooks/events/dispute-created.md), [dispute.updated](https://docs.bachs.io/guides/webhooks/events/dispute-updated.md), [dispute.won](https://docs.bachs.io/guides/webhooks/events/dispute-won.md), [dispute.lost](https://docs.bachs.io/guides/webhooks/events/dispute-lost.md) and [dispute.alert.created](https://docs.bachs.io/guides/webhooks/events/dispute-alert-created.md) if you want to learn about a dispute as it happens rather than by polling [List Disputes](https://docs.bachs.io/api-reference/disputes/list-disputes.md).

***

## Learning about a dispute programmatically

Besides polling with [Get Dispute](https://docs.bachs.io/api-reference/disputes/get-dispute.md), a dispute sends events, so you can react without polling:

| Event | When |
| - | - |
| [`dispute.created`](https://docs.bachs.io/guides/webhooks/events/dispute-created) | A new dispute is recorded. |
| [`dispute.updated`](https://docs.bachs.io/guides/webhooks/events/dispute-updated) | The card network changes the dispute's `status`. Submitting evidence moves it to `under_review` without this event. |
| [`dispute.won`](https://docs.bachs.io/guides/webhooks/events/dispute-won) | The status becomes `won`. Sent after `dispute.updated`. |
| [`dispute.lost`](https://docs.bachs.io/guides/webhooks/events/dispute-lost) | The status becomes `lost`. Sent after `dispute.updated`. |

A dispute that arrives already decided sends `dispute.created`, then `dispute.won` or `dispute.lost`. A dispute that ends as `closed` or `prevented` sends neither `dispute.won` nor `dispute.lost`, only `dispute.updated`.

No event is sent when you save or submit evidence, when `response_deadline_at` moves, or when an inquiry becomes a full dispute and its status stays `needs_response`. Read the dispute with [Get Dispute](https://docs.bachs.io/api-reference/disputes/get-dispute.md) for those.

The account the dispute belongs to receives these events on endpoints with `event_source` `account` or `all`. A platform receives them for its connected accounts on `connect` or `all`. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).

***

> [!NOTE]
>
> **Important constraints**
>
> * Evidence can only be saved or updated while `is_response_editable` is `true`. Once you call [Submit Dispute](https://docs.bachs.io/api-reference/disputes/submit-dispute.md), `is_response_editable` becomes `false` and the evidence is locked.
> * Saving or submitting evidence after `response_deadline_at` returns `410 DEADLINE_PASSED`. If the dispute is already locked, you get `409 DISPUTE_NOT_EDITABLE` instead. Monitor the deadline and set alerts.
> * The deadline can move earlier after a dispute is opened. Re-check `response_deadline_at` on the dispute record rather than caching it.
> * Document uploads accept PDF, JPEG, PNG, and GIF files up to 10 MB each.

***

## In this section

* [List Disputes](https://docs.bachs.io/api-reference/disputes/list-disputes.md)
* [Get Dispute](https://docs.bachs.io/api-reference/disputes/get-dispute.md)
* [Upload Dispute Document](https://docs.bachs.io/api-reference/disputes/upload-dispute-document.md)
* [Update Dispute Evidence](https://docs.bachs.io/api-reference/disputes/update-dispute-evidence.md)
* [Submit Dispute](https://docs.bachs.io/api-reference/disputes/submit-dispute.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.