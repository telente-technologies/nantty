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

# Take Connect live

> What changes between sandbox and production for a platform, and what to check first.

Build with Connect in sandbox first. To go live, your account must be a registered business in production. Then point the same integration at `https://api.bachs.io` with an `sk_live_` key instead of `https://sandbox-api.bachs.io` with `sk_sandbox_`. Sandbox and production are isolated, so nothing crosses over: not accounts, not balances, not keys.

What changes is that everything is real. Verification is checked against real records, capabilities go live only when their real checks pass, and a transfer moves real money that cannot be reversed.

***

## Before your first account

**1. Confirm your live account can create accounts**

Your live account must be a registered business that is not rejected or closed. Sandbox access says nothing about live. Check your live account:

```bash theme={"dark"}
curl https://api.bachs.io/v1/accounts/me \
  -H "Authorization: Bearer sk_live_..."
```

`enabled_capabilities` has to include `connect`. See [Become a platform](https://docs.bachs.io/connect/become-a-platform.md).

**2. Scope your production keys deliberately**

A production key needs `connected_accounts:write` to create accounts, `transfers:write` to move money, and `payouts:write` to withdraw. Grant what the integration uses and no more. See [API keys and authentication](https://docs.bachs.io/authentication.md).

**3. Point your webhook endpoint at production and set event\_source**

Endpoints do not carry across environments. Create the production endpoint with `event_source` set to `connect` or `all`, or you will receive nothing about your accounts. See [Connect webhooks](https://docs.bachs.io/connect/reference/fields.md#webhooks).

**4. Decide what each account can do, who covers it and who logs in**

Ask only for the capabilities each account needs: in production that decides what the person behind it gives, and how soon it goes live. Choose who covers its losses, who pays its fees and its dashboard. All three are fixed at creation, so decide before your first live account. See [What an account owes](https://docs.bachs.io/connect/reference/fields.md#what-an-account-owes), [Who covers losses and pays fees](https://docs.bachs.io/connect/responsibilities.md) and [Give an account a dashboard](https://docs.bachs.io/connect/seller-dashboard.md).

**5. Verify your signature check against a live delivery**

Signing secrets are per endpoint, so the live endpoint has a different one. A verification step that silently passes in sandbox and fails in production is the most common go-live failure.

***

## Before you move money

* **Trigger transfers on settlement, not on the charge succeeding.** This works in sandbox where balances settle quickly and fails in production where they do not. See [Balances](https://docs.bachs.io/connect/balances.md).
* **Send an `Idempotency-Key` on every transfer and withdrawal.** A retry without one pays twice.
* **Never treat a `5xx` as a failure.** Read the current state before retrying.
* **Decide when you transfer a seller's share.** Once it is transferred and withdrawn, a reversal cannot recover it. See [How money moves](https://docs.bachs.io/connect/money-movement.md).

***

## What does not change

The API paths and request shapes are the same. Production capability review, settlement timing, and real money movement still need live-specific handling.

## What does change

How capabilities switch on. In sandbox, a capability you ask for is `active` at creation, with no review. In production, it reads `restricted` while the account owes details, `pending` while we check them, and `active` once the checks pass and, for some capabilities, our team has reviewed them. See [How a capability goes live](https://docs.bachs.io/connect/reference/fields.md#how-each-capability-goes-on). An integration that assumes a capability is usable immediately after creation, because that is what it saw in sandbox, will find it is not in production until then. See [Testing](https://docs.bachs.io/connect/testing.md) for exactly what sandbox grants and what it does not.

***

## Related

* [Sandbox](https://docs.bachs.io/integrate/sandbox.md)
* [API keys and authentication](https://docs.bachs.io/authentication.md)
* [Connect webhooks](https://docs.bachs.io/connect/reference/fields.md#webhooks)
* [How money moves](https://docs.bachs.io/connect/money-movement.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.