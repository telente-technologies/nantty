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

# Who can install your app

> Keep an app to your own businesses, share it by link, or list it in the Bachs app directory.

Every app has one of three visibilities.

| Visibility | Who can install it | In the app directory | Needs the checks |
| - | - | - | - |
| Private | Your own businesses and up to 25 businesses you name | No | No |
| Unlisted | Any business that has your install link | No | Yes |
| Public | Any business | Yes | Yes |

A sandbox app can only be installed by your own sandbox businesses.

## Private

A new live app is private. It works at once for your own businesses. To let
another business install it, add the business id on **Distribution** under
**Who can install**, up to 25.

The approval page shows a private app with a warning: "This app is not
published. Only install it if you trust" your business. Use private apps for
tools you build for yourself or a few named customers.

## Unlisted

Any business with your install link can install an unlisted app. It is not in
the directory. Use it when you send businesses to Bachs from your own site,
sales emails or onboarding.

## Public

A public app is unlisted plus a place in the Bachs app directory, at
**Apps → Browse** in the dashboard. **Install** there sends the business to your
install URL, so connections always start from your server.

Unlisted and public apps show your business with a **Verified business** mark
on the approval page.

## Change visibility

On **Distribution**, click **Publish as unlisted** or **Publish as public**. The
[checks](https://docs.bachs.io/apps/publish.md) run first. **Make private** takes effect at once.
Businesses already connected keep working whatever you change.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.