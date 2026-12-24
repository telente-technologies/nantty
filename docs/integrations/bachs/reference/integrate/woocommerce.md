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

# Accept payments on WooCommerce

> Install the official Bachs plugin on your WordPress store, connect it to your Bachs account, test it in the sandbox and take live payments.

In this guide you'll add Bachs to a WooCommerce store with the official plugin, **Bachs Payment Gateway for WooCommerce**. By the end, your customers can choose Bachs at checkout and pay by card, bank transfer, mobile money or stablecoins, and each order completes in WooCommerce once Bachs confirms the payment.

You don't need to write any code. The plugin creates the checkout, confirms the payment and updates the order for you.

> [!NOTE]
>
> Get the plugin from [WordPress.org](https://wordpress.org/plugins/bachs-payment-gateway-for-woocommerce/), or search for it in your WordPress dashboard. Check that it is published by **Bachs**. Other WooCommerce plugins for Bachs, such as those on our [community projects](https://docs.bachs.io/community/projects.md) page, are built by third parties and are not covered by this guide.

## What the plugin does

* **Adds Bachs as a payment option** on your WooCommerce checkout. It works with both the classic checkout and the block checkout.
* **Sends customers to the Bachs checkout to pay.** You choose whether the checkout opens on a new page (redirect) or in a popup on your store. Card details never reach your server either way.
* **Completes the order only when Bachs confirms the payment.** Bachs sends a signed webhook to your store, and the plugin checks the signature before it changes the order. A customer returning to your store does not complete an order on its own.
* **Handles payments that don't go to plan.** A failed payment marks the order as failed, a payment that needs checking puts the order on hold, and a customer whose checkout expired can pay again from the order page.
* **Refunds from the order screen.** Issue a refund in WooCommerce and the plugin sends it to Bachs.

The plugin supports one-time payments and refunds. It does not support subscriptions.

## Before you start

* A WordPress site running **WordPress 6.2** or later, with **WooCommerce 8.0** or later, on **PHP 7.4** or later.
* **HTTPS** on your site. You can test without it, but live payments need it.
* A site that Bachs can reach from the internet, so webhooks can arrive. A site that only runs on your computer cannot receive them.
* A [Bachs account](https://app.bachs.io/signup). You can set up and test in the sandbox before your account is verified.
* A **store currency** that Bachs supports. See [Store currency](#store-currency) below.

## Set up the plugin

**1. Install and activate the plugin**

In your WordPress dashboard, go to **Plugins → Add New** and search for **Bachs Payment Gateway for WooCommerce**. Click **Install Now**, then **Activate**.

To install it by hand instead, download the `.zip` from [WordPress.org](https://wordpress.org/plugins/bachs-payment-gateway-for-woocommerce/), upload the `bachs-payment-gateway-for-woocommerce` folder to `/wp-content/plugins/` on your server, and activate it under **Plugins → Installed Plugins**.

**2. Open the Bachs settings**

Go to **WooCommerce → Settings → Payments** and open **Bachs**. Tick **Enable Bachs**.

![The Bachs settings in WooCommerce: Enable Bachs, Title, Description, Checkout type, Test mode, the sandbox API key and webhook signing secret, the Webhook URL with the events to subscribe to, and Debug log](https://mintcdn.com/bachs/O72Qjk9BBfzJFoif/images/product/woocommerce-settings.webp?fit=max\&auto=format\&n=O72Qjk9BBfzJFoif\&q=85\&s=351eb08f0c8689e2f0f30d4466b09a93)

**3. Create a sandbox API key**

In your Bachs dashboard, switch to the sandbox, then open the **Developer Portal** and go to **API keys**. Click **Create Secret Key** and give it a name such as `woocommerce-store`.

The plugin creates checkouts, reads them back and issues refunds. Give the key at least the **Create & charge**, **View payments** and **Issue refund** scopes, or leave **Select all** ticked. See [API keys](https://docs.bachs.io/developer-portal/api-keys.md).

Copy the key. It starts with `sk_sandbox_` and is shown only once.

**4. Add the key to the plugin**

Back in the plugin settings, make sure **Test mode** is ticked, then paste the key into **Sandbox API Key**.

**5. Add your webhook endpoint**

Copy the **Webhook URL** from the plugin settings. It looks like `https://yourstore.com/wc-api/bachs/`.

In the Bachs **Developer Portal**, go to **Webhooks** and click **Add destination**. Paste the URL and subscribe to these events:

* `collection.succeeded`
* `collection.failed`
* `collection.underpaid`
* `checkout.expired`
* `refund.paid`
* `refund.failed`

Save the endpoint, then copy its **signing secret** and paste it into **Sandbox Webhook Signing Secret** in the plugin. See [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md).

> [!WARNING]
>
> Without the webhook, orders never complete. The plugin completes an order only when Bachs delivers a signed `collection.succeeded` event to this URL.

**6. Choose how customers pay**

Under **Checkout type**, choose one:

* **Redirect (hosted checkout page)**: the customer goes to the Bachs checkout page to pay, then returns to your store.
* **Popup (on-site modal)**: the Bachs checkout opens over your store, so the customer never leaves it.

Both use the same Bachs checkout and the same webhook. You can also change the **Title** and **Description** customers see, and turn **Payment icons** on or off.

Click **Save changes**.

## Test a payment

Place an order on your store and choose **Bachs** at checkout.

![Bachs as a payment option on a WooCommerce checkout, with its description and the Place Order button](https://mintcdn.com/bachs/O72Qjk9BBfzJFoif/images/product/woocommerce-checkout.webp?fit=max\&auto=format\&n=O72Qjk9BBfzJFoif\&q=85\&s=456954b46b7fb0bdded0275f99edae9a)

Complete the payment on the Bachs checkout with a test card or the sandbox test panel. See [Test payment outcomes](https://docs.bachs.io/integrate/sandbox.md#test-payment-outcomes). No real money moves in the sandbox.

Then open the order in **WooCommerce → Orders**. Once Bachs delivers the webhook, the order shows as paid. If it doesn't, see [Troubleshooting](#troubleshooting).

Test a failed payment too, so you can see how a failed order looks before a customer meets one.

## Go live

**1. Get your account verified**

You can only take live payments once your Bachs account is verified. See [Create and verify your account](https://docs.bachs.io/go-live.md).

**2. Create a live API key and webhook**

Switch your Bachs dashboard to live and repeat the setup: create a live API key, which starts with `sk_live_`, and add the same Webhook URL as a live webhook endpoint, subscribed to the same events. Sandbox and live keys and endpoints are separate.

**3. Switch the plugin to live**

In the plugin settings, paste the live key into **Live API Key** and the live endpoint's signing secret into **Live Webhook Signing Secret**. Untick **Test mode** and click **Save changes**.

**4. Check your checkout**

Open your store and check that Bachs shows at checkout.

## How orders are updated

The plugin changes an order only when Bachs tells it what happened to the payment.

| What happens | What the plugin does |
| - | - |
| The customer pays in full (`collection.succeeded`) | Marks the order as paid, after checking the payment against it. |
| The payment fails (`collection.failed`) | Marks the order as **Failed**, with the reason in an order note. |
| The customer pays less than the total (`collection.underpaid`) | Puts the order **On hold** for you to review. |
| The checkout expires unpaid (`checkout.expired`) | Adds an order note. The customer can still pay from the order payment page, which starts a new checkout. |
| A refund completes or fails (`refund.paid`, `refund.failed`) | Records the result on the order. |

### Why an order is on hold

The plugin puts an order on hold, with a note saying why, in two cases:

* **The payment needs checking.** Every payment is checked against the order before it completes. The order is held when the customer paid less than the total, the order total changed after they started paying, the payment did not come from this order's checkout, or Bachs accepted the payment on terms other than the exact amount. Check the payment in your Bachs dashboard, then complete the order, collect the rest, or refund it.
* **The customer paid but the webhook hasn't arrived.** When the customer returns to your store, the plugin asks Bachs whether the checkout was paid. If it was, the order is held so WooCommerce does not cancel it, and it completes when the webhook arrives.

An order on hold keeps its stock and is never cancelled automatically.

## Refunds

To refund an order, open it in **WooCommerce → Orders** and click **Refund**.

* **One refund or several, depending on the payment.** A USD card payment can take several partial refunds, one at a time, up to the amount paid. Most other payments, such as NGN cards, take a single refund: once refunded, in full or in part, they can't be refunded again. See [One refund or several](https://docs.bachs.io/guides/refunds.md#one-refund-or-several).
* **Full refunds** always work from WooCommerce.
* **Partial refunds** work from WooCommerce only when the payment settled in the same currency as the order. If it settled in a different currency, for example an NGN order that settled in USD, the plugin blocks the partial refund and asks you to make it from your Bachs dashboard, so the wrong amount is not refunded.

How long a refund takes to reach the customer depends on how they paid. See [Refunds](https://docs.bachs.io/guides/refunds.md).

## Store currency

Set your WooCommerce store currency to **USD** or **NGN**, the currencies Bachs settles in. The plugin also accepts **GHS, KES, MWK, RWF, TZS, UGX, XAF, XOF** and **ZMW** as a store currency.

If your store currency isn't supported, the plugin shows a notice in your WordPress dashboard and hides Bachs at checkout.

Your customers are not limited to your store currency. With Adaptive Pricing on, a store priced in USD or NGN lets customers pay in their own local currency, and Bachs settles the money to you in USD or NGN. See [Charge in any currency](https://docs.bachs.io/guides/checkout/any-currency-checkout.md#how-the-customers-currency-is-chosen). Which payment methods each customer sees depends on the currency, where they are and your account. See [Payment method support](https://docs.bachs.io/guides/payments/payment-method-support.md).

## Troubleshooting

> [accordion] The order didn't complete after the customer paid
>
> Orders complete only when Bachs delivers the signed `collection.succeeded` webhook. Check that:
>
> * the **Webhook URL** from the plugin is added as an endpoint in the Bachs Developer Portal, in the same mode (sandbox or live) as the plugin;
> * the endpoint is subscribed to `collection.succeeded`;
> * the signing secret in the plugin matches that endpoint's signing secret;
> * your site is reachable from the internet and isn't blocking requests from Bachs.
>
> In the Developer Portal, open the endpoint to see each delivery and its response. See [Monitor webhook deliveries](https://docs.bachs.io/guides/webhooks/overview.md).

> [accordion] Bachs doesn't show at checkout
>
> Check that **Enable Bachs** is ticked, the API key for the current mode is filled in, and your store currency is supported. An unsupported store currency hides Bachs at checkout and shows a notice in your WordPress dashboard.

> [accordion] Orders stay on hold
>
> Read the order note. It says why the order was held. If it says the payment was confirmed but the webhook hasn't arrived, check your webhook setup as above.

> [accordion] I can't make a partial refund
>
> The payment settled in a different currency from your order, so the plugin can't send the right amount. Make the partial refund from your Bachs dashboard instead. See [Refunds](#refunds).

> [accordion] I need more detail to find a problem
>
> Under **Debug log**, tick **Enable logging**. The plugin then logs its events to **WooCommerce → Status → Logs**. Errors are always logged, even with this off.

## What the plugin sends to Bachs

To create a checkout, the plugin sends Bachs the order reference, order ID and number, the order total, the currency, and the customer's name, email address and phone number when provided. It also sends your site's address and the plugin and WooCommerce versions, so your Bachs dashboard can show which payments came from your store.

Card and payment details are entered on the Bachs checkout. The plugin never stores or handles them.

## Next steps

* [Payment method support](https://docs.bachs.io/guides/payments/payment-method-support.md): which methods your customers can use.
* [Fees](https://docs.bachs.io/for-you/fees.md): what each payment costs.
* [Set up webhooks](https://docs.bachs.io/guides/webhooks/overview.md): manage your endpoints and see deliveries.
* [Refunds](https://docs.bachs.io/guides/refunds.md): how long refunds take to reach customers.
* [Create and verify your account](https://docs.bachs.io/go-live.md): what you need before taking live payments.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.