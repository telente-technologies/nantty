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

# Request a capability

> See what your account can do, how each capability is turned on, and what to do when one is missing.

A capability is something your account can do, like take USD card payments or send payouts. We turn each one on after we review your business, so some may be off when you start.

You do not ask for most of them yourself. When you sign up, we ask for every payment method and for payouts on your behalf. They turn on as your review finishes. See [Create and verify your account](https://docs.bachs.io/go-live.md).

## Check what is on

Open **Settings > Verifications**. The **Capabilities** list shows each one with its status:

* **Active:** it is on.
* **Pending:** we are reviewing it. There is nothing for you to do unless a request for information is waiting for you.
* **Inactive, Details needed:** we need something from you. Add what **What you need to add** lists on the same page, or answer the request at the top of your dashboard.
* **Inactive, Under review:** we or our card partner stopped it to look at your account. Only we can turn it back on.
* **Inactive, Not available:** your account cannot have it.

A capability nobody has asked for on your account is not listed. The API calls an inactive capability `restricted`: it is the same thing.

## Why a capability is inactive

Each capability is reviewed on its own, so one can be **Active** while another is **Inactive**. A capability is inactive for one of these reasons:

* **You owe a detail.** It shows **Details needed**. Add what **What you need to add** lists.
* **A deadline passed.** If we ask a live account for something new, such as a proof of address, a payment method that is already on keeps working for 14 days. If the detail is still missing then, that payment method turns off. Once you add it, we review it and switch the payment method back on. Payouts never turn off for this.
* **We are reviewing your account.** It shows **Under review**. There is nothing to add unless a request for information is waiting for you.
* **Our card partner stopped USD card payments.** It also shows **Under review**. It comes back on when the card partner lifts its stop.

If your whole account is suspended, every capability is inactive.

In **Settings > Checkouts**, a payment method your account does not have yet is greyed out and its switch is off. Once it is active, make sure its switch is on there so customers see it at checkout.

## USD card payments

USD card payments need two approvals: ours, and our card partner's. They often come later than your other payment methods, which work while you wait.

If the ID you verified with shows only one side, the card partner asks for more. You see **USD card payments are off until you add another ID** at the top of your dashboard. Click **Add ID** and upload what it asks for: the back of the ID you used, or another ID such as a passport. It is optional: everything else on your account works without it.

We can't promise how long the card partner's review takes.

## Naira account numbers

Only an account in Nigeria can have a permanent naira account number for its balance. We ask for it when you sign up, along with the rest. If it is not listed, go to **Balances** and click **Request access** on the account number card. Only owners and admins can request it. See [Virtual accounts](https://docs.bachs.io/guides/virtual-accounts/overview.md).

## When something you need is missing

If any other capability you need is not listed, or shows **Not available** and you think that is wrong, message us from the chat in your dashboard. Tell us which capability you need and why.

When we need something from you to finish a review, we send a request for information and email you. Answer it from the **Action needed** bar at the top of your dashboard, or from **Settings > Verifications**. Answers sent in the chat or by email cannot be added to the review.

## Next steps

* [Create and verify your account](https://docs.bachs.io/go-live.md)
* [Supported payment methods](https://docs.bachs.io/guides/payments/payment-method-support.md)
* [Payouts](https://docs.bachs.io/guides/payouts/overview.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.