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

# Community projects

> SDKs, plugins, and boilerplates built by the Bachs community.

Developers building with Bachs have put together SDKs in languages we don't officially cover, plugins for platforms like WooCommerce, and other tools that make integrating easier. This is a directory of what they've built.

These projects are built and maintained by community members, not by Bachs, unless a page says otherwise. Check licensing and maintenance status before you rely on one, and take questions or issues to the project's own repository.

> [card] [Project directory](https://docs.bachs.io/community/projects.md)
>
> Browse SDKs, plugins, and boilerplates by type, with install commands and quick examples.

> [card] [Submit your project](https://docs.bachs.io/community/submit.md)
>
> Built something for Bachs? Here's how to get it listed.

For one project in depth, read [A better way to fund open source in Africa](https://bachs.io/blog/flossafrica-open-source-funding-africa) on the Bachs blog: how FLOSSAfrica helps African maintainers get discovered and funded, with Bachs Connect handling payments.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.