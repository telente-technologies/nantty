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

# Account fields: everything on a connected account

> Every field you send to open and update a connected account, every capability, status and reason code, the requirements block, people, links, identity checks, dashboards and requests for information.

The complete reference for a connected account. The ideas behind it are on [Connected accounts](https://docs.bachs.io/connect/accounts.md), [Capabilities](https://docs.bachs.io/connect/capabilities.md), [Requirements](https://docs.bachs.io/connect/requirements.md), [Onboarding](https://docs.bachs.io/connect/onboarding.md) and [Give your users a dashboard](https://docs.bachs.io/connect/seller-dashboard.md). Every error is on [Connect errors](https://docs.bachs.io/connect/reference/errors.md). The full request and response schemas are in the [API reference](https://docs.bachs.io/api-reference/accounts/create-an-account.md).

## Open an account

`POST /v1/accounts` · scope `connected_accounts:write` · returns `201`

| Field | Type | Notes |
| - | - | - |
| `contact_email` | string, required | The person's own email. Yours, a teammate's or any address on your domain is refused with `400 email_not_persons_own`. |
| `display_name` | string | The account's name, as you see it. |
| `first_name`, `last_name` | string | Name the representative. |
| `country` | string | Defaults to your platform's country. Decides what the account owes and where it can be paid. |
| `entity_type` | `individual` or `company` | Can change while the account is onboarding. `business` is read as `company`. |
| `capabilities` | object | `{"<name>": {"requested": true}}`. Naming nothing asks for nothing. See [Capabilities](#capabilities). |
| `responsibilities` | object | `losses.collector` and `fees.collector`. Fixed. See [Responsibilities](#responsibilities). |
| `dashboard` | `none`, `express` or `full` | Defaults to `none`. Fixed. See [Dashboard](#dashboard). |
| `dashboard_features` | object | The switches. See [Dashboard](#dashboard). |

Sending `configuration` is refused with `400 configuration_not_used`: what an account owes follows from its capabilities. An account cannot open accounts of its own (`403`). Treat the account id as an opaque string: new ids start `acct_`, older ones do not.

## Act as an account

Send the account's id in `X-Account-Id` on any API-key call. The call then reads and writes that account's balance and owns what it creates: a checkout becomes the account's sale, a transfer comes out of its balance.

* The account's parent must be your platform. Any other id, and an id that does not exist, return the same `403`.
* It grants nothing. The account still needs the capability, and your key still needs the scope.
* A misspelled or missing header is not an error. The call runs as your platform.

## Update an account

`POST /v1/accounts/{account_id}` · scope `connected_accounts:write`

Keys you leave out are not touched.

| Field | Does |
| - | - |
| `display_name`, `contact_email`, `entity_type` | Change contact details. |
| `capabilities` | Ask for a capability, or withdraw one not yet active with `{"requested": false}`. |
| `fields` | Send what the account owes, where you collect. See [Send fields](#send-fields). |
| `dashboard_features` | Change the switches, where you cover losses. |
| `balance_currencies` | `{"NGN": true}` adds a currency the account holds, `false` removes it. USD is always held. See [Balance currencies](https://docs.bachs.io/for-you/supported-currencies.md#balance-currencies). |
| `fee_preference` | `org_pays` (the account bears our fee) or `customer_pays` (added on top). Read back as `fee_handling`. |

Contact details and capability asks are applied before `fields`. Only one write to an account runs at a time: another still saving returns `409 account_write_in_progress`.

## Read an account

`GET /v1/accounts/{account_id}` · scope `connected_accounts:read`

Returns `capabilities`, `requirements`, `responsibilities`, `dashboard`, `dashboard_features` and `dashboard_access`, with `enabled_capabilities` listing the active ones. `?include=requirements.values` adds what was given, as `requirements.values` and `requirements.persons`; a BVN is listed as given and never echoed. Any other `include` returns `400 invalid_include`.

`GET /v1/accounts` lists your accounts. List items leave out `capabilities` and `requirements`.

```json theme={"dark"}
{
  "id": "acct_3Wq8ZfT1yHnJ5sVe",
  "country": "NG",
  "entity_type": "individual",
  "enabled_capabilities": ["payouts"],
  "capabilities": {
    "ngn_card_payments": {
      "status": "restricted",
      "requested": true,
      "goes_live_automatically": false,
      "status_details": [{ "code": "requirements_past_due", "resolution": "provide_info" }]
    },
    "payouts": { "status": "active", "requested": true, "goes_live_automatically": true, "status_details": null, "international": false }
  },
  "requirements": { "currently_due": ["business_profile.url"], "eventually_due": [], "past_due": [], "pending_verification": [], "errors": [], "current_deadline": null, "entries": [] },
  "responsibilities": {
    "fees": { "collector": "bachs" },
    "losses": { "collector": "bachs" },
    "requirements": { "collector": "bachs" }
  },
  "dashboard": "express"
}
```

## Capabilities

| Name | Lets the account |
| - | - |
| `usd_card_payments` | Take Visa and Mastercard payments charged in USD, GBP, EUR, CAD or AUD |
| `ngn_card_payments` | Take Nigerian cards charged in NGN |
| `ngn_bank_transfer_payments` | Take payments by bank transfer in NGN |
| `mobile_money_payments` | Take mobile money payments |
| `crypto_payments` | Take crypto payments |
| `payouts` | Be paid out to a bank account or wallet |
| `platform_transfers` | Send and receive transfers with your platform |
| `ngn_virtual_accounts` | Have its own NGN account number for deposits. Nigeria only |

* The names ending in `_payments` are the ways of taking payments. Asking for any of them also asks for `payouts` and `platform_transfers`.
* A name from before, such as `card_collection`, is refused with `400 capability_renamed`, and the message names the new one. An unknown name is refused with `400 unknown_capability`.
* `requested: false` withdraws a capability that is not active. Withdrawing an active one is refused with `400 capability_active`, and one our team turned off with `400 capability_disabled`. Only the platform can withdraw.
* `goes_live_automatically` is `false` when our team decides as well: on every way of taking payments.
* `international` is on `payouts` only. `{"payouts": {"international": true}}` allows payouts to mobile money and to banks outside Nigeria, and asks the account for an email and address (for a company: `company.address.line1`, `.city`, `.country`). Only your platform can set it (`400 capability_option_platform_only`); on another capability it is refused with `400 capability_option_not_supported`; `requested: false` with `international: true` is `422 VALIDATION_ERROR`. A default for new accounts is in **Settings → Connect** in the dashboard.

> [!WARNING]
>
> For now, `GET /v1/accounts/{account_id}/capabilities`, the account list and the `capability.updated` webhook still use the names from before (`card_collection`, `ngn_card_collection`, `bank_transfer`, `mobile_money`, `crypto`, `transfers`, `virtual_accounts`). Accept both. See [Every change](https://docs.bachs.io/connect/migrate/changes.md#capability-names).

### Status

| `status` | Meaning |
| - | - |
| `active` | On. The account can use it. Gate features on this and nothing else. |
| `pending` | Nothing is owed. We are checking what was given, or deciding. |
| `restricted` | Off. The account owes something, or it is paused or under review. The dashboard shows it as **Inactive**. |
| `unsupported` | Not offered to this account: its country, or our team decided it is not available to this business. The account is not rejected. |
| `rejected` | The account was rejected. Every capability on it reads `rejected`. |
| `unrequested` | Not asked for. |

### status\_details

A list of `{code, resolution, message}`, `null` when the capability is active. Branch on `resolution`. `message` is a sentence you can show your user.

| `resolution` | Do |
| - | - |
| `provide_info` | The account owes something. Read `requirements`. |
| `contact_support` | Contact us. |
| `no_resolution` | Nothing the account can do. Wait, or it is final. |

| `status` | `code` | `resolution` | Meaning |
| - | - | - | - |
| `restricted` | `requirements_past_due` | `provide_info` | Details are owed, or a deadline passed. After a deadline it stays off until our team switches it back on, even once the details are in. On `usd_card_payments`, the second ID or an answer to our card partner, which `requirements` does not list. |
| `restricted` | `restricted_other` | `no_resolution` | Stopped by our card partner, or the account is closed. |
| `pending` | `requirements_pending_verification` | `no_resolution` | Being checked, waiting for a decision, or held by our team to review the account (payouts held this way also stop `platform_transfers`). |
| `unsupported` | `unsupported_country` | `no_resolution` | Not offered in the account's country. |
| `unsupported` | `unsupported_business` | `no_resolution` | Our team decided it is not available to this business. |
| `rejected` | `rejected_fraud`, `rejected_terms_of_service`, `rejected_listed`, `rejected_other` | `contact_support` | We rejected or suspended the account. |
| `rejected` | `rejected_platform_other` | `no_resolution` | You rejected the account, or your platform was stopped. |

### How each capability goes on

| Capability | Goes on when | Our team decides |
| - | - | - |
| `payouts`, on an account that only receives money from you | At once | No |
| `ngn_virtual_accounts`, on an account that only receives money from you | The person's name and BVN agree with the bank's records | No |
| `platform_transfers`, on an account that only receives money from you | At once, when you open the account | No |
| `payouts`, `ngn_virtual_accounts`, on an account that takes payments or that Bachs covers | Everything owed is in and accepted | No |
| `platform_transfers`, on an account that takes payments or that Bachs covers | `payouts` goes on. It is never active while `payouts` is not | No |
| `ngn_card_payments`, `ngn_bank_transfer_payments`, `mobile_money_payments`, `crypto_payments` | Everything owed is in and accepted | Yes |
| `usd_card_payments` | Our team approves it, the account gives a second ID document, and our card partner approves it | Yes |

On `usd_card_payments`, the status reads `pending` (`requirements_pending_verification`) while we check, while it waits for our approval and while it is with our card partner, and `restricted` (`requirements_past_due`) while the second ID or an answer to our card partner is owed. If our card partner refuses it, it reads `restricted` with `restricted_other`.

**An account that only receives money from you** (`payouts`, with or without `platform_transfers`) has both active as soon as it is created, before it has a bank. It needs no onboarding link, and one is refused with `400 ONBOARDING_LINK_IS_FOR_SELLERS`. Give it a bank by sending `payout_destination` in `fields`, where you collect, or by sending your user a [`payout_destination` link](#account-links).

A detail falling due on an active way of taking payments does not switch it off until its deadline, 14 days after our team asks for it. `payouts` and `platform_transfers` never get a deadline. In sandbox, every capability is `active` at once.

## Responsibilities

| Key | Values | Answers |
| - | - | - |
| `losses.collector` | `platform` or `bachs` | Who pays when a lost dispute takes the balance below zero |
| `fees.collector` | `bachs` (default) or `platform` | Who pays our fees on the account's own sales and its payouts: `bachs` takes them from the account, `platform` from your balance |
| `requirements.collector` | `bachs` or `platform`, worked out, never sent | Who asks the account for its details |

**Defaults.** `fees.collector` defaults to `bachs`. `losses.collector` defaults to `platform`, except on an account with `dashboard: "full"` that takes payments and leaves `fees.collector` as `bachs`: that one defaults to `bachs`.

**`requirements.collector`** is `bachs` when `losses.collector` is `bachs`; otherwise `platform` when `dashboard` is `none`; otherwise `bachs`.

Both set values are fixed at creation (`400 responsibilities_immutable`). The combinations we refuse are on [Connect errors](https://docs.bachs.io/connect/reference/errors.md#responsibilities). The values for each setup are on [Setups, field by field](https://docs.bachs.io/connect/reference/setups.md).

**What `losses.collector: platform` does.** When a lost dispute or dispute fee takes the account below zero, we move the amount below zero from your balance to the account's at once, as a transfer with `kind: "negative_balance"` and a `transfer.created` webhook. Money already on its way to the account counts first. You are charged once per shortfall, even if your own balance goes below zero. If the loss is undone, a `negative_balance` transfer goes back to you, up to what the account holds. With `bachs`, the account stays below zero and its next settlements fill it.

## Requirements

Worked out on every read, from the capabilities asked for against what has been given.

| Key | Holds |
| - | - |
| `currently_due` | Needed now: never given, or turned down. |
| `eventually_due` | Needed later, or only once our team asks. Blocks nothing. |
| `past_due` | Owed by a capability that is already on, after its deadline. The capability goes back to `restricted` within the hour, and stays off until our team switches it on. |
| `pending_verification` | Given, and being checked or waiting on a person. Sending it again does nothing. |
| `errors` | Turned-down fields: `requirement`, `field` (the same), `code`, and a `reason` you can show the person. |
| `current_deadline` | The soonest deadline, or `null`. |
| `entries` | One per outstanding field: `field`, `status`, `restricts_capabilities` and `errors`. |
| `issues` | The same turned-down fields, for the dashboard. Platforms read `errors`. |

Field keys name what they are about: `business_profile.*` and `company.*` are the account, `persons.per_3a91c0d7.*` is one person.

### What an account owes

**An account that takes payments, or that Bachs covers:**

| Who | Owes |
| - | - |
| The business | `business_profile.url`, `.product_description`, `.product_category`, and `tos_acceptance.date` |
| A company, as well | `company.registered_name`, `.registration_number`, `.structure`, `.address.line1`, `.city`, `.state`, and the documents its structure has: `company.documents.registration`, `.memart`, `.constitution`, `.status_report` |
| The representative | `first_name`, `last_name`, `dob`, `address.line1`, `.city`, `.state`, and `identity_check`. In Nigeria, `bvn`, and `nin`, typed during the identity check |
| Each owner with 5% or more | `first_name`, `last_name` and `identity_check`. In Nigeria, `nin`, typed during the identity check |

`business_profile.url` and `.product_description` answer the same question, so either one is enough. Where you collect, `tos_acceptance.date` is not owed. Every business names at least one owner with 5% or more. `proof_of_address` is `eventually_due` and blocks nothing until our team asks. A BVN whose name does not agree with the register waits for our team: see [The BVN](https://docs.bachs.io/connect/requirements.md#the-bvn).

**An account that only receives money from you:**

| Capability | Owes |
| - | - |
| `payouts` | Nothing |
| `ngn_virtual_accounts` | The person's `first_name`, `last_name` and `bvn` |

Asking such an account for a way of taking payments makes it owe the full list. On an account already in use, the new fields are `eventually_due`.

## Send fields

`POST /v1/accounts/{account_id}` with `fields` · only where `requirements.collector` is `platform`

| Group | Keys |
| - | - |
| Account | `business_profile.url`, `.product_description`, `.product_category`, `.support_email`, `tos_acceptance.date`, `tos_acceptance.ip`, `company.documents.refund_policy` |
| Company | `company.registered_name`, `.registration_number`, `.structure`, `.industry`, `.address.line1`, `.address.city`, `.address.state`, `.address.postal_code`, `.tax_identification_number` |
| Person, in `persons[]` | `id`, `first_name`, `last_name`, `dob`, `email`, `phone`, `nationality`, `address.line1`, `.city`, `.state`, `.postal_code`, `bvn` (Nigeria only), `relationship` |
| Payout bank | `payout_destination` |

* A key we do not know is refused with `400 INVALID_REQUIREMENT_FIELD`, one entry per key with `code: unknown_field`.
* `persons[]`: name an existing person with `id`. An entry without one is new; the first is the representative unless `relationship` says otherwise. `relationship` takes `representative`, `owner` and `director` as `true` or `false`.
* `tos_acceptance` needs both `date` and `ip`, when and where the person accepted (`400 tos_acceptance_incomplete`).
* `company.structure` values depend on the country: read them from `GET /v1/reference/business-structures`.
* Where Bachs collects, details you send are pre-fill, which the person confirms. `tos_acceptance` is refused with `403 tos_acceptance_account_only`, and `payout_destination` with `403 payout_destination_seller_only`.

### payout\_destination

| `type` | Fields |
| - | - |
| `bank_account` | `account_number`, `account_name`, `bank_code` |
| `mobile_money` | `phone_number`, `mobile_provider` |
| `crypto_wallet` | `asset`, `wallet_address` |

Send `currency` with them. The bank or provider must be in the account's country; read banks from `GET /v1/reference/banks?country=NG` and check one with `POST /v1/misc/bank-accounts/resolve` (20 calls a minute; in sandbox, use [these test accounts](https://docs.bachs.io/connect/testing.md#bank-accounts-you-can-look-up-in-sandbox)). Banks needing international routing (GBP, EUR, USD, CAD) are added with `POST /v1/payouts/destinations`.

| `code` | Meaning |
| - | - |
| `currency_required` | No `currency`, and the country has no default. |
| `currency_not_supported` | No payout route for the currency. |
| `type_required` | The currency has more than one rail. |
| `bank_code_unknown` | Not a bank in the account's country. |
| `mobile_provider_unknown` | Not a provider in the account's country. |
| `asset_not_supported` | Not a crypto asset we pay out. |
| `required` | A sub-field is missing. The write succeeds; the destination stays outstanding. |
| `invalid` | Any other shape problem. |

### Documents

Upload with `POST /v1/files` (multipart, `purpose=account_requirement`) and `X-Account-Id` set to the account, then attach: a company document on `POST /v1/accounts/{account_id}/documents`, naming the slot; a person's proof of address on `POST /v1/accounts/{account_id}/persons/{person_id}/documents` with `document: "secondary_verification"`. An ID photo (`primary_verification`) is refused with `400 document_not_accepted`.

## People

`/v1/accounts/{account_id}/persons` · scopes `connected_accounts:read` and `connected_accounts:write`

| Call | Does |
| - | - |
| `GET /persons` | List them |
| `POST /persons` | Add one |
| `GET /persons/{person_id}` | Read one |
| `POST /persons/{person_id}` | Edit one. Keys you leave out are not touched |
| `DELETE /persons/{person_id}` | Remove one |

A person takes `first_name`, `last_name`, `dob`, `nationality`, `address`, `phone`, `email`, `bvn` and `relationship`. Any other key is refused with `400 VALIDATION_ERROR`. There is no ownership share here: it is asked on our onboarding page. The response says `bvn_provided: true` instead of the BVN, and `verification.status` is `unverified`, `pending`, `verified`, `failed` or `not_required`.

## Account links

`POST /v1/accounts/{account_id}/account-links` · scope `connected_accounts:write`

| Field | Notes |
| - | - |
| `type` | See below. |
| `refresh_url` | Required. Where a link that has run out, or is opened twice, sends the person. Make a new link there. |
| `return_url` | Required. Where the person lands when they leave our page, finished or not. It confirms nothing. |

| `type` | Opens | For |
| - | - | - |
| `onboarding` | Everything owed, the identity check, terms and payout bank | An account that takes payments, or that Bachs covers. Otherwise `400 ONBOARDING_LINK_IS_FOR_SELLERS` |
| `update` | The same page, to fix or add what is owed | An account with something owed. Otherwise `400 CONNECTED_ACCOUNT_REQUIREMENTS_NOT_FOUND` |
| `payout_destination` | One page to add a bank account, mobile money wallet or crypto wallet | Any account that is not rejected or suspended |
| `liveness` | The representative's identity check alone | Only where you collect (`400 identity_check_needs_onboarding_link` otherwise), and only when it is owed (`400 CONNECTED_ACCOUNT_LIVENESS_NOT_NEEDED`) |

The response has `id` (`alnk_…`), `object: "connected_account_link"`, `account`, `type`, `created`, `expires_at`, `url` and `previous_link_superseded`. A link opens once and runs out five minutes after it is made; the session it opens lasts 24 hours. A new link leaves older ones alone, so `previous_link_superseded` is `false`.

On a `payout_destination` page the person can add a destination, not change or remove one. Bank accounts and mobile money wallets can be used as soon as they are saved; you receive `payout_destination.approved`.

## Identity checks

Where you collect, each person who must verify gets their own link. It can be sent by email or message, because it lets that one person do only their own check.

| Call | Does |
| - | - |
| [`POST .../persons/{person_id}/identity_link`](https://docs.bachs.io/api-reference/identity-checks/get-a-persons-identity-link) | Returns `{person_id, link}`. The same link until it is replaced or the person is verified |
| [`POST .../persons/{person_id}/identity_link/rotate`](https://docs.bachs.io/api-reference/identity-checks/replace-a-persons-identity-link) | A new link. The old one stops working |
| [`POST .../persons/{person_id}/identity_link/email`](https://docs.bachs.io/api-reference/identity-checks/email-a-person-their-identity-link) | We email it to the person. Returns `emailed` and `emailed_at`; `false` in sandbox |
| [`GET /v1/accounts/{account_id}/identity_check`](https://docs.bachs.io/api-reference/identity-checks/get-the-representatives-identity-check) | Where the representative's check stands. [`POST`](https://docs.bachs.io/api-reference/identity-checks/start-the-representatives-identity-check) returns the link, and opens a new check only after a declined one |

| `identity_check.status` | Meaning |
| - | - |
| `none` | No check yet. Get a link. |
| `waiting_on_person` | The person has the link and has not finished. `link` says where to send them. |
| `in_review` | Our team is checking it. |
| `approved` | Passed. `note` may say the name or date of birth on the account must be corrected. |
| `declined`, `not_finished`, `id_expired` | Get a new link. |

A person's result also shows in `requirements` as `persons.<id>.identity_check`.

## Dashboard

| Field | Values |
| - | - |
| `dashboard` | `none` (default): nobody logs in. `express`: the person logs in at connect.bachs.io, with your name and logo, by an emailed code. `full`: the person signs in at app.bachs.io with a Bachs login. Fixed: a change is `400 dashboard_cannot_be_changed`. |
| `dashboard_features` | The five switches below, each `true` or `false`. |
| `dashboard_access` | `not_invited`, `invited` (a `full` invite is out), or `active` (the person has logged in, or accepted the invite). |

| Switch | Lets the person |
| - | - |
| `view_payments` | See their payments. Always on with a dashboard; cannot be sent |
| `payout_schedule` | Change how often they are paid out |
| `manual_payouts` | Pay out by hand |
| `change_payout_destination` | Change their bank or wallet |
| `refunds` | Refund their own payments |

Where you cover losses, the switches start `false` and you turn each on. Where Bachs covers losses, every switch reads `true`, and turning one off is refused with `400 dashboard_feature_needs_platform_losses`. With `dashboard: "none"` every switch reads `false`. The switches never limit your API key. A switched-off action shows the person: "Your platform manages this for you. Ask them if you need it changed."

**Login links** (`express` only): `POST /v1/accounts/{account_id}/login_links`, no body, returns `url` and `expires_at`. A link works once and lasts five minutes. Opening it emails a six-digit code, valid for ten minutes, to the contact email; the person then stays logged in for up to 12 hours. Any other mode gets `400 login_links_need_light`; an account not yet onboarded gets `400 login_link_needs_onboarding`.

**Invites** (`full` only): we email an invite when the account's first capability goes on, to the contact email or the person's login email. It lasts seven days. `POST /v1/accounts/{account_id}/dashboard_invite` sends it again and returns `dashboard` and `dashboard_access`. No invites are sent in sandbox. A person with a Bachs login accepts with it and sees this account beside their own.

**Two emails.** `contact_email` is yours to set. The login email is set when the person first logs in, and only they or our team can change it.

## Requests for information

When our team needs something that is not a requirement, it asks in a request for information. There is no webhook for a new one: read the list when you read the account.

[`GET /v1/accounts/{account_id}/rfis`](https://docs.bachs.io/api-reference/requests-for-information/list-requests-for-information) · scope `connected_accounts:read`

| Field | Values |
| - | - |
| `kind` | `onboarding`, or `transaction` with the payment in `charge_id` |
| `state` | `waiting_on_merchant`, `waiting_on_us` (every question answered) or `closed` |
| `deadline` | Shown only. Nothing happens when it passes |
| `questions[].status` | `requested`, `answered` (final) or `closed` |
| `questions[].accepts` | `text`, `document` or `both` |

Answer with [`POST /v1/accounts/{account_id}/rfis/{rfi_id}/answers`](https://docs.bachs.io/api-reference/requests-for-information/answer-a-request-for-information) · scope `connected_accounts:write`, a list of `{question_id, text}` or `{question_id, file_ids}`. Upload files first with `POST /v1/files` and `X-Account-Id`. Nothing is held while a request is open.

## Webhooks

Your endpoint needs `event_source` set to `connect` or `all` to receive these. On a Connect event, `account` (or `organization_id`) is the connected account.

| Event | When |
| - | - |
| `account.updated` | What the account owes changed. `data.outstanding` lists the keys still asked for; `dashboard` and `dashboard_access` ride along. |
| `capability.updated` | A capability's status changed. Unlock features on `status: "active"`. |
| `payout_destination.approved` | A bank or wallet was added and can be used. |
| `transfer.created` | A transfer moved, in either direction, including `negative_balance`. |

## Reject or close

* **Reject:** [`POST /v1/accounts/{account_id}/reject`](https://docs.bachs.io/api-reference/accounts/reject-an-account) with `reason` set to `fraud`, `terms_of_service` or `other`. Every capability reads `rejected`. Rejecting an account already rejected returns `409`. The business cannot appeal your rejection.
* **Close:** `GET /v1/accounts/{account_id}/closure-check`, then `DELETE /v1/accounts/{account_id}` with optional `confirm_name` and `reason`. See [Remove a connected account](https://docs.bachs.io/connect/guides/remove-an-account.md).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.