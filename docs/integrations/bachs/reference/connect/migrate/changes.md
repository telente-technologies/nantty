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

# Every change in the new Connect

> Old to new, for every endpoint, field, value, webhook and error that changes.

This page lists every change between the current Connect API and the new one, and what stays the same. Use it as a checklist against your code. For the order to make the changes in, see [Move your integration](https://docs.bachs.io/connect/migrate/steps.md).

***

## Creating and updating an account

| Today | New Connect |
| - | - |
| `configuration: {merchant: {capabilities: {...}}, recipient: {capabilities: {...}}}` on `POST /v1/accounts` and `POST /v1/accounts/{account_id}` | `capabilities: {usd_card_payments: {requested: true}}`. Sending `configuration` returns `400 configuration_not_used`. |
| A role named with no capabilities under it asked for everything the role allowed | Naming nothing asks for nothing. Ask for each capability by name. |
| `payouts` and `transfers` asked for one by one | Asking for any way of taking payments also asks for `payouts` and `platform_transfers`. You can ask for `payouts` alone for an account that only receives money from you. |
| `dashboard: "light"` | `dashboard: "express"`. Chosen at creation and cannot be changed: `400 dashboard_cannot_be_changed`. |
| A `fields` key we do not know is dropped | Refused: `400 INVALID_REQUIREMENT_FIELD`, one entry per key with `code: unknown_field`. |
| `fields.persons[]` with `id_numbers`, `id_number`, `id_type` | `fields.persons[]` with `bvn` for a Nigerian person. The ID itself comes from the person's identity link. |
| `responsibilities.fees.collector`, `responsibilities.losses.collector` | Unchanged. Both are fixed at creation. Bachs covers losses only on an account that takes payments. |
| `requested: false` to withdraw a capability not yet live, `international` under `payouts` | Unchanged. |

```json Today theme={"dark"}
{
  "contact_email": "ada@example.com",
  "configuration": {
    "merchant": { "capabilities": { "card_collection": { "requested": true } } },
    "recipient": { "capabilities": { "payouts": { "requested": true }, "transfers": { "requested": true } } }
  },
  "dashboard": "light"
}
```

```json New Connect theme={"dark"}
{
  "contact_email": "ada@example.com",
  "capabilities": { "usd_card_payments": { "requested": true } },
  "dashboard": "express"
}
```

The `fields` keys we accept:

* **Account:** `business_profile.url`, `business_profile.product_description`, `business_profile.product_category`, `business_profile.support_email`, `tos_acceptance.date`, `tos_acceptance.ip`, `company.documents.refund_policy`.
* **Company:** `company.registered_name`, `company.registration_number`, `company.structure`, `company.industry`, `company.address.line1`, `.city`, `.state`, `.postal_code`, `company.tax_identification_number`, `company.documents.registration`, `.memart`, `.status_report`, `.constitution`.
* **Person** (in `persons[]`): `first_name`, `last_name`, `dob`, `email`, `phone`, `nationality`, `address.line1`, `.city`, `.state`, `.postal_code`, `bvn` and `nin` (Nigeria only), `proof_of_address`.
* **Payout bank:** `payout_destination`, where you collect the account's details.

***

## Capability names

| Today | New Connect |
| - | - |
| `card_collection` | `usd_card_payments` |
| `ngn_card_collection` | `ngn_card_payments` |
| `bank_transfer` | `ngn_bank_transfer_payments` |
| `mobile_money` | `mobile_money_payments` |
| `crypto` | `crypto_payments` |
| `transfers` | `platform_transfers` |
| `virtual_accounts` | `ngn_virtual_accounts` |
| `payouts` | `payouts` (unchanged) |

Sending a name from the left column returns `400 capability_renamed`, with the new name in the message.

The new names appear in `capabilities`, `enabled_capabilities` and `requirements.entries[].restricts_capabilities` on `GET /v1/accounts/{account_id}`, and in the responses to create, update and reject. The account object has no `configuration` key.

> [!WARNING]
>
> For now `GET /v1/accounts/{account_id}/capabilities`, the account list `GET /v1/accounts` and the `capability.updated` webhook still use the names in the left column. Accept both names until we tell you this is fixed.

***

## Capability status codes

A capability's `status` keeps the same values: `active`, `pending`, `restricted`, `unsupported`, `rejected`. The `code` in `status_details` is now one of Stripe's own codes where one fits. If you check these codes, map them as below. This applies on the old and the new Connect.

| Old code | New |
| - | - |
| `requirements_outstanding` | `requirements_past_due` |
| `determining_status` | `status: "pending"` with `requirements_pending_verification` |
| `platform_disabled` | `restricted_other` |
| `review_requested` | `status: "pending"` with `requirements_pending_verification` |
| `account_suspended` | `status: "rejected"` with `rejected_other` |
| `turned_off_by_merchant` | `status: "unrequested"`, no `status_details` |
| `rejected_incomplete_verification`, `rejected_suspicious_identity`, `rejected_duplicate_account` | `rejected_other` |
| `rejected_platform_fraud`, `rejected_platform_terms_of_service` | `rejected_fraud`, `rejected_terms_of_service`: the code follows the `reason` you sent when you rejected the account |

No longer sent: `compliance_evaluation_error`, `card_country_unsupported`, `unsupported_entity_type`, `unsupported_region`.

While `payouts` is off, `platform_transfers` reads the same status and code as `payouts`. `capability.updated` is also sent when only the code changes.

***

## Dashboards

| Today | New Connect |
| - | - |
| `light` | `express`: a short-lived login link into a simple view of the account. Login links work only for `express`. |
| `full` | `full`. Only for an account whose losses Bachs covers and that pays its own fees. |
| `none` | `none` |

You collect an account's details only when you cover its losses and its dashboard is `none`. Read who collects on the account as `responsibilities.requirements.collector` (`platform` or `bachs`). It cannot be set.

***

## Your own account

| Today | New Connect |
| - | - |
| `connect_available` on `GET /v1/accounts/me` | Removed. Every registered business on its own account can create connected accounts, with nothing to apply for, so the field only ever said yes. Create connected accounts without checking it. |

***

## Persons and identity

| Today | New Connect |
| - | - |
| `POST /v1/accounts/{account_id}/persons` with `id_numbers`, `id_number`, `id_type`, `country` | Same path. Send `bvn`. Those keys return `400 VALIDATION_ERROR`. |
| `relationship.percent_ownership`, `relationship.title` | Not kept. Roles are `representative`, `owner`, `director`. |
| Response `id_number_provided` | Response `bvn_provided` |
| `POST .../persons/{person_id}/documents` with `document: primary_verification` (an ID photo) | `400 document_not_accepted`. Only `secondary_verification` (proof of address) can be attached. |
| — | `POST .../persons/{person_id}/identity_link` returns the person's link. `/identity_link/rotate` replaces it. `/identity_link/email` has us email it to the person. |
| `identity_check` `status`: `not_submitted`, `processing`, `in_review`, `action_required`, `approved`, `declined`, with `step` and `submitted_at` | `status`: `none`, `waiting_on_person`, `in_review`, `approved`, `declined`, `not_finished`, `id_expired`, with `person`, `link`, `note`, `updated_at`. After `declined`, `not_finished` or `id_expired`, ask again for a new link. |

```json persons, new Connect theme={"dark"}
{
  "first_name": "Ada",
  "last_name": "Obi",
  "dob": "1990-04-12",
  "address": { "line1": "1 Marina", "city": "Lagos", "state": "Lagos", "country": "NG" },
  "bvn": "22222222222",
  "relationship": { "representative": true, "owner": true }
}
```

***

## Tasks and requests for information

| Today | New Connect |
| - | - |
| `GET /v1/accounts/{account_id}/tasks`, `POST .../tasks/{task_id}/answer` | `GET /v1/accounts/{account_id}/rfis`, `POST .../rfis/{rfi_id}/answers`. Available now on every platform. |
| Task `status`, `rounds`, `holds_capabilities` | Request `state`: `waiting_on_merchant`, `waiting_on_us`, `closed`. Question `status`: `requested`, `answered`, `closed`. Nothing is held. |
| `account.tasks_requested` webhook | No longer sent. Read `/rfis`. |
| `/requirements/verifications`, `/compliance/status` | Read `requirements` on the account, and use `identity_check` or the identity links. |

```json POST /v1/accounts/{account_id}/rfis/{rfi_id}/answers theme={"dark"}
{
  "answers": [
    { "question_id": "qst_A1", "text": "We sell event tickets." },
    { "question_id": "qst_A2", "file_ids": ["file_7Hq"] }
  ]
}
```

Upload each file first with `POST /v1/files` and `X-Account-Id` set to the account.

***

## Links

| Today | New Connect |
| - | - |
| `type: onboarding` for any account | Only for an account that takes payments, or whose losses Bachs covers. Otherwise `400 ONBOARDING_LINK_IS_FOR_SELLERS`. |
| An onboarding link for a payout-only account, to collect its bank | `type: payout_destination`. Available now on every platform. |
| A link can be opened again until it runs out | It opens once. Reloading the page in the same session still works. |
| A new link cancels the older ones | It does not. Each runs out on its own. |

Create a link when the person taps your button, and send them to its `url` straight away. Never email a link to be opened later. When a link has run out, the page sends the person to your `refresh_url`: make a new link there.

***

## Webhooks

| Event | Change |
| - | - |
| `account.updated` | Same shape. `dashboard` reads `express` where it used to read `light`. |
| `capability.updated` | Same shape. `capability` still uses today's names for now. |
| `account.tasks_requested` | No longer sent. |
| `transfer.created`, `payout.*`, `payout_destination.*` | Unchanged. |

***

## Errors

Every error has the same body: `{"detail": "...", "error_code": "..."}`.

| Status | `error_code` | When |
| - | - | - |
| 400 | `configuration_not_used` | You sent `configuration`. |
| 400 | `capability_renamed` | You sent a capability name from before. |
| 400 | `INVALID_REQUIREMENT_FIELD` | A `fields` key we do not know (`code: unknown_field`). |
| 400 | `VALIDATION_ERROR` | A persons body with a key we do not know. |
| 400 | `document_not_accepted` | An ID photo attached to a person. |
| 400 | `ONBOARDING_LINK_IS_FOR_SELLERS` | An onboarding link for an account that only receives money from you. |
| 400 | `dashboard_cannot_be_changed` | Changing `dashboard` after creation. |
| 400 | `full_dashboard_needs_bachs_losses`, `full_dashboard_pays_own_fees`, `platform_losses_need_platform_fees`, `bachs_losses_need_payments` | A mix of losses, fees and dashboard that puts control and loss in different hands. |

***

## What stays the same

* API keys, scopes, and acting as an account with `X-Account-Id`.
* `contact_email` is required and must be the person's own email.
* Account ids, reading an account with `GET /v1/accounts/{account_id}`, and the `requirements` buckets (`currently_due`, `eventually_due`, `past_due`, `pending_verification`, `errors`, `entries`).
* Transfers, payouts, payout destinations, balances, refunds, disputes, split payments, platform fees and markup.
* Login links for `express` accounts and invites for `full` accounts.
* Closing an account with `DELETE /v1/accounts/{account_id}`. Closing deletes nothing: the account's history stays readable.
* Rejecting your own account with `POST /v1/accounts/{account_id}/reject` (`fraud`, `terms_of_service` or `other`). Every capability then reads `status: "rejected"`, with the `status_details` code that matches the `reason` you sent: `rejected_fraud`, `rejected_terms_of_service` or `rejected_other`. Available now on every platform.
* Webhook endpoints, signing and retries.
* Capabilities already on stay on when your platform moves.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.