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

# Test webhooks locally

> Receive sandbox webhook events on your own machine and verify a real signature, before you have anything deployed.

Webhooks are awkward to develop against. Your handler has to be reachable from the internet before you can see a single event, which usually means deploying unfinished code or running a tunnel.

Forwarding removes that. The [Bachs CLI](https://docs.bachs.io/cli/overview.md) holds an outbound connection to Bachs and hands each event to a port on your machine, so you can write and debug your handler against real signed events with nothing deployed and no public URL.

> [!NOTE]
>
> This guide assumes the CLI is installed and paired with your account. If it is not, [install it and run `bachs login`](https://docs.bachs.io/cli/overview#install) first. It takes about a minute.

***

## Start forwarding

Point the CLI at the port your handler listens on.

```bash Forward every event theme={"dark"}
bachs listen --forward-to localhost:3000/webhooks
```

```text Output theme={"dark"}
Ready! Forwarding sandbox events to http://localhost:3000/webhooks
Your webhook signing secret is whsec_a1b2c3... (^C to quit)
Session whls_8f2e... · 26 event type(s)
```

Copy the signing secret into your local environment. It is created for this session, so your production endpoint's secret stays in production while your verification code runs against real signed requests.

To forward only what you are working on, name the events:

```bash Forward two event types theme={"dark"}
bachs listen --forward-to localhost:3000/webhooks --events collection.succeeded,refund.paid
```

***

## Send yourself an event

Leave `listen` running and open a second terminal. You do not need a real payment to exercise your handler:

```bash Emit a sample event theme={"dark"}
bachs trigger collection.succeeded
```

The event goes through the ordinary delivery path, so it is signed and recorded exactly like a real one. It is sandbox only, for the good reason that a fake `collection.succeeded` in production could have you fulfil an order nobody paid for.

You can also redeliver something that already happened:

```bash Replay a past event theme={"dark"}
bachs events replay evt_3ab4e0d5d27445cf8a52ab3d8cb8f0b1
```

Every delivery prints as it arrives, with the status your handler returned and how long it took:

```text Terminal theme={"dark"}
✓ collection.succeeded evt_3ab4e0d5 200 [42ms]
✗ refund.paid          evt_7c1f22a9 500 [131ms]
```

A `✓` means your handler returned a `2xx`. Anything else shows the status or the connection error inline, which is usually enough to find the problem without adding logging.

> [!TIP]
>
> Seeing nothing at all? Your endpoint filter may not include the type you are sending. `bachs events list --undelivered` shows events that matched no destination.

***

## Verify the signature

This is the part worth getting right locally, because a handler that verifies incorrectly usually still looks fine until it starts rejecting live traffic.

Each forwarded request carries `X-Bachs-Signature-V2` in the form `t={timestamp},v1={signature}`. Read the raw body before parsing it, because re-serializing JSON changes the bytes and breaks verification.

```python Verify a forwarded request theme={"dark"}
import hashlib
import hmac
import time

def verify(header: str, raw_body: bytes, secret: str, tolerance: int = 300) -> bool:
    parts = dict(p.split("=", 1) for p in header.split(",") if "=" in p)
    timestamp = int(parts["t"])
    if abs(time.time() - timestamp) > tolerance:
        return False

    signatures = [
        value
        for key, value in (p.split("=", 1) for p in header.split(","))
        if key == "v1"
    ]
    expected = hmac.new(
        secret.encode(), f"{timestamp}.".encode() + raw_body, hashlib.sha256
    ).hexdigest()
    return any(hmac.compare_digest(expected, s) for s in signatures)
```

> [!WARNING]
>
> Accept the request if **any** `v1` value matches. The header carries one signature per currently valid secret, so a handler that checks only the first will start rejecting deliveries during a [secret rotation](https://docs.bachs.io/guides/webhooks/overview.md#rotating-a-signing-secret).

Because the forwarded request is signed with this session's own secret, the code above is the same code you will run in production. Only the secret differs.

***

## How it works

Your machine opens the connection outbound to Bachs, so nothing needs to reach you. There is no public URL, no inbound port, and no firewall change, and it works behind NAT and on corporate networks because it is an ordinary outgoing HTTPS connection.

A session is a webhook destination like any other, so event filtering, delivery records, and the [Events](https://docs.bachs.io/developer-portal/events.md) tab all behave the same way. The only difference is the last step: instead of sending to a URL, Bachs hands the event to the connection your machine is holding, and the CLI sends it to your local port.

Press `Ctrl-C` and the session closes. Your registered destinations are untouched: starting a session changes nothing in your account, and stopping one leaves nothing behind. If your machine sleeps or loses its network, the CLI reconnects on its own and tells you while it is trying.

> [!WARNING]
>
> Deliveries to a forwarding session are not retried. If your handler is down, your machine is asleep, or your code returns a `500`, the event is shown as failed and dropped. You are watching the terminal, so a backlog arriving hours later would not help you. Registered URL destinations retry as normal.

***

## Replaying without the CLI

Replay is a plain API call and needs no session. It works against your registered destinations too, which makes it useful in production and not only while developing:

```bash Replay over HTTP theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/webhooks/replay \
  -H "Authorization: Bearer sk_sandbox_..." \
  -H "Content-Type: application/json" \
  -d '{"event_id": "evt_3ab4e0d5d27445cf8a52ab3d8cb8f0b1"}'
```

```json Response theme={"dark"}
{
  "event_id": "evt_3ab4e0d5d27445cf8a52ab3d8cb8f0b1",
  "attempt_id": "wha_6f1e40f6bdf84c1980e1e1f6407f3f8a",
  "attempt_no": 3,
  "event_type": "collection.succeeded"
}
```

***

## Going live

Forwarding works against production too. `bachs whoami` tells you which environment you are paired with, and the CLI marks a live session so you can tell the two apart while forwarding.

Your customers' real events reach your machine on a live session, so use the sandbox unless you have a reason not to.

Once your handler is deployed, register its URL as a destination and it receives events the same way, with retries. See [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md).

***

## Next steps

* [Bachs CLI](https://docs.bachs.io/cli/overview.md) for everything else the CLI does, including calling any API operation from the terminal.
* [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md) for registering a destination your server can receive on.
* [Replay webhook events](https://docs.bachs.io/guides/webhooks/replay-events.md) for the full replay API, including lookup by charge or reference.
* [Monitor webhook deliveries](https://docs.bachs.io/developer-portal/events.md) to inspect deliveries and responses in the dashboard.
* [Webhooks on localhost, no tunnel required](https://bachs.io/blog/bachs-cli-test-webhooks-locally) on the Bachs blog, the story behind this workflow.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.