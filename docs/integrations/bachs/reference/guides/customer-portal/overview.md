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

# Set up the customer portal

> A hosted page where your customers manage their own subscriptions, invoices, cards, and contact details, without you building any of it.

The **customer portal** is a hosted page your customers open to manage their own billing. They can view and cancel subscriptions, switch plans, read their invoice history, add or replace a card, and update their contact details. You don't build any of it, and your systems never touch card data. The portal runs on Bachs infrastructure, and the customer authenticates against Bachs rather than against you.

You decide what the portal is allowed to do. Every capability below is a setting on your account, so the portal can be a read-only receipt archive for one merchant and a full self-service console for another.

## Two ways in

Both produce the same thing: an authenticated session for one specific customer, and a URL that opens it.

* **From your app.** Call [Create a portal session](https://docs.bachs.io/guides/customer-portal/create-portal-session.md) for a customer you've already signed in, then redirect them. They never see a Bachs login.
* **From the dashboard.** Open a customer and click **Copy portal link**. That mints a session exactly as the API does, and hands you the link.

There is also a **login page**, a fixed URL where a customer signs in themselves with an emailed code. Copy it from **Settings > Customer portal** and use it when you want a "Manage my billing" link that works without your app being involved. See [The login page](#the-login-page).

## How a session works

**1. You create a session for one customer**

A session is scoped to a single customer at a single point in time. Creating one is an authenticated action on your side: you're vouching that this person is that customer.

**2. You send them the URL**

Redirect them to it, or hand it over however you like. The URL carries its own credential, so it works on any device. A customer can start on your desktop app and finish on their phone.

**3. They manage their billing**

Everything they can do is governed by your portal settings. Changes take effect immediately and emit the same webhooks as changes made through the API.

**4. The session expires**

Sessions are short-lived by design. After one lapses, the customer sees an expiry page. If you've set a return URL, that page offers a link back to your site; otherwise it explains that the session ended. Create a new session whenever you need one. There's no limit, and no requirement to reuse an old one.

> [!WARNING]
>
> A portal session is a credential in a URL. Treat it like a password reset link: send it only to the customer you created it for, don't log it, and don't put it anywhere a third party can read it. Anyone holding the URL is that customer until it expires.

## What your customers can do

The portal has four sections: **Overview** for subscriptions, **Invoices**, **Billing** for saved cards, and **Profile** for contact details. Every capability below is individually controlled by your portal settings. Defaults are noted.

### Subscriptions

Customers see each subscription with its plan name, price, billing cadence, renewal or trial-end date, and the card that pays for it.

| Capability | Default | Notes |
| - | - | - |
| View subscriptions | Always on | Includes status, next billing date, and the card on file. |
| Cancel a subscription | On | You choose whether cancellation takes effect at **period end** (the customer keeps access until the cycle they've paid for runs out) or **immediately**. |
| Collect a cancellation reason | Off | When on, the customer picks from a fixed reason list before cancelling, and can add a comment. You can narrow the list to the reasons you care about. |
| Undo a scheduled cancellation | Follows cancellation | If a cancellation is scheduled for period end, the customer can reverse it before the date. |
| Switch plans | Off | Requires an allowlist of the products a customer may move to. An empty allowlist means no switching. The customer sees a price preview (what's charged today, what credit is granted, the new recurring amount) before confirming. See [How proration works](https://docs.bachs.io/guides/subscriptions/proration.md). |

Subscriptions sit on **Overview**, the page a customer lands on, each with the actions your settings allow.

Cancelling opens a confirmation that states when access actually ends, and collects a reason when you've asked for one.

*Image: The customer portal Overview with two subscriptions, each offering Update payment and Cancel subscription, and the Cancel subscription dialog explaining the subscription stays active until the end of the period, with optional reasons.*

### Invoices

The **Invoices** page lists every invoice issued to the customer, whether paid, open or uncollectible. Opening one shows what was billed and every attempt made to collect it.

*Image: The customer portal Invoices page listing invoices with their amount, status and date, and an invoice's detail: the line item, total due, amount paid, amount remaining and a succeeded payment on a Visa card.*

| Capability | Default | Notes |
| - | - | - |
| Invoice history | On | Every issued invoice, whether paid, open, or uncollectible. Drafts and voided invoices are never shown. |
| Invoice detail | Follows history | Line-by-line breakdown with quantities and billing periods, plus subtotal, credit applied, amount paid, and amount still due. |
| Payment history per invoice | Follows history | Every attempt made to collect that invoice, in order, with the outcome and the card used. A retried invoice reads as a history, not a single line. |

### Payment methods

Saved cards are always visible to the customer they belong to: brand, last four digits, expiry, and which one is the default. Expired cards are flagged.

*Image: The customer portal Billing page listing saved cards with their last four digits and expiry, one marked Default.*

| Capability | Default | Notes |
| - | - | - |
| View saved cards | Always on | Removed cards are never listed. |
| Add, remove, set default | Off | Turning this on lets the customer add a card, choose their default, and remove one they no longer use. A card that is the only way an active subscription can bill cannot be removed. |

Adding a card opens a secure hosted page. Nothing is charged. The card is saved for future billing, and the customer chooses whether it becomes their default. Their first card always becomes the default, so there is always something to bill.

> [!NOTE]
>
> Saving a card without a charge is supported for **USD** today. Where a currency has no zero-amount card-save step, the portal hides the "add card" action rather than quietly turning it into a payment the customer didn't agree to.

### Recovering a failed payment

When a subscription is `past_due` or `unpaid`, the portal shows the amount outstanding and a button that opens a hosted page to pay it with a new card. This is the same recovery flow the automated dunning email links to. See [Recover failed payments](https://docs.bachs.io/guides/subscriptions/failed-payments.md).

### Contact details

| Capability | Default |
| - | - |
| Update name | Off |
| Update phone number | Off |

Email is deliberately not editable. It's the identity the customer signs in with, and changing it in a self-service page is an account-takeover path.

Where you haven't opened a field for editing, the portal shows it locked and points the customer at your support channel rather than hiding it.

*Image: The customer portal Profile page: name, phone and email fields, each with a note that the customer should contact support to change it.*

## Configuring the portal

Portal settings live in your dashboard. There is no "enable portal" switch: the portal exists for every live account, and the settings decide what it does.

| Setting | What it controls |
| - | - |
| Cancellation | Whether customers may cancel, and whether it takes effect at period end or immediately. |
| Cancellation reasons | Whether a reason is required, and which reasons you offer. |
| Invoice history | Whether the invoices section exists. |
| Payment method management | Whether customers may add, remove, or change their default card. |
| Plan changes | Whether customers may switch plans, and the allowlist of products they may switch to. |
| Editable details | Name and phone number, independently. |
| Support URL | A "contact support" link shown in the portal. |
| Return URL | Where the portal sends a customer who is finished, and where the expiry page's back-link points. |
| Login page | Whether the self-serve login URL is live, and the URL itself. |

Settings apply the moment you save them, including to sessions that are already open.

### The login page

Your portal has a login URL, shown with a copy button under **Settings > Customer portal**. A customer opens it, enters their email, receives a one-time code, and lands in the same portal an API-created session would have opened. It's the link to put in a footer, a receipt email, or a "Manage my billing" menu item.

Every account has one. It's generated for you, and you don't need to do anything to switch it on. Turning the login page **off** closes that route without affecting API or dashboard sessions.

> [!NOTE]
>
> The login URL is available in the dashboard only. It isn't returned by the API, so copy it from your settings when you need it.

## Opening the portal from the dashboard

You don't need to write any code to use the portal. Go to **Customers**, open the customer, and click **Copy portal link**. That creates a session for them and copies the URL to your clipboard, ready to paste into a reply.

*Image: A customer's detail panel on the dashboard Customers page, with the Copy portal link button above the customer's ID and creation date.*

It's the same object the API returns, so the link behaves identically: short-lived, single-customer, and usable on any device. This is the fastest route for support, when a customer emails asking to cancel and you'd rather they did it themselves.

Because handing someone an authenticated session is effectively acting as that customer, the dashboard records who created it. The action requires the **manage customers** permission.

## What happens in your system

Portal actions are not a side channel. A cancellation, plan change, or card update made in the portal is the same operation as the equivalent API call, and it emits the same webhooks:

* `customer.subscription.updated` when a plan changes, or a cancellation is scheduled or reversed
* `customer.subscription.deleted` when a subscription is canceled
* `invoice.paid` when a recovery payment succeeds

> [!WARNING]
>
> Keep granting and revoking access off webhooks. A customer who cancels in the portal never touches your app, so a webhook is the only signal you get. See [Webhooks](https://docs.bachs.io/guides/webhooks/overview.md).

## FAQ

> [accordion] Do I need to build a login for my customers?
>
> No. If you already know who the customer is, create a session through the API and redirect them, and they're signed in on arrival. If you'd rather not involve your app at all, use the login page and let them sign in with an emailed code.

> [accordion] Can a customer see another customer's data?
>
> No. A session is bound to one customer. Every read and write is scoped to them.

> [accordion] What happens when a session expires?
>
> The customer sees a page explaining that the session ended. If you've configured a return URL, that page links back to your site so they can start again from somewhere they trust. Sessions are short-lived and are not renewed in place, so create a new one.

> [accordion] Can I reuse a portal URL?
>
> While it is live, yes, and on any device. After that it's dead. Don't store portal URLs, and don't reuse one across requests: create a fresh session each time a customer asks to manage their billing.

> [accordion] Does the portal handle card data?
>
> Your systems never see card details. Adding or replacing a card opens a secure hosted page, and Bachs stores a reusable reference to the card, not the number.

## Next steps

* [Create a portal session](https://docs.bachs.io/guides/customer-portal/create-portal-session.md) mints a session for a customer and returns the URL to redirect them to.
* [Recover failed payments](https://docs.bachs.io/guides/subscriptions/failed-payments.md) covers how a failed renewal is retried, and the hosted card-update flow the portal shares.
* [Manage subscriptions](https://docs.bachs.io/guides/subscriptions/manage.md) is the API equivalent of what a customer does in the portal.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.