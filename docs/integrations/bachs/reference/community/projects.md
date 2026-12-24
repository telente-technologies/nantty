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

# Project directory

> Community-built SDKs, plugins, and boilerplates for Bachs.

Browse by type. Click a card for the install command and a quick example, then follow the link to the real repo for full docs.

> [tab] SDKs
>
> [bachs-sdk (Node.js / TypeScript)
> Fully typed SDK for Node.js and TypeScript, covering every Bachs resource including webhooks and subscriptions.
> By @princecodes247
> `TypeScript` `Node.js` `SDK`](#proj-node)
>
> [bachs-io (Python)
> Sync and async clients generated from the official OpenAPI spec, covering the full API surface.
> By @Daviduche03
> `Python` `SDK` `Async`](#proj-python)
>
> [bachs-go (Go)
> Idiomatic Go SDK with sandbox-first defaults, zero global state, and a standalone webhook verification package.
> By @HalxDocs
> `Go` `SDK`](#proj-go)
>
> [bachs-sdk (Rust)
> Async, typed Rust SDK mirroring the Node.js SDK's resource layout.
> By @enigma-137
> `Rust` `SDK` `Async`](#proj-rust)
>
> [bachs-laravel (Laravel)
> Laravel package wrapping the Bachs API behind a Facade, with a built-in webhook route that fires native Laravel events.
> By @kodedjackson
> `PHP` `Laravel` `SDK`](#proj-laravel)
>
> [×](#_)
>
> ### bachs-sdk (Node.js / TypeScript)
>
> Fully typed SDK for Node.js and TypeScript, covering every Bachs resource including webhooks and subscriptions.
>
> By [@princecodes247](https://github.com/princecodes247)
>
> `TypeScript` `Node.js` `SDK`
>
> ```bash theme={"dark"}
> npm install bachs-sdk
> ```
>
> ```typescript theme={"dark"}
> import { Bachs } from 'bachs-sdk';
>
> const bachs = new Bachs({ apiKey: process.env.BACHS_API_KEY });
>
> const session = await bachs.checkoutSessions.create({
>   customer: { email: 'user@example.com' },
>   line_items: [{ product_id: 'prod_abc123', quantity: 1 }],
>   success_url: 'https://your-site.com/success',
>   cancel_url: 'https://your-site.com/cancel',
> });
> ```
>
> [Repo](https://github.com/princecodes247/bachs-node-sdk) · [npm](https://www.npmjs.com/package/bachs-sdk) · MIT
>
> [×](#_)
>
> ### bachs-io (Python)
>
> Sync and async clients generated from the official OpenAPI spec, covering the full API surface.
>
> By [@Daviduche03](https://github.com/Daviduche03)
>
> `Python` `SDK` `Async`
>
> ```bash theme={"dark"}
> pip install bachs-io
> ```
>
> ```python theme={"dark"}
> import bachs
>
> client = bachs.BachsClient(api_key="sk_sandbox_...")
>
> session = client.checkouts.create_checkout_session(
>     customer={"email": "jane@example.com"},
>     product_cart=[{"product_id": "prod_abc123", "quantity": 1}],
>     success_url="https://your-site.com/success",
> )
> ```
>
> [Repo](https://github.com/Daviduche03/bachs-io-sdk-python-4) · [PyPI](https://pypi.org/project/bachs-io/) · v0.0.3 (Beta) · MIT
>
> [×](#_)
>
> ### bachs-go (Go)
>
> Idiomatic Go SDK with sandbox-first defaults, zero global state, and a standalone webhook verification package.
>
> By [@HalxDocs](https://github.com/HalxDocs)
>
> `Go` `SDK`
>
> ```bash theme={"dark"}
> go get github.com/HalxDocs/bachs-go
> ```
>
> ```go theme={"dark"}
> client, err := bachs.NewClient("sk_sandbox_...")
>
> session, _, err := client.Checkouts.Create(ctx, bachs.CreateCheckoutSessionRequest{
>     Customer:    bachs.CheckoutCustomer{Email: "customer@example.com"},
>     ProductCart: []bachs.ProductItemRequest{{ProductID: "prod_abc123", Quantity: 1}},
>     SuccessURL:  "https://example.com/success",
> })
> ```
>
> Requires Go 1.21+. [Repo](https://github.com/HalxDocs/bachs-go) · Apache-2.0
>
> [×](#_)
>
> ### bachs-sdk (Rust)
>
> Async, typed Rust SDK mirroring the Node.js SDK's resource layout.
>
> By [@enigma-137](https://github.com/enigma-137)
>
> `Rust` `SDK` `Async`
>
> ```bash theme={"dark"}
> cargo add bachs-sdk
> ```
>
> ```rust theme={"dark"}
> let bachs = Bachs::new(std::env::var("BACHS_API_KEY")?)?;
>
> let customer = bachs.customers().get("cust_123456").await?;
> ```
>
> Early stage, expect gaps and breaking changes. The repo is named `basch-rust-sdk` (typo); the crate is correctly `bachs-sdk`.
>
> [Repo](https://github.com/enigma-137/basch-rust-sdk) · [crates.io](https://crates.io/crates/bachs-sdk) · MIT
>
> [×](#_)
>
> ### bachs-laravel (Laravel)
>
> Laravel package wrapping the Bachs API behind a Facade, with a built-in webhook route that fires native Laravel events.
>
> By [@kodedjackson](https://github.com/kodedjackson)
>
> `PHP` `Laravel` `SDK`
>
> ```bash theme={"dark"}
> composer require kodedjackson/bachs-laravel
> ```
>
> ```php theme={"dark"}
> use Bachs\Facades\Bachs;
>
> $session = Bachs::createCheckoutSession([
>     'customer' => ['email' => 'user@example.com'],
>     'product_cart' => [['product_id' => 'prod_abc123', 'quantity' => 1]],
>     'success_url' => 'https://your-site.com/success',
> ]);
> ```
>
> [Repo](https://github.com/kodedjackson/bachs-laravel) · MIT

> [tab] Plugins & Integrations
>
> [Payment Gateway for Bachs (WooCommerce)
> Adds Bachs as a WooCommerce payment method, with redirect or popup checkout and webhook-verified fulfilment.
> By Ibrahim Nasir (@ibrahimkh4l33l)
> `PHP` `WooCommerce` `Plugin`](#proj-woocommerce)
>
> [bachs-skills (Claude Code)
> A Claude Code skill that gives AI coding agents accurate knowledge of the Bachs API, plus a zero-dependency TypeScript client.
> By @shellhaki
> `TypeScript` `Claude Code` `Skill`](#proj-claude-skills)
>
> [×](#_)
>
> ### Payment Gateway for Bachs (WooCommerce)
>
> Adds Bachs as a WooCommerce payment method, with redirect or popup checkout and webhook-verified fulfilment.
>
> This is a community plugin, not built by Bachs. The official plugin is **Bachs Payment Gateway for WooCommerce**. See [Accept payments on WooCommerce](https://docs.bachs.io/integrate/woocommerce.md).
>
> By [Ibrahim Nasir](https://profiles.wordpress.org/ibrahimkh4l33l) ([@ibrahimkh4l33l](https://profiles.wordpress.org/ibrahimkh4l33l))
>
> `PHP` `WooCommerce` `Plugin`
>
> Install from WordPress admin: **Plugins → Add New**, search `Payment Gateway for Bachs`.
>
> One-time payments only in v1.0.0 (no subscriptions). Requires WordPress 6.2+, WooCommerce 8.0+, PHP 7.4+, SSL for live payments.
>
> [Plugin page](https://wordpress.org/plugins/payment-gateway-for-bachs-for-woocommerce/) · v1.0.0
>
> [×](#_)
>
> ### bachs-skills (Claude Code)
>
> A Claude Code skill that gives AI coding agents accurate knowledge of the Bachs API, plus a zero-dependency TypeScript client.
>
> By [@shellhaki](https://github.com/shellhaki)
>
> `TypeScript` `Claude Code` `Skill`
>
> Follow [INSTALL.md](https://github.com/shellhaki/bachs-skills/blob/main/INSTALL.md) in the repo to add it to a Claude Code workspace. Once installed, it runs automatically in the background.
>
> ```typescript theme={"dark"}
> import { BachsClient } from './bachs/client';
>
> const client = new BachsClient({ apiKey: process.env.BACHS_API_KEY });
> const session = await client.checkouts.create({
>   customer: { email: 'user@example.com' },
>   product_cart: [{ product_id: 'prod_abc123', quantity: 1 }],
>   success_url: 'https://your-site.com/success',
> });
> ```
>
> [Repo](https://github.com/shellhaki/bachs-skills)

> [tab] Boilerplates & Starters
>
> Nothing here yet. If you've built a starter template or boilerplate on Bachs, be the first, see [Submit your project](https://docs.bachs.io/community/submit.md).

Want your project listed? See [Submit your project](https://docs.bachs.io/community/submit.md).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.