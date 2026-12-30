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

# Setups, field by field

> What each of the three Connect setups sends when you create an account, what the account owes, and why each rule is there.

The three setups from [Choose your Connect setup](https://docs.bachs.io/connect/choose-your-integration.md), with the values each one sends on `POST /v1/accounts` and what follows from them. `responsibilities` and `dashboard` cannot change after creation, because the account was checked under them. A different setup means a new account.

| | **Marketplace** | **Platform, you manage risk** | **Platform, Bachs manages risk** |
| - | - | - | - |
| **Who the customer pays** | You | The account | The account |
| **The guide** | [Marketplace](https://docs.bachs.io/connect/guides/marketplace.md) | [Platform, you manage risk](https://docs.bachs.io/connect/guides/platform-you-manage-risk.md) | [Platform, Bachs manages risk](https://docs.bachs.io/connect/guides/platform-bachs-manages-risk.md) |
| **Typical platform** | Marketplace, creator or contractor payouts | SaaS platform that runs its users' money | Store builder whose sellers run their own business |
| **How you charge** | [Destination charge](https://docs.bachs.io/connect/reference/money.md#charges), or a charge plus [transfers](https://docs.bachs.io/connect/reference/money.md#transfers) | [Direct charge](https://docs.bachs.io/connect/reference/money.md#charges) | [Direct charge](https://docs.bachs.io/connect/reference/money.md#charges) |
| **Capabilities to ask for** | `payouts` only. Add `ngn_virtual_accounts` if it needs its own naira account number | A way of taking payments, such as `usd_card_payments`. `payouts` and `platform_transfers` come with it | A way of taking payments, such as `usd_card_payments`. `payouts` and `platform_transfers` come with it |
| **What the account owes** | Nothing for `payouts`. A name and BVN for `ngn_virtual_accounts` | Everything in [What an account owes](https://docs.bachs.io/connect/reference/fields.md#what-an-account-owes) | Everything in [What an account owes](https://docs.bachs.io/connect/reference/fields.md#what-an-account-owes) |
| **`responsibilities.losses.collector`** | `platform`, the only value allowed | `platform` | `bachs` |
| **`responsibilities.fees.collector`** | Leave it out | `platform` | `bachs`, or `platform` without a full dashboard |
| **`dashboard`** | `none` or `express` | `none`: you collect its details. `express`: we do | `none`, `express` or `full` |
| **How its details get in** | Nothing to collect. A [`payout_destination` link](https://docs.bachs.io/connect/reference/fields#account-links) says where it is paid | `none`: [your own form and the API](https://docs.bachs.io/connect/guides/platform-you-manage-risk.md). `express`: [our onboarding page](https://docs.bachs.io/connect/reference/fields.md#account-links) | [Our onboarding page](https://docs.bachs.io/connect/guides/platform-bachs-manages-risk.md) |
| **A refund or lost dispute debits** | Your balance | The account's balance | The account's balance |
| **Who is responsible for negative balances** | You: the money in it is yours | You | Bachs |
| **Taking money back out** | A transfer back, while it still holds the money | A transfer back, of any amount it holds | Only what you sent it |

Left out, `fees.collector` reads `bachs` and `losses.collector` reads `platform`, except on an account with `dashboard: "full"` that takes payments and pays its own fees: that one reads `bachs`.

***

## Why each rule is there

* **Whoever the customer paid carries refunds and disputes.** The charge is theirs, so a reversal comes out of their balance.
* **Whoever controls the account's money covers its losses.** You cannot hold the controls and leave the loss with us. So where you cover losses, you also pull money back, set payout timing and switch the dashboard features; where we cover them, you can only take back what you sent.
* **Whoever covers the losses decides who gets in, so collects the details.** The one exception: a person who uses a Bachs screen is asked by Bachs, so nobody is asked the same thing twice. That is why you collect only when you cover losses *and* the dashboard is `none`.
* **A full dashboard is the account's own.** It runs its own money and pays its own fees, so only Bachs can cover its losses.
* **An account that only receives from you holds your money.** You answer for it, so it owes only what a bank asks, and Bachs cannot cover a loss it cannot have.

The combinations we refuse and their error codes are on [Connect errors](https://docs.bachs.io/connect/reference/errors.md#combinations-we-accept).

## Related

* [Choose your Connect setup](https://docs.bachs.io/connect/choose-your-integration.md)
* [Account fields](https://docs.bachs.io/connect/reference/fields.md)
* [Connect errors](https://docs.bachs.io/connect/reference/errors.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.