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

> See what your account can do, and ask for what is missing.

A capability is something your account can do, like accept Naira cards or send payouts. We turn each one on after we check your business, so some may be off when you start.

## Check what is on

Open **Settings > Checkouts**. Each row shows one of these statuses:

* **Enabled:** we turned it on. Switch it on in the same row so customers see it at checkout.
* **In review:** we are reviewing your request.
* **Needs info:** finish your tasks so we can review this. Click **Requested** on the row to see what we need.
* **Not requested:** request it and we will review your account.
* **Turned off:** we turned this off. You can ask us to review it again.
* **Not available:** not available for your account.

*Image: The Settings Checkouts table with a status on every payment method: two enabled, one switched off, and others In review, Needs info, Request access, Request review and Not available.*

For payouts, go to **Balances** and click **Withdraw**. The prompt shows where payouts stand.

> [!NOTE]
>
> Only owners and admins can request a capability. If you do not see the button, ask a teammate with admin access.

## Request a payment method

**1. Open Checkouts**

Go to **Settings > Checkouts**.

**2. Find the method you want**

Look for a row marked **Not requested** or **Turned off**.

**3. Request it**

Click **Request access**. On a **Turned off** row, click **Request review**.

**4. Tell us why you need it**

Answer any questions, add a short reason, and click **Submit request**.

After you submit, the row changes to **In review**.

*Image: A Not requested row with Request access in the Checkouts table, and the request form with a reason typed in, Back and Submit request.*

## Request payouts

Go to **Balances** and click **Withdraw**. If payouts are not on yet, a prompt asks you to enable them. Click **Enable payouts**, answer any questions, add a short reason, and click **Submit request**.

*Image: The Enable payouts to withdraw prompt on the Balance page, with Cancel and Enable payouts.*

## What happens next

We review your request. We may add a task asking about your business. It shows under **Settings > Compliance**. Finish it so we can continue.

*Image: An open task under Settings, Compliance asking for more information about the business, with a deadline and a note that it affects payouts.*

You get an email when the capability turns on. For a payment method, switch it on in its row so customers see it at checkout. Until then, it says **In review**, or **Needs info** if we added a task.

## If we turn something off

It shows **Turned off**. You may get an email from us explaining why.

To ask us to look again, click **Request review** on the row. For payouts, go to **Balances > Withdraw > Enable payouts**.

## Next steps

* [Create and verify your account](https://docs.bachs.io/go-live.md)
* [Supported payment methods](https://docs.bachs.io/guides/payments/payment-method-support.md)
* [Payouts](https://docs.bachs.io/guides/payouts/overview.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.