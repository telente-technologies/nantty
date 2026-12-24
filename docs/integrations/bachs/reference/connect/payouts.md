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

# Payouts: getting your users' money to their bank

> A payout sends a connected account's available money to a bank account or wallet in its own name, on a schedule or when you ask.

A **payout** sends a connected account's available money to a bank account or wallet in the account's own name. It is the only way money leaves Bachs.

*Diagram: Bisi Fabrics has 9,000 naira available. A payout sends 8,950 naira to Bisi's own bank, and the 50 naira payout fee comes out of the same balance.*

***

## How we check the bank

The money in a connected account belongs to the user behind it, so the bank should be theirs. For a Nigerian bank account, we look the number up with the bank and save the holder name the bank gives us, never a name someone typed. A number nobody can look up is refused. We do not compare that name with your user's name or their BVN. In sandbox there are no real banks behind it, so nothing is looked up.

***

## Bisi Fabrics gets paid

Bisi Fabrics sells on Ojà.

1. **Bisi adds a bank** on one Bachs page that Ojà opens from its app. It can be used as soon as Bisi saves it.
2. **Ojà sets a daily payout** on Bisi's account, at 5pm in Lagos.
3. **At 5pm, the money from Bisi's sales goes to Bisi's bank.** A schedule does not pay out money you sent with a separate transfer; create a payout for that. A naira payout to a Nigerian bank costs ₦50. A scheduled payout takes the fee out of what it sends: with ₦9,000 available, ₦8,950 reaches the bank and ₦50 pays the fee. A payout you create yourself sends the amount you ask for, and the ₦50 is added on top.

You hear when the money arrives, from `payout.paid`, and when a payout fails, from `payout.failed`. A failed payout puts the amount back in the account's balance, and the fee back in the balance that paid it.

***

## Who pays the payout fee

**The connected account pays its own payout fee, unless you take on its fees.** You decide once, when you create the account, with `responsibilities.fees.collector`. Set it to `platform` and every payout fee on that account comes from your balance, in the payout's currency. It can't be changed after the account is created, and an account with a full dashboard always pays its own fees.

For a naira payout to a Nigerian bank, where the fee is ₦50:

| `fees.collector` | A ₦5,000 payout you create | A scheduled payout of ₦9,000 |
| - | - | - |
| `bachs`, the default | The account's balance gives up ₦5,050. | ₦8,950 reaches the bank. The account's balance gives up ₦9,000. |
| `platform` | The account's balance gives up ₦5,000, and yours gives up ₦50. | ₦9,000 reaches the bank. The account's balance gives up ₦9,000, and yours gives up ₦50. |

If your balance can't cover the fee, the payout is refused with `PLATFORM_FEE_UNFUNDED`. Top up your balance and send it again. If the payout later fails, the ₦50 comes back to your balance. Every payout fee is on [Fees](https://docs.bachs.io/for-you/fees.md#withdrawal-fees).

***

## Who chooses the bank

**Your user names their own bank, on a Bachs page,** unless you are responsible for them and they have no dashboard. Whoever names the bank decides where the money goes, so it stays with whoever answers for the account.

**You can send the bank yourself** when you are responsible for your user and they never log in to Bachs. You already hold their details, and you answer for where the money goes.

**There are two ways to add it:**

* **A payout destination link.** Create an account link with `type: "payout_destination"` and send your user to its `url`. It opens one Bachs page where they add a bank account, mobile money wallet or crypto wallet, and it asks for nothing else. It works for any account that is not rejected or suspended, including an account that only receives money from you, which cannot have an onboarding link.
* **The API.** Where you collect, send `payout_destination` in `fields` on `POST /v1/accounts/{account_id}`. See [Send fields](https://docs.bachs.io/connect/reference/fields.md#send-fields).

**An account can have several banks.** Where you collect, add each one with [`POST /v1/payouts/destinations`](https://docs.bachs.io/api-reference/payouts/create-payout-destination) and the account's `X-Account-Id`. It adds a bank and never replaces one, and it returns an `id`. Send that `id` as `destination` when you create a payout, to choose which bank it goes to. The first bank stays the default for scheduled payouts until you change it. Sending the same bank twice saves it twice, so check [the saved list](https://docs.bachs.io/api-reference/payouts/list-payout-destinations.md) first.

A user with a dashboard can change their own bank there, if you allow it. Where Bachs is responsible for them, they always can.

***

## What changes it

* **The first payout.** A first payout of more than $300 from a dollar balance is checked once by our team before it is sent. So is any first payout of a person who went live on the identity check alone, whatever its size or currency. We can't promise how long the check takes. Apart from that person, a first payout from a naira balance, or of $300 or less, is not held, and an account that only receives money from you is never held.
* **Banks outside Nigeria and mobile money.** These need international payouts switched on for the account, and its name, email and address on file.
* **A paused account.** Our team can pause payouts. Transfers out of the account pause with them.
* **A balance below zero.** While any currency is below zero, the account cannot be paid out in any currency.
* **Who sets the timing.** You set a schedule, or create each payout yourself. A user with a dashboard can change their own schedule, if you allow it, or always where Bachs is responsible for them.

***

## In the API

* The account's `payouts` capability must be `active`.
* `POST /v1/balance_settings` with `X-Account-Id` sets a payout schedule. `POST /v1/payouts` with `X-Account-Id` pays out once.
* An account link with `type: "payout_destination"` opens the page where your user adds their bank.

Every field, payout status and error is on [Money fields](https://docs.bachs.io/connect/reference/money.md#payouts). For banks in other currencies, see [Payout currencies and methods](https://docs.bachs.io/guides/payouts/global-payouts.md).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.