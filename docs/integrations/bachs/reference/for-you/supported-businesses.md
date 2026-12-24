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

# Check if your business is supported

> Business types accepted on Bachs and those that are not permitted on the platform.

Bachs is built for businesses that collect payments online, from local or international customers. Check that your business fits one of the supported categories before you integrate, so verification does not stall on it later.

> [!NOTE]
>
> This policy exists to protect merchants, customers, and the integrity of the Bachs payment infrastructure. Accounts that violate this policy may be suspended or restricted without notice.

***

## Supported businesses

> [accordion] Software and SaaS
>
> Web applications and SaaS products, developer tools and APIs, AI-powered tools, analytics platforms, and automation tools.

> [accordion] Digital products
>
> eBooks, PDFs, templates, design assets, code libraries, scripts, courses, and digital downloads.

> [accordion] E-commerce
>
> Physical goods sold online, branded merchandise, print-on-demand products, and online retail stores.

> [accordion] Online services
>
> Coaching and consulting, premium research and analytics, agency retainers, and freelance service packages.

> [accordion] Platforms and marketplaces
>
> Platforms that onboard sub-merchants and collect payments on their behalf using Bachs connected accounts, with proper agreements in place.

***

## Prohibited businesses

The following categories are not permitted on Bachs. This list is not exhaustive. We reserve the right to restrict any account that presents significant compliance, regulatory, fraud, or chargeback risk.

> [accordion] Illegal or high-risk activities
>
> Illegal goods or services of any kind, drugs and controlled substances, counterfeit goods, products that violate copyright or trademark rights, age-restricted goods sold without proper verification.

> [accordion] Financial and regulated services
>
> Gambling and games of chance, mystery boxes and random pack openings, unlicensed financial services, unregistered securities offerings, investment funds and high-yield programs, unregulated trading or signals services.

> [accordion] Fraudulent or deceptive practices
>
> Fake reviews or manufactured social proof, review manipulation platforms, selling or brokering customer data, cloaking services designed to bypass platform bans, services built to circumvent third-party platform restrictions.

> [accordion] Harmful categories
>
> Malware, spyware, or exploit distribution, unauthorized access tools, unverified medical or pharmaceutical claims, services targeted at minors without appropriate safeguards.

***

## Compliance requirements

Bachs works with global payment infrastructure partners, so all businesses on the platform must comply with:

* Card network rules (Visa and Mastercard policies) for any card payment flows
* Applicable crypto compliance standards for any crypto-enabled payment flows

> [!NOTE]
>
> You remain responsible for your own tax and regulatory obligations for your business.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.