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

# Connect errors: every code and what to do

> Every error code Connect returns, for accounts, capabilities, responsibilities, dashboards, links, charges, transfers, payouts and refunds, with what causes it and what to do.

Every error comes in the standard [error envelope](https://docs.bachs.io/errors.md). Branch on `error_code`, not on the message. The fields behind these errors are on [Account fields](https://docs.bachs.io/connect/reference/fields.md) and [Money fields](https://docs.bachs.io/connect/reference/money.md).

## Accounts

| HTTP | `error_code` | Cause | Do |
| - | - | - | - |
| 400 | `configuration_not_used` | You sent `configuration`. There are no roles: what an account owes follows from what it can do. | Send `capabilities`. |
| 400 | `capability_renamed` | A capability name from before, such as `card_collection`. | Send the name the message gives. See [Capabilities](https://docs.bachs.io/connect/reference/fields.md#capabilities). |
| 400 | `unknown_capability` | A capability name we do not know. | Check the [names](https://docs.bachs.io/connect/reference/fields.md#capabilities). |
| 400 | `invalid_configuration`, `capability_configuration_mismatch` | A call written for the old Connect sent a `configuration` we cannot read, or one that disagrees with `capabilities`. | Drop `configuration` and send `capabilities`. |
| 403 | `entity_type_is_the_platforms` | You tried to change your own platform's entity type through this endpoint. | Change it in the dashboard. |
| 410 | `ENDPOINT_REMOVED` | A call from the old Connect API that no longer exists. | See [Moving to the new Connect](https://docs.bachs.io/connect/migrate/overview.md). |
| 400 | `email_not_persons_own` | `contact_email` is yours, a teammate's, or on your domain. | Ask the person for their own email. |
| 400 | `INVALID_REQUIREMENT_FIELD` | A `fields` key we do not know (`code: unknown_field`), or a value that failed its check. | Read `errors[]` (`field`, `code`, `message`), fix those fields and send them again. See [Account fields](https://docs.bachs.io/connect/reference/fields.md). |
| 400 | `VALIDATION_ERROR` | A person key we do not take. | Send only the [person fields](https://docs.bachs.io/connect/reference/fields.md#people). |
| 400 | `document_not_accepted` | An ID photo attached to a person. | Each person verifies on their own [identity link](https://docs.bachs.io/connect/reference/fields.md#identity-checks). |
| 400 | `invalid_include` | An unknown `include` value. | Use `requirements.values`. |
| 403 | `CONNECT_NEEDS_A_BUSINESS` | Your account is an individual, in live mode. | Upgrade to a business. See [Become a platform](https://docs.bachs.io/connect/become-a-platform.md). |
| 403 | `CONNECT_CAPABILITY_NOT_ENABLED` | Your account is not a platform any more, for example because it was rejected. | See [Become a platform](https://docs.bachs.io/connect/become-a-platform.md). |
| 403 | (none) | `X-Account-Id` names an account that is not yours or does not exist, or an account tried to open an account. | Check the id. |
| 404 | `NOT_FOUND` | Not one of your accounts. | Check the id and the environment. |
| 409 | `account_write_in_progress` | Another write to this account is still saving. | Send it again in a moment. |

## Responsibilities

| HTTP | `error_code` | Cause | Do |
| - | - | - | - |
| 400 | `responsibilities_immutable` | A change to `responsibilities` after creation. | Create a new account. |
| 400 | `platform_losses_need_platform_fees` | `losses.collector: platform` with `fees.collector: bachs` sent in the same call. | Set `fees.collector` to `platform`. |
| 400 | `bachs_losses_need_payments` | `losses.collector: bachs` on an account that takes no payments. | Leave losses with your platform. |
| 400 | `full_dashboard_needs_bachs_losses` | `dashboard: full` with `losses.collector: platform`. | Let Bachs cover losses, or choose `express`. |
| 400 | `full_dashboard_pays_own_fees` | `dashboard: full` with `fees.collector: platform`. | Let the account pay its own fees. |
| 400 | `tos_acceptance_incomplete` | Terms accepted for the account without both date and IP. | Send `tos_acceptance.date` and `tos_acceptance.ip`. |
| 403 | `tos_acceptance_account_only` | Terms sent where Bachs collects. | The person accepts on our page. |
| 403 | `payout_destination_seller_only` | A payout bank sent where Bachs collects. | Send a [`payout_destination` link](https://docs.bachs.io/connect/reference/fields#account-links). |

### Combinations we accept

| `losses.collector` | `fees.collector` | `dashboard` | Result |
| - | - | - | - |
| `platform` | `platform` | `none` | Accepted. You collect details. |
| `platform` | `platform` | `express` | Accepted. Bachs collects details. |
| `platform` | `bachs`, sent | any | `platform_losses_need_platform_fees` |
| `platform` | left out | `none` or `express` | Accepted, for calls written before the rule. |
| `platform` | any | `full` | `full_dashboard_needs_bachs_losses` |
| `bachs` | `bachs` | `none`, `express` or `full` | Accepted, on an account that takes payments. Bachs collects. |
| `bachs` | `platform` | `none` or `express` | Accepted, on an account that takes payments. Bachs collects. |
| `bachs` | `platform` | `full` | `full_dashboard_pays_own_fees` |
| `bachs` | any | any, on an account that only receives | `bachs_losses_need_payments` |

Each refusal keeps control of the money and the loss in the same hands. A full Bachs dashboard is the account's own, so a platform cannot be responsible for it, and Bachs bills the account. A platform responsible for an account controls its money, so it is the one we bill. An account that only receives from you has no loss of its own for us to cover. These checks run only when you send `losses.collector`; leaving it out keeps calls written before the rules working.

## Capabilities

| HTTP | `error_code` | Cause | Do |
| - | - | - | - |
| 400 | `capability_active` | You tried to withdraw a live capability. Only our team can turn one off. | Contact us. |
| 400 | `capability_disabled` | You tried to withdraw a capability our team turned off. Withdrawing would hide that. | Contact us. |
| 400 | `capability_unrequest_unsupported` | The account tried to withdraw its own capability. | Only its platform can. |
| 400 | `capability_option_not_supported` | `international` on a capability other than `payouts`. | Send it on `payouts`. |
| 400 | `capability_option_platform_only` | The account set `international` itself. | Only its platform can, because it decides where the money can go. |
| 422 | `VALIDATION_ERROR` | `requested: false` with `international: true`. | Send one or the other. |

## Account links and identity

| HTTP | `error_code` | Cause | Do |
| - | - | - | - |
| 400 | `ONBOARDING_LINK_IS_FOR_SELLERS` | An `onboarding` link for an account that only receives money from you, and that you cover. It owes no form. | Send a `payout_destination` link. |
| 400 | `CONNECTED_ACCOUNT_REQUIREMENTS_NOT_FOUND` | An `update` link for an account with nothing to update. | Nothing is owed. |
| 400 | `CONNECTED_ACCOUNT_REJECTED`, `CONNECTED_ACCOUNT_SUSPENDED` | The account is rejected or suspended. | It cannot be onboarded. |
| 400 | `identity_check_needs_onboarding_link` | A `liveness` link where Bachs collects. | Send the onboarding link; it includes the check. |
| 400 | `CONNECTED_ACCOUNT_LIVENESS_NOT_NEEDED` | A `liveness` link when no identity check is owed. | Nothing to do. |
| 403 | `CONNECTED_ACCOUNT_PLATFORM_SUSPENDED` | Your own platform is suspended. | Contact us. |

## Dashboards

| HTTP | `error_code` | Cause | Do |
| - | - | - | - |
| 400 | `invalid_dashboard_mode` | `dashboard` is not `none`, `express` or `full`. | |
| 400 | `dashboard_cannot_be_changed` | A different `dashboard` for an account that exists. | Create a new account. |
| 400 | `dashboard_cannot_be_lowered` | On an account opened under the old Connect, a lower `dashboard`. The old rule let a mode go up, never down. | Create a new account. |
| 400 | `unknown_dashboard_feature` | A switch that does not exist, or `view_payments`. | See [the switches](https://docs.bachs.io/connect/reference/fields.md#dashboard). |
| 400 | `invalid_dashboard_feature_value` | `dashboard_features` is not an object, or a value is not `true` or `false`. | |
| 400 | `dashboard_feature_needs_platform_losses` | You switched a feature off where Bachs covers losses. | You have no say over that account's money. |
| 400 | `dashboard_platform_only` | The account tried to change its own access. | Only you can. |
| 400 | `login_links_need_light` | A login link for an account that is not `express`. The code keeps its old name. | |
| 400 | `login_link_needs_onboarding` | A login link before onboarding is finished. | Send its onboarding link first. |
| 400 | `dashboard_invite_needs_full` | An invite for an account that is not `full`. | |
| 400 | `dashboard_invite_needs_email` | No contact email to send the invite to. | Set `contact_email`. |
| 400 | `dashboard_access_already_active` | The person already accepted the invite. | |
| 403 | `login_email_is_platform_member` | The email belongs to someone on your own team. | |
| 403 | `CONNECTED_ACCOUNT_NOT_ALLOWED` | A person in `full` mode tried something only you can do, such as making a payment link. | |
| 409 | `dashboard_invite_conflict` | The email already has an open invite to the account, or is on its team. | |

## Closing an account

| HTTP | `error_code` | Cause | Do |
| - | - | - | - |
| 400 | `ACCOUNT_NAME_CONFIRMATION_MISMATCH` | `confirm_name` does not match exactly. | Check case and spaces, or send the id for an unnamed account. |
| 409 | `ACCOUNT_HAS_CLOSURE_BLOCKERS` | Obligations appeared after your check. | Clear each item in `blockers` and try again. |

## Money

| HTTP | `error_code` | Cause | Do |
| - | - | - | - |
| 400 | `CONTRADICTORY_CHARGE_TYPE` | A checkout with both `X-Account-Id` and `transfer_data`. | Send the header for the account's sale, or `transfer_data` for yours. |
| 400 | `INVALID_PLATFORM_FEE` | `platform_fee` or `transfer_data.amount` is zero, rounds to zero, or is not less than the gross; or a destination charge has neither. | Send one, more than zero and less than the sale. |
| 400 | `INVALID_DESTINATION_ACCOUNT` | `transfer_data.destination` is not an active connected account of yours. | Check the id and the environment. |
| 400 | `VALIDATION_ERROR` | Both `platform_fee` and `transfer_data.amount`, an unknown key in `transfer_data`, or `platform_fee` inside it. | Send one term, at the top level. |
| 400 | `PAYMENT_METHOD_NOT_ENABLED` | The customer chose a way of paying whose capability is not active on whoever owns the sale. It can arrive on the hosted page, not on your call. | Ask for the capability and wait for it to be active. |
| 400 | `PLATFORM_FEE_UNFUNDED` | You pay the account's fees and your balance cannot fund a payout fee. | Add money to your balance. |
| 400 | `INSUFFICIENT_BALANCE` | A transfer or payout larger than the available balance, or a refund larger than the available balance plus what unsettled payments will pay and money held for disputes. A refund's message is `Insufficient balance to refund`. | Wait for settlement, or add money, then retry. |
| 400 | `ORGANIZATION_IN_DEBT` | The party sending money has a balance below zero in some currency. | Wait until that currency is back to zero. |
| 400 | `BAD_REQUEST` | A transfer without your platform on exactly one side, or a `kind` filter that is not `payout`, `manual` or `negative_balance`. | Transfer through your platform. |
| 403 | `FORBIDDEN` | The account's `platform_transfers` or `payouts` is not active, your platform cannot use Connect on a transfer out, or the key lacks the scope. | Read the capability's `status_details`. |
| 403 | `PAYOUTS_PAUSED` | Payouts are paused on the account, so transfers are too. | Contact us. |
| 403 | `TRANSFER_BEYOND_WHAT_WAS_SENT` | Taking back more than you sent to an account Bachs covers. | Take back at most what you sent. |
| 404 | `NOT_FOUND` | A transfer `destination` that is not one of your accounts. | Check the id. |
| 409 | `CHARGE_DISPUTED` | A refund of a charge with a dispute that was not won. | Answer the dispute instead. |
| 400 | `DESTINATION_NOT_FOUND`, `QUOTE_REQUIRED`, `QUOTE_EXPIRED`, `PAYOUT_CURRENCY_NOT_ENABLED` | A payout with no such destination, a currency change without a quote, an old quote, or a route switched off for the account. | See [Create a payout](https://docs.bachs.io/guides/payouts/payout-using-api.md). |
| 400 | `INTERNATIONAL_PAYOUTS_NOT_ENABLED` | A payout to mobile money or a bank outside Nigeria without `payouts.international`. | Turn it on. See [Capabilities](https://docs.bachs.io/connect/reference/fields.md#capabilities). |
| 400 | `PAYOUT_RECIPIENT_INCOMPLETE` | A payout abroad for an account missing its name, email or address. `detail` names what is missing. | Add them, then retry. |
| 409 | `IDEMPOTENCY_IN_PROGRESS` | A request with the same `Idempotency-Key` is still running. | Retry shortly; the first response is replayed. |

A network error or `5xx` on a transfer or payout does not prove nothing moved. Read its state, or retry with the same `Idempotency-Key`.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.