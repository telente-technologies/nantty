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

# Testing Connect

> How account creation, capabilities, checks and settlement behave in sandbox, and where that differs from live.

This covers what is specific to Connect in sandbox: account creation, capability behavior, and settlement timing. Every sandbox account can use Connect, so you can build before you register a business. In live mode your account must be a registered business. See [Become a platform](https://docs.bachs.io/connect/become-a-platform.md). For the base sandbox environment (base URL, isolation, keys) see [Sandbox environment](https://docs.bachs.io/integrate/sandbox.md). For how a charge's outcome is simulated, see [Test payment outcomes](https://docs.bachs.io/integrate/sandbox.md#test-payment-outcomes).

***

## Create an account

`POST /v1/accounts` works the same as live: same fields, same response shape, a `sk_sandbox_` key against `https://sandbox-api.bachs.io`. See [Accounts](https://docs.bachs.io/connect/accounts.md).

***

## Capabilities switch on at once

In sandbox, a capability you ask for is `active` straight away, with no checks and no review, so test accounts can transact immediately.

| Operation | Sandbox | Live |
| - | - | - |
| Create an account | Switches on what you asked for at once. It can switch on more than you named, so read `capabilities` in the response rather than assuming. | Asks for the capabilities you named, and the ones asked for with them. Each goes live when its checks pass. |
| Update an account | Switches on only the capabilities named in that call. | Asks for only the capabilities named in that call. |

> [!WARNING]
>
> Sandbox does not run the live checks and review. A capability `active` in sandbox can still owe details or wait for our team in live mode. Read the account's `capabilities` and `requirements` in each environment, and build your live handling from [Requirements](https://docs.bachs.io/connect/requirements.md) and [Onboarding](https://docs.bachs.io/connect/onboarding.md).

***

## Checks that do not run in sandbox

* **Requirements.** In sandbox, an account owes the same fields it would owe in live mode, so you can build and test your requirements screens and the onboarding link. Its capabilities are still `active` straight away, so it can take payments and pay out before those fields are given. See [What an account owes](https://docs.bachs.io/connect/reference/fields.md#what-an-account-owes).
* **Identity and BVN checks.** No capability waits for a person's identity check or a BVN lookup in sandbox, because capabilities are on from the start. In live mode, a BVN whose name does not agree with the register waits for our team. See [The BVN](https://docs.bachs.io/connect/requirements.md#the-bvn).
* **Our team's review.** Sandbox switches capabilities on at once, so you never see an account wait for review. In live mode, some capabilities do. See [How a capability goes live](https://docs.bachs.io/connect/reference/fields.md#how-each-capability-goes-on).

***

## Settlement is immediate

A sandbox charge's outcome is simulated and finalizes on its own; see [Test payment outcomes](https://docs.bachs.io/integrate/sandbox.md#test-payment-outcomes) for how to control that. Once it succeeds, its amount reaches `available_balance` straight away, whatever the currency.

Live does not work this way. There, a charge lands in `pending_balance` and moves across on a schedule set by the currency it was paid in. That is the same day for some currencies and a day or two later for others. Sandbox collapses that wait so you can watch a split land and run a withdrawal against it in one sitting.

> [!WARNING]
>
> This is the one place sandbox does not reproduce live timing. Anything your integration does with the gap between `pending_balance` and `available_balance` will not be exercised here: holding a payout until funds clear, showing a customer when money becomes available, retrying a transfer that failed for lack of balance. Build those against what [Balances](https://docs.bachs.io/connect/balances.md) documents.

***

## Bank accounts you can look up in sandbox

These Nigerian accounts always resolve in sandbox, and all return the same holder name, `Test Bank Account - Success`. Use them to test one user with several saved banks, or switching between banks.

| `bank_code` | `account_number` |
| - | - |
| `033` | `0000000000` |
| `058` | `0000000001` |
| `044` | `0000000002` |
| `057` | `0000000003` |
| `011` | `0000000004` |

***

## Withdrawals in sandbox

A withdrawal in sandbox is created the same way as live, moves to `processing`, and resolves to `completed` after a short delay rather than reaching a real destination.

By default it resolves `completed`. For `bank_transfer` and `crypto`, sending specific destination values forces the outcome instead:

| Method | Outcome | Field to send |
| - | - | - |
| `bank_transfer` | `completed` | `bank_code: "999"`, `account_number: "0001112223"` |
| `bank_transfer` | `failed` | `bank_code: "998"`, `account_number: "0001112224"` |
| `crypto` | `completed` | `wallet_address: "0x1111111111111111111111111111111111111111"` |
| `crypto` | `failed` | `wallet_address: "0x2222222222222222222222222222222222222222"` |

`mobile_money` has no trigger values; it always resolves to the default outcome. See [Payouts](https://docs.bachs.io/connect/payouts.md) for the request and its fields.

A payout to mobile money or to a bank outside Nigeria needs [international payouts](https://docs.bachs.io/connect/reference/fields.md#capabilities) on, in sandbox as in live. In sandbox the option is on as soon as you send it, with nothing to wait for. The account still needs a name, email and address on file, or the payout is refused with `PAYOUT_RECIPIENT_INCOMPLETE`.

***

## Related

* [Sandbox environment](https://docs.bachs.io/integrate/sandbox.md)
* [Test payment outcomes](https://docs.bachs.io/integrate/sandbox.md#test-payment-outcomes)
* [Capabilities](https://docs.bachs.io/connect/capabilities.md)
* [Requirements](https://docs.bachs.io/connect/requirements.md)
* [Balances](https://docs.bachs.io/connect/balances.md)
* [Payouts](https://docs.bachs.io/connect/payouts.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.