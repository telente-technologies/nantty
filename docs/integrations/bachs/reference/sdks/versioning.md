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

# SDK versioning and support

> How official Bachs SDKs are versioned, how SDK versions relate to the API version, and which runtimes are supported.

## Semantic versioning

Official Bachs SDKs follow [semantic versioning](https://semver.org). For a version `MAJOR.MINOR.PATCH`:

* **Major** releases can break your code, for example by renaming a method or changing a type. Read the changelog before you upgrade.
* **Minor** releases add features, such as a new resource or method, without breaking existing code.
* **Patch** releases fix bugs.

Pre-releases let you try a version before it is final. For Node.js, a version with a hyphen, such as `1.1.0-rc.1`, is a pre-release, published under the npm `next` tag, so `npm install @bachs/sdk` never installs one. For Python, versions such as `1.1.0rc1` are pre-releases, and `pip install bachs` never installs one. Install a pre-release by name only when you want to try it.

## SDK and API versions

The SDK version and the API version are separate. The API is versioned in its path, `/v1`. SDK 2.x calls API `/v1`, as 1.x did.

When the API adds a field, you can read it from the response before an SDK release types it: responses keep fields the SDK does not know about yet. When the API adds an endpoint, the SDK adds it in a minor release. Until then, call the endpoint [directly](https://docs.bachs.io/api-reference/overview.md).

## Supported runtimes

| SDK | Runtime | Tested on |
| - | - | - |
| `@bachs/sdk` 2.x | Node.js 22 or later | Node.js 22 and 24 |
| `bachs` 2.x | Python 3.10 or later | Python 3.10, 3.11, 3.12, 3.13 and 3.14 |

The Node.js SDK uses the `fetch` and `crypto` built into Node.js. The Python SDK is built on `httpx`, and its async client runs on asyncio or trio. Both are for servers only and do not support browsers.

## Upgrade

Check the version you have:

```bash Node.js theme={"dark"}
npm ls @bachs/sdk
```

```bash Python theme={"dark"}
pip show bachs
```

Update within your current major version:

```bash Node.js theme={"dark"}
npm install @bachs/sdk@^2
```

```bash Python theme={"dark"}
pip install --upgrade "bachs>=2,<3"
```

### Upgrade from 1.x to 2.0

2.0 is the first release under the shared SDK foundations, so both SDKs changed their public shape at once. Nothing changed in what they send to the API.

**Node.js** has one breaking change. On `BachsApiError` and `BachsResponseError`, the HTTP status code is `statusCode` instead of `status`, and on `BachsNetworkError` it is `responseStatusCode` instead of `responseStatus`. `errorCode` is unchanged. Everything else in 2.0 is new rather than changed: `environment` is optional, `listAll` walks every page, and there is a `logger` option.

**Python** changed how you write requests and read responses:

* Request fields are keyword arguments: `bachs.payouts.create(destination="pd_123", amount="50.00")` instead of a dictionary.
* Responses are typed objects: `payout.status` instead of `payout["status"]`. Use `.to_dict()` where you need the dictionary.
* The HTTP status code on errors is `status_code` instead of `status`, and `response_status_code` instead of `response_status` on `BachsNetworkError`. `error_code` is unchanged.
* `environment` is optional, `list_all` walks every page, and the SDK logs through the `bachs` logger.

Every release is listed in each SDK's changelog: [Node.js](https://github.com/bachsdev/bachs-node/blob/main/CHANGELOG.md) and [Python](https://github.com/bachsdev/bachs-python/blob/main/CHANGELOG.md). Major releases are also announced in the [product changelog](https://docs.bachs.io/changelog/product.md).

> [!WARNING]
>
> `@bachs/sdk` version `0.0.1` on npm and `bachs` version `0.0.1` on PyPI are empty placeholders. If your lockfile has either, upgrade to 2.0.0 or later.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.