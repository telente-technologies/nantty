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

# Move your integration to the new Connect

> The changes to make, in order, and how to test them in sandbox before your platform is switched.

This page walks you through moving your integration, one change at a time, and how to test it in sandbox. Every change is listed in [Every change in the new Connect](https://docs.bachs.io/connect/migrate/changes.md).

**1. Create accounts with capabilities**

Replace `configuration` with a top-level `capabilities` object, using the new capability names.

```bash theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/accounts \
  -H "Authorization: Bearer sk_sandbox_..." \
  -H "Content-Type: application/json" \
  -d '{
    "contact_email": "ada@example.com",
    "country": "NG",
    "entity_type": "individual",
    "capabilities": { "usd_card_payments": { "requested": true } },
    "dashboard": "express"
  }'
```

`payouts` and `platform_transfers` are asked for with it. For an account that only receives money from you, ask for `payouts` alone:

```json theme={"dark"}
{ "contact_email": "tunde@example.com", "capabilities": { "payouts": { "requested": true } } }
```

The response is the account object, with the new names and no `configuration` key:

```json theme={"dark"}
{
  "id": "acct_3Wq8ZfT1yHnJ5sVe",
  "capabilities": {
    "usd_card_payments": { "status": "restricted", "status_details": [{ "code": "requirements_past_due", "resolution": "provide_info" }], "requested": true, "goes_live_automatically": false },
    "payouts": { "status": "restricted", "status_details": [{ "code": "requirements_past_due", "resolution": "provide_info" }], "requested": true, "goes_live_automatically": false, "international": false },
    "platform_transfers": { "status": "restricted", "status_details": [{ "code": "requirements_past_due", "resolution": "provide_info" }], "requested": true, "goes_live_automatically": false }
  },
  "requirements": {
    "currently_due": ["business_profile.url", "persons.per_3a91c0d7.identity_check"],
    "entries": [
      { "field": "persons.per_3a91c0d7.identity_check", "status": "currently_due",
        "restricts_capabilities": ["usd_card_payments", "payouts"], "errors": [], "resolution": "api" }
    ]
  },
  "responsibilities": {
    "fees": { "collector": "bachs" },
    "losses": { "collector": "platform" },
    "requirements": { "collector": "bachs" }
  },
  "dashboard": "express"
}
```

**2. Read the new names**

Find every place you read capability names (`capabilities`, `enabled_capabilities`, `restricts_capabilities`) or compare `dashboard` with `light`. Accept the new names. Where you read `/capabilities`, the account list or `capability.updated`, accept both old and new names for now.

**3. Send people in the new shape**

Send `bvn` instead of `id_numbers`, `id_number` and `id_type`. Drop `country`, `percent_ownership` and `title`. Read `bvn_provided` instead of `id_number_provided`.

**4. Send identity links instead of IDs**

Stop attaching ID photos. Get each person's link and give it to them, or ask us to email it:

```bash theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/accounts/acct_3Wq8ZfT1yHnJ5sVe/persons/per_3a91c0d7/identity_link \
  -H "Authorization: Bearer sk_sandbox_..."
```

```json theme={"dark"}
{ "person_id": "per_3a91c0d7", "link": "https://..." }
```

**5. Answer requests for information**

Read `GET /v1/accounts/{account_id}/rfis` and answer with `POST /v1/accounts/{account_id}/rfis/{rfi_id}/answers`. Stop calling `/tasks`, `/requirements/verifications` and `/compliance/status`: read `requirements` on the account instead. You can do this step today, before your platform moves.

**6. Use the right link for each account**

Create `onboarding` links only for accounts that take payments. For accounts that only receive money from you, create `payout_destination` links. Create every link when the person taps your button, and make a new one at your `refresh_url`.

**7. Test in sandbox, then tell us**

Ask us to switch your sandbox platform to the new Connect and run the checklist below. When it passes, tell us and we switch your live platform. Every account under it moves at once.

***

## Sandbox checklist

* [ ] An account created with `capabilities` and a payment capability shows the new names, no `configuration`, and `payouts` and `platform_transfers` asked for with it.
* [ ] A payout-only account asks for nothing, and `payouts` goes on.
* [ ] Sending `configuration` returns `400 configuration_not_used`.
* [ ] Sending `card_collection` returns `400 capability_renamed`.
* [ ] A misspelt `fields` key returns `400 INVALID_REQUIREMENT_FIELD`.
* [ ] A person added with `bvn` reads back with `bvn_provided: true`.
* [ ] A person's identity link opens the identity check.
* [ ] Your code handles every `identity_check` status.
* [ ] An onboarding link opens once; the second open goes to your `refresh_url`.
* [ ] A `payout_destination` link works for a payout-only account, and an onboarding link for it is refused.
* [ ] You can read and answer a request for information (ask us to raise a test one).
* [ ] Your webhook handler accepts both old and new capability names in `capability.updated`.
* [ ] Rejecting a test account makes every capability read `status: "rejected"`, with the `status_details` code that matches the `reason` you sent, such as `rejected_fraud`.
* [ ] Transfers, payouts and payout destinations work as before.

***

## Questions platforms ask while moving

### Does a payout-only account need an onboarding link?

No. Create the account with `payouts`, or `payouts` and `platform_transfers`, and both are active as soon as it is created. It owes nothing, and an onboarding link for it is refused with `400 ONBOARDING_LINK_IS_FOR_SELLERS`. See [Capabilities](https://docs.bachs.io/connect/capabilities.md#what-changes-it).

### How does a payout-only account get its bank?

Two ways. Send your user a payout destination link, `POST /v1/accounts/{account_id}/account-links` with `type: "payout_destination"`: one Bachs page where they add their bank and nothing else. Or, where you collect, send `payout_destination` in `fields` on `POST /v1/accounts/{account_id}`. A bank can be used as soon as it is saved. See [Who chooses the bank](https://docs.bachs.io/connect/payouts.md#who-chooses-the-bank).

### Can a direct charge send a plain amount and currency?

Yes, inside `pricing`: `"pricing": { "currency": "NGN", "amount": "5000.00" }`. You need no product or `product_cart`. There is no top-level `amount` or `currency`. See [Charge an amount without a product](https://docs.bachs.io/connect/reference/money.md#charge-an-amount-without-a-product).

### Does checkout metadata come back in checkout.completed on a direct charge?

Yes. The `metadata` you set on the checkout session comes back in `data.metadata`, and the event's `account` is the connected account. See [Metadata on a direct charge](https://docs.bachs.io/connect/reference/money.md#metadata-on-a-direct-charge).

### Is event\_source all enough to receive connected accounts' events?

Yes, if the endpoint is created on your platform, without `X-Account-Id`, and its `event_types` lists every event you want. See [Connect events](https://docs.bachs.io/guides/webhooks/overview.md#connect-events).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.