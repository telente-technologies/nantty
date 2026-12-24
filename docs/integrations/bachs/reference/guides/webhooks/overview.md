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

# Set up webhooks

> Receive real-time notifications when payment or withdrawal state changes. No polling required.

Webhooks let Bachs push event notifications to your server the moment something happens: when a payment completes, a withdrawal fails, or a charge is disputed. You configure an endpoint URL and choose which events to subscribe to. We handle the delivery.

## Which event to listen for

| You want to know | Listen for |
| - | - |
| A payment succeeded | [`collection.succeeded`](https://docs.bachs.io/guides/webhooks/events/collection-succeeded). It is sent for every successful payment: a checkout, a payment link, a charge you created through the API, or a virtual account deposit. Fulfil the order on this event. |
| A payment failed or expired | [`collection.failed`](https://docs.bachs.io/guides/webhooks/events/collection-failed) |
| A customer finished a checkout | [`checkout.completed`](https://docs.bachs.io/guides/webhooks/events/checkout-completed). It is also sent for a free checkout that collected no money, so check `data.payment_status` before you treat it as paid. |
| A payout arrived | [`payout.paid`](https://docs.bachs.io/guides/webhooks/events/payout-paid) |
| A payout failed | [`payout.failed`](https://docs.bachs.io/guides/webhooks/events/payout-failed). The amount and the fee are already back in the balance. |

To try these before you go live, see [Test webhooks in the sandbox](https://docs.bachs.io/integrate/sandbox.md#test-webhooks).

***

## Prerequisites

* A publicly reachable HTTPS endpoint on your server ready to accept `POST` requests.
* Access to your Bachs developer portal.

> [!TIP]
>
> Still building and have nothing deployed? [Test webhooks locally](https://docs.bachs.io/developer-portal/local-testing.md) forwards sandbox events to a port on your machine, so you can write and debug your handler before you have a public URL.

***

## Setup

You can manage webhook endpoints two ways: from the dashboard (below), or with the [Webhook Endpoint API](https://docs.bachs.io/api-reference/webhooks/object.md) using an API key that has the `webhooks:write` scope. Both create the same endpoints with the same signing secrets.

> [!NOTE]
>
> In the dashboard, your role needs permission to manage webhooks. You need it to add, edit, enable, disable or delete an endpoint, to see or rotate its signing secret, and to resend events. The Owner, Super Admin and Developer roles have it by default. The Finance and Customer Support roles do not. API keys use [permissions](https://docs.bachs.io/api-reference/permissions.md) instead: `webhooks:write` for changes, and `webhooks:read` to read endpoints and signing secrets.

**1. Open the Developer Portal**

From your dashboard, click **Developer Portal** at the bottom left of the sidebar.

*Image: The dashboard sidebar with Developer Portal highlighted at the bottom, above Documentation and Contact Support.*

**2. Go to Webhooks**

In the developer portal, navigate to the **Webhooks** section.

*Image: The Developer portal's Webhook tab: Add destination above the list of endpoints with their status, the events they listen to, activity and error rate.*

**3. Create a new endpoint**

Click **Add destination** and enter the HTTPS URL where Bachs should deliver events. Every new endpoint gets a signing secret, which Bachs uses to sign each delivery so you can check it really came from Bachs.

*Image: The Create Webhook form: endpoint URL, name and event checkboxes, beside a summary of the configuration and the selected events.*

> [!NOTE]
>
> All webhook deliveries include an `X-Bachs-Signature` header. Validate it against the raw request body before processing the payload.

**4. Select events**

Choose the events you want to receive. You can subscribe to payment events, withdrawal events, or both. Only the events you select will be delivered to your endpoint.

| Category | Events |
| - | - |
| **Checkout** | `checkout.completed`, `checkout.expired` |
| **Payments** | `collection.succeeded`, `collection.failed`, `collection.underpaid` |
| **Payment methods** | `payment_method.saved` |
| **Subscriptions** | `customer.subscription.created`, `customer.subscription.updated`, `customer.subscription.deleted` |
| **Invoices** | `invoice.created`, `invoice.paid`, `invoice.payment_failed` |
| **Withdrawals** | `payout.created`, `payout.paid`, `payout.failed` |
| **Balances** | `balance_alert.triggered` |
| **Payout destinations** | `payout_destination.approved`, `payout_destination.rejected` |
| **Refunds** | `refund.created`, `refund.paid`, `refund.failed` |
| **Disputes** | `dispute.created`, `dispute.updated`, `dispute.won`, `dispute.lost`, `dispute.alert.created` |
| **Resolution cases** | `resolution_case.created`, `resolution_case.updated`, `resolution_case.closed` |
| **Conversions** | `conversion.completed`, `conversion.failed` |
| **Customers** | `customer.created`, `customer.updated` |

Once you save, your endpoint is live and will start receiving events immediately.

***

## Verifying your webhooks

Every webhook delivery is signed. Before processing any payload, verify the signature to confirm the request came from Bachs.

### Retrieve your signing secret

Each endpoint has an auto-generated signing secret. To find it:

**1. Open the Developer Portal and go to Webhooks**

Navigate to the **Webhooks** section in the developer portal.

*Image: The Developer portal's Webhook tab: Add destination above the list of endpoints with their status, the events they listen to, activity and error rate.*

**2. Open your endpoint**

Click on the endpoint you want to verify deliveries for.

*Image: A webhook endpoint's details: its name, URL, subscribed events, creation date and masked signing secret, with Rotate secret.*

**3. Copy the signing secret**

The signing secret is displayed on the endpoint detail page. Copy it and store it securely in your environment variables.

*Image: The Signing secret field on a webhook endpoint, masked, with copy and reveal buttons.*

### How the signature works

Each delivery includes these headers:

| Header | Value |
| - | - |
| `X-Bachs-Timestamp` | Unix timestamp (seconds) of when the event was sent |
| `X-Bachs-Signature` | HMAC-SHA256 hex digest of `"{timestamp}.{raw_body}"` |
| `X-Bachs-Signature-V2` | `t={timestamp},v1={signature}`. The same digest, with the scheme named and the timestamp carried inline. Repeats `v1=` once per currently valid secret. |

To verify, reconstruct the signed message using the timestamp and the raw request body, compute the HMAC-SHA256 using your secret, and compare it to the signature.

> [!TIP]
>
> **Prefer `X-Bachs-Signature-V2` for new integrations.** It carries the same digest, so the algorithm you implement is identical. It also names the scheme (`v1=`), which lets us introduce a new one later without breaking your verifier, and it can carry more than one signature, which is what makes [rotating a secret](#rotating-a-signing-secret) safe. `X-Bachs-Signature` continues to be sent and is not going away without notice.

When verifying `X-Bachs-Signature-V2`, split on `,`, take the `t=` value as the timestamp, and accept the delivery if **any** `v1=` value matches what you computed. Comparing against only the first one will fail during a rotation.

```python theme={"dark"}
def verify_v2(header: str, raw_body: bytes, secret: str, tolerance: int = 300) -> bool:
    parts = dict(p.split("=", 1) for p in header.split(",") if "=" in p)
    timestamp = int(parts["t"])
    if abs(time.time() - timestamp) > tolerance:
        return False  # too old; likely a replay

    signatures = [v for k, v in (p.split("=", 1) for p in header.split(",")) if k == "v1"]
    expected = hmac.new(
        secret.encode(), f"{timestamp}.".encode() + raw_body, hashlib.sha256
    ).hexdigest()
    return any(hmac.compare_digest(expected, s) for s in signatures)
```

### Rotating a signing secret

Rotating adds a new secret and keeps the previous one valid for 24 hours. During that window every delivery is signed with **both**, so traffic keeps verifying while you deploy:

1. Rotate the secret and store the new value returned to you.
2. Deploy it. Until you do, the old secret still matches.
3. The old secret stops signing when the window closes.

If a secret is compromised and you need the old one dead immediately, rotate with a zero-hour overlap, but any endpoint still using the old secret will start rejecting deliveries at once.

> [!WARNING]
>
> Always read the raw request body before JSON parsing. Parsing the body first and re-serializing it can alter whitespace and byte order, which will break signature verification.

### Verification examples

On a Node.js or Python server, use the SDK: [`webhooks.constructEvent`](https://docs.bachs.io/sdks/node#verify-webhooks) in Node.js and [`webhooks.construct_event`](https://docs.bachs.io/sdks/python#verify-webhooks) in Python check the V2 signature, the timestamp and every `v1` value for you. The other examples show the check by hand.

```ts Node.js SDK theme={"dark"}
import { webhooks, BachsWebhookError } from "@bachs/sdk";

// Inside your webhook route. rawBody is the body as a string or bytes, before JSON parsing.
let event;
try {
  event = webhooks.constructEvent(rawBody, request.headers, process.env.BACHS_WEBHOOK_SECRET);
} catch (err) {
  if (err instanceof BachsWebhookError) {
    return new Response("Invalid signature", { status: 400 });
  }
  throw err;
}
// Record event.id, then handle event.type
```

```python Python SDK theme={"dark"}
import os
from bachs import BachsWebhookError, webhooks

# Inside your webhook route. raw_body is the body as bytes, before JSON parsing.
try:
    event = webhooks.construct_event(raw_body, request.headers, os.environ["BACHS_WEBHOOK_SECRET"])
except BachsWebhookError:
    return Response("Invalid signature", status_code=400)
# Record event.id, then handle event.type
```

```python Python (by hand) theme={"dark"}
import hashlib
import hmac
import time

def verify_bachs_signature(
    raw_body: bytes,
    secret: str,
    timestamp_header: str,
    signature_header: str,
    tolerance_seconds: int = 300,
) -> bool:
    # Reject stale deliveries
    timestamp = int(timestamp_header)
    if abs(time.time() - timestamp) > tolerance_seconds:
        return False

    message = f"{timestamp}.{raw_body.decode('utf-8')}"
    expected = hmac.new(
        secret.encode(), message.encode("utf-8"), hashlib.sha256
    ).hexdigest()

    return hmac.compare_digest(expected, signature_header)
```

```javascript Node.js (by hand) theme={"dark"}
const crypto = require("crypto");

function verifyBachsSignature(
  rawBody,
  secret,
  timestampHeader,
  signatureHeader,
  toleranceSeconds = 300
) {
  const timestamp = parseInt(timestampHeader, 10);

  // Reject stale deliveries
  if (Math.abs(Date.now() / 1000 - timestamp) > toleranceSeconds) {
    return false;
  }

  const message = `${timestamp}.${rawBody}`;
  const expected = crypto
    .createHmac("sha256", secret)
    .update(message, "utf8")
    .digest("hex");

  return crypto.timingSafeEqual(
    Buffer.from(expected),
    Buffer.from(signatureHeader)
  );
}
```

```java Java theme={"dark"}
import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.time.Instant;

public class BachsWebhookVerifier {

    public static boolean verify(
        String rawBody,
        String secret,
        String timestampHeader,
        String signatureHeader,
        int toleranceSeconds
    ) throws Exception {
        long timestamp = Long.parseLong(timestampHeader);

        // Reject stale deliveries
        if (Math.abs(Instant.now().getEpochSecond() - timestamp) > toleranceSeconds) {
            return false;
        }

        String message = timestamp + "." + rawBody;

        Mac mac = Mac.getInstance("HmacSHA256");
        mac.init(new SecretKeySpec(secret.getBytes(StandardCharsets.UTF_8), "HmacSHA256"));
        byte[] hashBytes = mac.doFinal(message.getBytes(StandardCharsets.UTF_8));

        StringBuilder hex = new StringBuilder();
        for (byte b : hashBytes) {
            hex.append(String.format("%02x", b));
        }
        String expected = hex.toString();

        return MessageDigest.isEqual(
            expected.getBytes(StandardCharsets.UTF_8),
            signatureHeader.getBytes(StandardCharsets.UTF_8)
        );
    }
}
```

***

## Receiving events

Every webhook delivery is a `POST` request with a JSON body. The envelope looks like this:

```json theme={"dark"}
{
  "id": "evt_3ab4e0d5d27445cf8a52ab3d8cb8f0b1",
  "type": "collection.succeeded",
  "created_at": "2026-02-22T16:20:00.123456+00:00",
  "organization_id": "acct_7KpQ2mNv4XbR9dLc",
  "data": {}
}
```

Use the `id` field to deduplicate deliveries. We guarantee at-least-once delivery, so the same event may arrive more than once.

`organization_id` is the Bachs account the event belongs to. It is usually your own account. On a platform, an event from a connected account carries that account's id instead. See [Connect events](#connect-events).

> [!WARNING]
>
> **Ignore fields you don't recognise.** We may add new fields to the envelope or to `data` at any time, and we treat that as a backwards-compatible change. Parse leniently: read the fields you need and ignore the rest. Strict deserialization that rejects unknown fields will start failing when a field is added. That includes Go's `DisallowUnknownFields`, Pydantic's `extra="forbid"`, and schema validation in front of your handler. Removing a field or changing the meaning of an existing one is a breaking change, and we will not do it silently.

### Responding to deliveries

Return `400` only for a delivery you reject, such as one with an invalid signature. If your own processing fails, for example a database write, return a `5xx` so the delivery is retried. See [Retries](#retries) for which responses are retried, and when.

Events are not guaranteed to arrive in the order they happened, and a retried event can arrive after a newer one. Before you overwrite stored state, check that the event is not older than the state you already have, for example by comparing `created_at`.

***

## Retries

A delivery succeeds when your endpoint returns any `2xx` status within 10 seconds. Anything else is a failed try. What we do next depends on how it failed:

| Your endpoint | What we do |
| - | - |
| Times out, cannot be reached, or returns a `5xx` | Try again |
| Returns `408` or `429` | Try again |
| Returns any other `4xx`, such as `400` or `401` | Stop. We treat it as a refusal, so trying again would not help. |
| Returns a redirect (`3xx`) | Stop. We do not follow redirects, so register the final URL. |

Each delivery gets up to 5 tries: the first one, then retries about 1 minute, 5 minutes, 15 minutes and 1 hour after each failed try. The last try comes about 80 minutes after the first. After the fifth failure we stop. To send the event again, [resend or replay it](https://docs.bachs.io/guides/webhooks/replay-events.md).

A resend or a replay is a single try. We do not retry it.

> [!TIP]
>
> Return a `2xx` as soon as you have stored the event, and do the slow work after that. A handler that takes longer than 10 seconds counts as failed, even if it finishes the work.

***

## When an endpoint keeps failing

If every delivery to an endpoint fails for days, we warn you and then turn the endpoint off. This is what happens:

1. **After 24 hours of failures**, we email the account owner and admins. The email names the endpoint, says when it started failing, and gives the date we will turn it off.
2. **After 72 hours of failures, and at least 48 hours after that email**, we turn the endpoint off and email the account owner and admins again. On the [endpoint](https://docs.bachs.io/api-reference/webhooks/object.md), `enabled` becomes `false`, `disabled_at` is set, and `disabled_reason` is `consecutive_failures`.

"Failures" means every delivery failed, with no success in between. One successful delivery resets the count. Every failed try counts, including the ones we do not retry, such as a `401`.

You always get the full 48 hours after the warning, even when the endpoint has already been failing for 72 hours. We only check the times when a delivery fails, so an endpoint that receives no events in that window stays on.

### While an endpoint is off

* We send it no new events.
* Retries that were already waiting stop.
* Events that happen while it is off are not sent later, even after you turn it back on. They are still recorded on your account, so you can resend them.

### Turn it back on

Fix the cause first: check that the URL is reachable and returns a `2xx`. If it still fails after you turn it on, the 24-hour count starts again from the next failure.

> [tab] Dashboard
>
> Open the endpoint from **Webhooks** in the developer portal. An endpoint we turned off shows a notice with the date we turned it off. Click **Enable endpoint** on the notice, or turn on the **Enabled** switch.
>
> *Image: The webhook endpoint list with Enabled, Disabled and Disabled automatically statuses, and an endpoint Bachs turned off, with its notice and the Enable endpoint button.*
>
> The endpoint list shows each endpoint's status: **Enabled**, **Disabled**, or **Disabled automatically** when we turned it off.

> [tab] API
>
> Send `enabled: true` to [Update a webhook endpoint](https://docs.bachs.io/api-reference/webhooks/update-a-webhook-endpoint.md).
>
> ```bash Turn an endpoint back on theme={"dark"}
> curl -X PATCH https://sandbox-api.bachs.io/v1/webhooks/endpoints/whe_a1e823c073ab743ce5969ceef2db4d42 \
>   -H "Authorization: Bearer $BACHS_API_KEY" \
>   -H "Content-Type: application/json" \
>   -d '{ "enabled": true }'
> ```
>
> ```json Response theme={"dark"}
> {
>   "endpoint_id": "whe_a1e823c073ab743ce5969ceef2db4d42",
>   "name": "Production events",
>   "url": "https://api.example.com/webhooks/bachs",
>   "enabled": true,
>   "disabled_at": null,
>   "disabled_reason": null,
>   "event_types": ["collection.succeeded", "collection.failed"],
>   "event_source": "account",
>   "created_at": "2026-03-09T10:00:00.000Z",
>   "updated_at": "2026-03-13T08:41:20.000Z"
> }
> ```

Turning an endpoint on clears its failure history, `disabled_at` and `disabled_reason`.

Then send the events it missed. [List your events](https://docs.bachs.io/api-reference/webhooks/list-webhook-events.md), keep the ones created after `disabled_at` whose type the endpoint subscribes to, and [resend each one to the endpoint](https://docs.bachs.io/api-reference/webhooks/resend-an-event-to-an-endpoint.md). Your handler should already ignore an event `id` it has seen, so a duplicate does no harm.

> [!WARNING]
>
> Note `disabled_at` before you turn the endpoint back on. Turning it on sets `disabled_at` to `null`, and you need it to know which events to resend.

### Turn an endpoint off yourself

Send `{ "enabled": false }` to [Update a webhook endpoint](https://docs.bachs.io/api-reference/webhooks/update-a-webhook-endpoint.md), or turn off the **Enabled** switch on the endpoint page in the dashboard and confirm.

*Image: The Enabled switch, turned on, at the top of a webhook endpoint's details.*

The rules in [While an endpoint is off](#while-an-endpoint-is-off) apply. We do not email you, and `disabled_at` and `disabled_reason` stay `null`, so you can tell your choice from ours.

***

## Connect events

If you run a [Connect](https://docs.bachs.io/connect/overview.md) platform, an endpoint can also receive events that happened on your connected accounts. Each endpoint carries an `event_source`:

| `event_source` | Receives |
| - | - |
| `account` | Your own account's events only. The default. |
| `connect` | Your connected accounts' events only. |
| `all` | Both. |

> [!WARNING]
>
> An endpoint created without setting `event_source` receives nothing about your connected accounts. Set it explicitly when you want Connect events.

So `event_source: "all"` is enough to hear from every connected account, with two conditions:

* **Create the endpoint on your platform,** without `X-Account-Id`. An endpoint made with `X-Account-Id` belongs to that connected account and hears only its events.
* **List every event you want in `event_types`.** `event_source` decides whose events reach the endpoint. `event_types` decides which ones.

An event happens on one account, its origin. The origin's own endpoints receive it on `account` or `all`, and the origin's parent receives it on `connect` or `all`. Delivery walks up one level and no further, so an event never reaches a sibling account.

On an event from a connected account, `organization_id` is that connected account rather than your platform, and a top-level `account` field carries the same id. Read the account from the payload rather than assuming the event belongs to the account you authenticated as.

```json theme={"dark"}
{
  "id": "evt_1a2b3c4d5e6f7g8h",
  "type": "capability.updated",
  "created_at": "2026-08-07T11:06:41.204000+00:00",
  "organization_id": "acct_3Wq8ZfT1yHnJ5sVe",
  "account": "acct_3Wq8ZfT1yHnJ5sVe",
  "data": { "account": "acct_3Wq8ZfT1yHnJ5sVe", "capability": "payouts", "status": "active", "requested": true }
}
```

> [!TIP]
>
> `account` is absent on your own account's events, so its presence tells you an event came from a connected account.

***

## Event reference

Every event has its own page with the payload shape and a field reference. Browse them under **Events** in the sidebar, grouped by resource:

* **Checkout**: `checkout.completed`, `checkout.expired`
* **Payments**: `collection.succeeded`, `collection.failed`, `collection.underpaid`
* **Payment methods**: `payment_method.saved`
* **Subscriptions**: `customer.subscription.created`, `customer.subscription.updated`, `customer.subscription.deleted`
* **Invoices**: `invoice.created`, `invoice.paid`, `invoice.payment_failed`
* **Withdrawals**: `payout.created`, `payout.paid`, `payout.failed`
* **Balances**: `balance_alert.triggered`
* **Payout destinations**: `payout_destination.approved`, `payout_destination.rejected`
* **Refunds**: `refund.created`, `refund.paid`, `refund.failed`
* **Disputes**: `dispute.created`, `dispute.updated`, `dispute.won`, `dispute.lost`, `dispute.alert.created`
* **Resolution cases**: `resolution_case.created`, `resolution_case.updated`, `resolution_case.closed`
* **Conversions**: `conversion.completed`, `conversion.failed`
* **Customers**: `customer.created`, `customer.updated`
* **Connect**: `account.updated`, `capability.updated`, `transfer.created`

> [!NOTE]
>
> `account.tasks_requested` is no longer sent. Questions from our team are now requests for information: read them at [`GET /v1/accounts/{account_id}/rfis`](https://docs.bachs.io/api-reference/requests-for-information/list-requests-for-information), and watch [`account.updated`](https://docs.bachs.io/guides/webhooks/events/account-updated) for changes to what an account owes. An endpoint that still lists `account.tasks_requested` keeps working, and the name is dropped the next time the endpoint is saved.

To re-deliver a past event, see [Replay webhook events](https://docs.bachs.io/guides/webhooks/replay-events.md).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.