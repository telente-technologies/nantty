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

> When a customer files a chargeback or payment dispute through their card network or payment provider, we create a dispute record in your account and email the account owner. You have a limited window to submit evidence countering the claim before the deadline passes.

## What is a dispute?

A dispute (also called a chargeback) occurs when a customer contacts their bank or card network to reverse a payment they made to you. The network then notifies us, and we create a dispute record against the original charge.

Disputes are initiated entirely by the customer and their bank. You cannot prevent one from being opened. What you can control is whether you respond with evidence, and the quality of that evidence determines whether the dispute is resolved in your favour or against you.

You can also [ask buyers to confirm card payments with their bank using 3D Secure](https://docs.bachs.io/guides/disputes/3d-secure.md).

To see how your disputes compare with each card network's limit, open [Payment health](https://docs.bachs.io/guides/account-health/payment-health.md).

***

## Financial impact

Understanding what happens to your money at each stage is critical.

### When a dispute is created

The disputed amount is taken out of your available balance and set aside until the dispute is resolved, so you cannot pay it out in the meantime. A flat \$15 dispute fee is deducted at the same time, whatever the outcome.

### When you win (`won`)

The dispute was resolved in your favour. The amount set aside returns to your available balance. The dispute fee charged when the dispute was created is not refunded.

### When you lose (`lost`)

The dispute was resolved against you. The amount set aside goes back to the customer. The dispute fee is not charged again, since it was deducted when the dispute was created.

### When a dispute is closed (`closed`)

The dispute ended without a won or lost ruling, typically because the customer withdrew the claim or the network closed it for procedural reasons. Bachs reviews the case and releases any amount set aside. It is not released automatically, so contact [support@bachs.io](mailto:support@bachs.io) if you are waiting on it.

### When a dispute is prevented (`prevented`)

The customer was refunded before any ruling. The refund moves the money, nothing else is set aside, and the dispute does not count toward your dispute rate.

### Dispute fees

Each dispute costs a flat \$15, deducted as soon as the dispute is created, whether it is later won or lost. It is not charged again at resolution and is not refunded on a win. See [Fees](https://docs.bachs.io/for-you/fees.md).

***

## Warning disputes

Some card networks send an **early dispute warning** before a customer files a formal chargeback. A warning gives you a window to resolve the issue with the customer directly, often by issuing a refund, before it becomes a dispute.

An early dispute warning has its own fee, charged once per payment. If a warned payment goes on to become a dispute, both fees apply. See [Fees](https://docs.bachs.io/for-you/fees.md). Treat a warning with the same urgency as a dispute.

***

## Dispute reason codes

The `reason` field on a dispute reflects the reason code the customer gave when filing. Common reasons include:

| Reason | What it typically means |
| - | - |
| `fraudulent` | The customer claims they did not authorise the payment. This is the most common and hardest to win without strong evidence. |
| `product_not_received` | The customer claims the product or service was not delivered. |
| `product_unacceptable` | The customer received the product but claims it was significantly different from what was described. |
| `duplicate` | The customer believes they were charged more than once for the same purchase. |
| `subscription_cancelled` | The customer claims they cancelled their subscription but were still charged. |
| `credit_not_processed` | The customer claims a refund was promised but not issued. |
| `unrecognized` | The customer does not recognise the charge on their statement. |

The reason code determines what evidence is most relevant to your response. See [What Makes a Strong Response](#what-makes-a-strong-response) below.

***

## Response deadlines

Every dispute has a `response_deadline_at` timestamp. This is the hard deadline by which you must call [Submit Dispute](https://docs.bachs.io/api-reference/disputes/submit-dispute.md). Saving or submitting evidence after the deadline returns `410` with `error_code: DEADLINE_PASSED`, and your evidence is not accepted.

Deadlines are set by the payment network and are typically 7–21 days from when the dispute is opened, though this varies. Build alerting around the `response_deadline_at` field. Do not rely on checking disputes manually.

The deadline can also move earlier after a dispute is created. If this happens, we will update the `response_deadline_at` field on the dispute record.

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

**For `subscription_cancelled` disputes:**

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

**2. Owner notified**

We email the account owner's contact address, and emit a [`dispute.created`](https://docs.bachs.io/guides/webhooks/events/dispute-created)
webhook event.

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
`closed`. Check the outcome with [Get Dispute](https://docs.bachs.io/api-reference/disputes/get-dispute.md).

***

## Dispute statuses

| Status | Description |
| - | - |
| `needs_response` | A dispute has been opened and is awaiting your evidence. `is_response_editable` is `true`. Includes warning disputes. |
| `under_review` | You have submitted evidence and the dispute is being reviewed. `is_response_editable` is `false`. |
| `won` | The dispute was resolved in your favour. The amount set aside returns to your available balance. |
| `lost` | The dispute was resolved against you. The amount set aside has gone back to the customer. |
| `closed` | The dispute was closed without a ruling, for example because the customer withdrew it. |
| `prevented` | The customer was refunded before any ruling. It does not count toward your dispute rate. |

***

## Prerequisites

* An API key with `disputes:read` to read disputes and `disputes:write` to upload documents, save evidence and submit. See [Permissions](https://docs.bachs.io/api-reference/permissions.md).
* To act on a connected account's disputes, send its ID in the `X-Account-Id` header. See [Acting as an account](https://docs.bachs.io/connect/reference/fields.md#act-as-an-account).
* An endpoint subscribed to [dispute.created](https://docs.bachs.io/guides/webhooks/events/dispute-created.md) and [dispute.updated](https://docs.bachs.io/guides/webhooks/events/dispute-updated.md) if you want to learn about a dispute as it happens rather than by polling [List Disputes](https://docs.bachs.io/api-reference/disputes/list-disputes.md).

***

## Learning about a dispute programmatically

Besides polling with [Get Dispute](https://docs.bachs.io/api-reference/disputes/get-dispute.md), a dispute sends [`dispute.created`](https://docs.bachs.io/guides/webhooks/events/dispute-created) when it opens and [`dispute.updated`](https://docs.bachs.io/guides/webhooks/events/dispute-updated) when the network changes its status, so you can react without polling. Saving or submitting evidence does not send `dispute.updated`.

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