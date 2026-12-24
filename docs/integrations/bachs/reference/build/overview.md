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

# Common use cases

> End-to-end walkthroughs for the most common ways to build on Bachs, each tested in the sandbox.

Each use case takes one kind of business from an empty sandbox to a working integration: how the Bachs features fit together, what your app needs to handle, which webhooks to listen for, and a go-live checklist. Pick the one closest to what you are building.

| Use case | What you'll build | Built on |
| - | - | - |
| [Sell SaaS subscriptions](https://docs.bachs.io/build/use-cases/saas-subscriptions.md) | Monthly and yearly plans, access from webhooks, self-service billing. | Products, checkout, subscriptions, customer portal |
| [Sell digital products](https://docs.bachs.io/build/use-cases/digital-products.md) | Fixed-price and pay-what-you-want downloads, delivered once the payment is confirmed. | Products, guest checkout, webhooks |
| [Build a marketplace](https://docs.bachs.io/connect/guides/marketplace.md) | Your platform collects a sale and allocates the seller's share at settlement. | Connect, destination charges |
| [Platform, Bachs manages risk](https://docs.bachs.io/connect/guides/platform-bachs-manages-risk.md) | Businesses on your platform sell to their own customers, and you take a fee. | Connect, direct charges, platform fees |
| [Build an escrow platform](https://docs.bachs.io/build/use-cases/escrow.md) | Your platform holds the buyer's payment until the deal is done, then releases it to the seller or refunds the buyer. | Connect, transfers, refunds |

The three Connect use cases need your account to be a registered business, which is what lets it open accounts. See [Become a platform](https://docs.bachs.io/connect/become-a-platform.md). For the mental model behind these flows, read [How Bachs works](https://docs.bachs.io/concepts/overview.md).

## Other ways to start

* [Starter templates](https://docs.bachs.io/build/starters/overview.md): working code by framework and use case. The [Next.js SaaS starter](https://github.com/bachsdev/bachs-nextjs-saas) is available now.
* [Use tested AI prompts](https://docs.bachs.io/build/ai/prompts.md): copy a prompt into your coding assistant to build one-time payments or subscriptions, or to review your integration before go-live.
* [Build with AI using the Bachs skill](https://docs.bachs.io/build/ai/skills.md): install once, and your assistant follows the Bachs rules on every task.
* [Try the live demo](https://docs.bachs.io/demo.md): one-time payments, subscriptions, trials and pay-what-you-want, running in the sandbox.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.