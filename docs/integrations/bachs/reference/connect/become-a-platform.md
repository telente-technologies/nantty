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

# Become a platform: who can use Connect

> Who can create connected accounts, how to check that your account can, and what you choose for each account you create.

Any registered business with its own Bachs account can create connected accounts. There is nothing to apply for and nothing to switch on.

| Environment | Who can use Connect |
| - | - |
| Sandbox | Every account, so you can build and test before you register a business. |
| Live | A registered business (`entity_type: "company"`). An account signed up as an individual upgrades to a business first. |

A rejected or closed account cannot act as a platform, and neither can a connected account: accounts do not nest.

*Image: Upgrading to a registered business makes the entity a company, one way; that unlocks Connect in sandbox and starts the business requirements, then production review, which either sends you back for outstanding requirements or turns Connect on in production.*

***

## Upgrade to a registered business

An individual account that calls a Connect endpoint in live mode gets `403 CONNECT_NEEDS_A_BUSINESS`. Upgrade it to a business in the dashboard.

> [!WARNING]
>
> Upgrading converts your account from an individual to a company. This is immediate and cannot be reversed.
>
> What your account owes depends on its entity type, so every capability you already hold is read again as a company and its company details become due. Capabilities already active stay active.

An individual account that already has connected accounts keeps using Connect, so the accounts it already runs do not stop.

***

## Check that your account can create accounts

`GET /v1/accounts/me`

```json theme={"dark"}
{
  "id": "acct_7KpQ2mNv4XbR9dLc",
  "name": "Northwind Technologies",
  "country": "NG",
  "enabled_capabilities": ["connect", "payouts"],
  "balance_currencies": ["NGN", "USD"]
}
```

`connect` in `enabled_capabilities` means your account can act as a platform in the environment whose key you used. It is not a capability you request: we list it so integrations that already check for it keep working.

***

## What being a platform gates

Needs your account to be a platform:

* Creating an account
* Creating an account link
* Writing an account's details
* Transferring to an account

Does not need it:

* Reading accounts, their balances and their capabilities
* Charges collected by accounts you already have, because an account's own capabilities decide what it can do
* An account link already created, so an account part way through onboarding can finish
* Transferring from an account back to you, because you may still owe refunds on what you collected

If your account stops being a platform, for example because it was rejected, the endpoints it gates return `403 CONNECT_CAPABILITY_NOT_ENABLED`.

***

## Next

Before your first account, decide how each one will be set up: what it asks for, who covers its losses and whether its person logs in. See [Choose your Connect setup](https://docs.bachs.io/connect/choose-your-integration.md).

***

## Related

* [Choose your Connect setup](https://docs.bachs.io/connect/choose-your-integration.md)
* [Capabilities](https://docs.bachs.io/connect/capabilities.md)
* [Fees](https://docs.bachs.io/connect/fees.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.