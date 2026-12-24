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

# Test your integration in the sandbox

> A separate Bachs environment where every flow runs on simulated money, so you can test the whole integration before you go live.

The sandbox is a second Bachs environment, separate from your live account, where charges are simulated and no real money moves. It has its own base URL, its own keys and its own data, and everything your integration will do in production works the same way here. Run a payment, a refund and a payout end to end before your account is verified, then go live by swapping the key.

To see it before you write any code, open the [live demo](https://docs.bachs.io/demo.md), a storefront that runs entirely on the sandbox.

![The sandbox checkout for a product priced in US dollars and paid in naira, with the Test cards panel open: one card that succeeds and four that fail in different ways](https://mintcdn.com/bachs/_pb_CgFktm5esfJr/images/product/sandbox-test-cards.webp?fit=max\&auto=format\&n=_pb_CgFktm5esfJr\&q=85\&s=3de05fd227505eb8503f810031dcb320)

## Switch to the sandbox

In your dashboard, open the **organization switcher** at the top left and choose **Sandbox**. The dashboard reloads with your sandbox account: its own balance, charges and settings. Choose your organization name from the same menu to switch back.

## Point your code at the sandbox

| Environment | Base URL | Keys |
| - | - | - |
| Sandbox | `https://sandbox-api.bachs.io` | `sk_sandbox_...` |
| Production | `https://api.bachs.io` | `sk_live_...` |

Endpoints, request bodies and response shapes are identical in both. Only the base URL and the key change. Keys belong to one environment, so a production key sent to the sandbox URL is rejected. Create sandbox keys from inside your sandbox account; see [Get your API keys](https://docs.bachs.io/authentication.md).

## Nothing is shared with production

The sandbox and your live account keep separate copies of all of this:

* Balance and charge history
* Customers and payment methods
* Payout destinations
* Webhook endpoints and event history
* API keys

A customer you create, a withdrawal you start or a webhook you configure in the sandbox never appears in production, and the reverse is also true.

## Test payment outcomes

A sandbox payment succeeds by default and finalizes on its own, about a second after the customer pays. To test how your integration handles a failure:

* **Cards:** pay with one of these numbers. Any other card number succeeds.

  | Card number | Result |
  | - | - |
  | `4000000000000002` | Declined |
  | `4000000000009995` | Insufficient funds |
  | `4000000000000069` | Expired card |
  | `4000000000000119` | Processing error |

* **Bank transfer, mobile money and crypto:** use the **Test cards** panel on the sandbox checkout page to make the payment succeed, fail, or arrive underpaid.

* **Refunds:** send `simulated_outcome` as `success` or `failed`. See [Issue a refund](https://docs.bachs.io/guides/refunds.md#testing).

Each outcome sends the same webhooks as production, so test your handler against every result before you go live.

## Test payout outcomes

A sandbox payout moves no money. It goes to `processing`, then completes about two minutes later and sends `payout.paid`. To make one fail and send `payout.failed`, pay out to one of these destinations:

| Destination | Result |
| - | - |
| Bank account with `bank_code` `999` and `account_number` `0001112223` | Completes |
| Bank account with `bank_code` `998` and `account_number` `0001112224` | Fails, and the amount and fee go back to your sandbox balance |
| Crypto wallet `0x1111111111111111111111111111111111111111` | Completes |
| Crypto wallet `0x2222222222222222222222222222222222222222` | Fails |

Any other destination completes. Mobile money payouts always complete.

## Test webhooks

**1. Add an endpoint in your sandbox account**

Switch to **Sandbox**, then add your endpoint in the developer portal as in [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md#setup). It gets its own signing secret, separate from production. No public URL yet? [Forward events to your machine](https://docs.bachs.io/developer-portal/local-testing.md) with `bachs listen`.

**2. Make the events happen**

Run a sandbox payment, refund or payout with the outcomes above. Each one sends exactly the payload production sends, so this is how to test the fields your code reads.

**3. Send a sample event when you only need a delivery**

`bachs trigger payout.paid` sends a sample event, signed and delivered to every sandbox endpoint that subscribes to it. Use it to check delivery and your signature check. Its sample data is not a copy of a real payment or payout, so test the fields you read with a real sandbox payment or payout. See [`bachs trigger`](https://docs.bachs.io/cli/commands#trigger) for the events it supports.

**4. Check what was delivered**

Open the [Events](https://docs.bachs.io/developer-portal/events.md) tab to see each delivery and the response your endpoint returned. Click **Retry** to send one again.

## Next steps

> [card] [Get your API keys](https://docs.bachs.io/authentication.md)
>
> Create a sandbox key and send your first request.

> [card] [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md)
>
> Receive sandbox events at an endpoint of yours.

> [card] [Create and verify your account](https://docs.bachs.io/go-live.md)
>
> Going live is a key swap after one verification.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.