# Bachs: the only fiat payment provider

**Status (2026-12-13): implemented and registered; launch is gated on passing
integration checks and the sandbox verification list at the end of this file.**
Bachs replaces the legacy fiat provider across checkout, wallets, refunds,
disputes, payouts, billing, saved cards and seller/creator KYC. The legacy
adapter, configuration and client integration have been removed; applied
database migrations retain their historical provider names. Apple App Store
and Google Play billing stay as they are for digital goods sold inside the
mobile apps.

The mirrored Bachs documentation (Markdown per page plus the OpenAPI 3.0.3
specification) is in [`bachs/reference/`](bachs/reference/) and is the source of
archived reference for request and response shapes, not proof of current provider
behavior. Refresh it with
`scripts/snapshotBachsDocs.py`.

## Connect compatibility audit — 15 December 2026

Draft dependent PR #154 targets #142, not its parent. The audited upstream head
was `5c76fad01629e547a5075f31ead01145fac88d64`; this layer does not repair
coin-shortfall authorization, finance resolution, country-binding persistence,
or ambiguous money-leg recovery being handled upstream. Historical provider IDs,
bank/identity binding, webhook authentication, exact money arithmetic, account
scope, payout holds and money-leg idempotency are unchanged.

The official migration and virtual-account guide identify **22 December 2026**
as the old-API cutoff. An earlier retrieval attempt on the GitHub-hosted agent
runner, not a workstation, saw the requested guide seed URLs (non-`.md` pages),
plus the OpenAPI seed, fail DNS resolution. The existing bounded, same-origin
snapshot script was then run from `/tmp` on that runner.
All five seed requests, including the OpenAPI seed, failed DNS resolution; the
sixth failure records the missing documentation index. No alternate host,
proxy, external documentation commands, or firewall workaround was used.

The exact output manifest is retained in
[`bachs/refresh-manifest.json`](bachs/refresh-manifest.json): **0 resources,
6 failures, 0 remaining, 0 bytes; exit 1**. An empty queue is not completeness
when the index and seeds were never retrieved. This historical agent attempt was
superseded by the ordinary hosted snapshot described below; a complete refresh
is still not established. The committed reference is unchanged:
all **275** unique index page URLs map to committed Markdown pages, and the
OpenAPI parses as **3.0.3**, with **80** paths. This establishes local index
coverage only, not current vendor completeness or acceptance. The archived
OpenAPI still contains older 17 December cutoff descriptions; do not treat them
as a fresh confirmation over the migration/guide's 22 December date.

The verified request/response changes are:

- Account creates and updates send top-level `capabilities`, using only
  `platform_transfers`, `ngn_virtual_accounts` and unchanged `payouts` for the
  applicable paths. Only Nigerian accounts request NGN virtual accounts; an
  unsupported wallet country is refused before provider calls. International
  payout accounts request `payouts.international` and `platform_transfers`,
  never NGN virtual accounts.
- Account contact and person email use the user's verified contact rather than
  a generated `u+…` platform alias. Existing stored accounts/IDs are not rewritten.
  The historical internal `AliasEmail` field name is retained.
- Creates explicitly retain platform loss responsibility and the matching
  platform fee collector. `responsibilities.requirements.collector` is derived,
  read-only, and is not sent. International person addresses include their
  country.
- Fresh Nigerian person submission still sends `bvn`, `nationality` and
  representative/owner flags, not `id_number`, `id_numbers`, `id_type` or
  top-level person `country`. Existing persons still cannot establish or
  overwrite the submitted BVN binding. Non-Nigerian BVN verification is refused;
  international payout setup uses the existing independently approved identity
  path, not a fictional Nigerian BVN/virtual-account entitlement.
- The accounts created here are payout-only, so their hosted link uses
  `type: payout_destination` and the connected-account scope, not seller-only
  `type: onboarding`. This bank destination link does not replace an identity
  link or prove identity/bank ownership; redirects do not grant verification.
  URL/account response validation and subsequent authoritative checks remain.
- `pending` with `no_resolution` remains pending; `rejected` and `unsupported`
  payouts cannot enable verification. `restricted` with `no_resolution` remains
  fail-closed. The capability-list endpoint is intentionally retained: its
  legacy `transfers`/`virtual_accounts` names and their current equivalents are
  accepted, as are both webhook forms. API paths and scope names such as
  `/virtual-accounts` are not capability request names and are not renamed.

The stricter fake rejects legacy account capabilities even alongside current
names, legacy person fields, read-only collectors, unsupported capability
options/countries, generated aliases and seller-only links on payout-only
accounts. Fake acceptance is not evidence that real Bachs accepted any request.
No live-money calls, deployment, credential requests, approval bypass or hook
changes were performed. All execution, toolchain/cache activity and disposable
PostgreSQL validation remain on GitHub.

### Snapshot verification follow-up

[Run 50831363441](https://github.com/telente-technologies/nantty/actions/runs/50831363441)
produced a successful [artifact](https://github.com/telente-technologies/nantty/actions/runs/50831363441/artifacts/17453851242).
Its manifest reports 301 resources, zero failures, zero remaining URLs and four
literal template placeholders. This is evidence for that run's captured URLs,
not proof that external links or provider capabilities are available today.
The snapshot workflow now checks the saved body hashes, lengths, totals and
required seed documents before publishing a successful artifact. Its new
verification tests and capture still require a successful run on the current
head.

### Current capability and documentation follow-up

The fresh connected account is read before each new connected transfer or
payout POST. `platform_transfers` or `payouts`, respectively, must be active;
missing, inactive, restricted or unreadable evidence holds the operation before
money-leg submission. Recovery reads remain available. Account verification
also requires fresh active payouts and a single person with `verification.status`
`verified`; an automatically active payout-only capability is not identity
verification or proof of full seller KYC. The existing identity binding and
other settlement checks still apply. The provider's actual account and person
responses, timing and country eligibility must be confirmed in a controlled
sandbox before rollout.

The bounded read-only `.github/workflows/bachs-docs-snapshot.yml` runs for
relevant PR changes or manual dispatch and always retains its manifest artifact.
[Run 49555989689](https://github.com/telente-technologies/nantty/actions/runs/49555989689)
on `f8cfadfb3d7003ec1dceeb5a3a663609c11bf562` archived **301 resources**
and exhausted its queue, but **failed** on six genuine HTTP 404s. Its
[artifact 16890515603](https://github.com/telente-technologies/nantty/actions/runs/49555989689/artifacts/16890515603)
contains the manifest and bodies. All 301 saved body lengths and SHA-256 hashes
were checked against that manifest on the GitHub runner. The saved
`https://docs.bachs.io/docs/openapi/openapi.json` SHA-256 is
`b0baffae822a19a0823205b8c2b617c568aa291877b54dcab22242b46b61fcfe`.
Four literal `GITHUB_PROFILE_URL`/`REPO_URL` placeholders are recorded
separately. The older agent DNS-only attempt and artifact `16618007998` are
historical, not the current capture status.

The six failed legacy paths remain broken; the captured `llms.txt` indexes
these replacements, and the captured OpenAPI contains the same operations.
The replacement pages were captured, not successful responses from the old URLs:

| Failed legacy `api-reference/` path | Canonical `api-reference/` path | Operation |
| --- | --- | --- |
| `webhooks/get-webhook-endpoint-event` | `webhooks/retrieve-an-endpoint-event` | `GET /v1/webhooks/endpoints/{endpoint_id}/events/{event_id}` |
| `webhooks/get-webhook-event` | `webhooks/retrieve-a-webhook-event` | `GET /v1/webhooks/events/{event_id}` |
| `connected-accounts/get-connected-account` | `accounts/get-an-account` | `GET /v1/accounts/{account_id}` |
| `products/unarchive-product` | `products/unarchive-a-product` | `POST /v1/products/{product_id}/unarchive` |
| `transfers/get-transfer` | `transfers/get-a-transfer` | `GET /v1/transfers/{transfer_id}` |
| `platform-fees/get-platform-fee` | `platform-fees/get-a-platform-fee` | `GET /v1/platform_fees/{fee_id}` |

The crawl retains real failures and does not establish a complete or healthy
documentation snapshot.

The Bachs API changelog for the week of 14 December 2026 adds GBP/EUR/CAD/AUD
card corridors, per-method currency restrictions and clarifies that an over-limit
method is excluded from checkout rather than always failing the entire session.
It also corrects checkout corridor setting keys to lowercase and the default
USD_CARD limit to USD 1,000. Nantty still offers only NGN and USD: these provider
changes do not enable currencies until Nantty separately stores and reconciles
price, payment and settlement currencies and fees. The separate OPay switch is
also not enabled by this integration. The v2.0.0 Node/Python SDKs do not cover
Connect, customers, refunds or disputes; this Go HTTP integration gains no
reason to add them. Express dashboards could help sellers, but dashboard and
loss-responsibility settings are immutable: never silently change existing
`none`/platform accounts or allow seller-controlled payouts around settlement
holds. All such opportunities require explicit eligibility and sandbox review.

Bachs' 7 December API change also removed payout-destination review and the
account-name comparison: a saved destination is made usable immediately, and
the bank account holder's name is no longer compared with the connected-account
name. Nantty therefore must not treat `approved`, `is_usable` or a payout
capability as proof of identity, account ownership or creator/seller cash-out
eligibility. The existing Nantty identity, ownership-binding and risk gates
remain independently required. This provider behavior is reflected in the
current Connect launch risks; the older archived payout-destination guide is
historical and must not override the current API changelog.

Keep #154 and its upstream layers draft until upstream integration, refreshed
current-head financial/security checks and controlled Bachs sandbox acceptance
pass. In particular, real-provider country/capability eligibility, verified
contact policy, person identity completion, payout-only links and the full
account/person/payout lifecycle remain unverified. Native stack registration
could not be inspected or changed because GitHub CLI authentication was blocked
by the hosted DNS proxy; the ordinary dependent PR base is verified.

### Rollout activation, checkout currency and payout authority

Old Connect calls stay active until Bachs switches the platform; a fake that
accepts top-level `capabilities` does not prove an environment is on new
Connect. Activate per environment in this order: change and test in a
controlled sandbox against the real account; confirm Bachs has switched that
staging platform; verify read-only account and capability responses; only then
enable the new request shape for that environment. Never send legacy and new
capability names together and never fall back automatically after an ambiguous
API error. Production stays unchanged until separately authorized.

Every Nantty checkout pins `billing_currency` to the server-owned intent or
package currency, in addition to the `pricing` currency, for one-time and
recurring-product checkouts. The committed `any-currency-checkout.md` defines
the field. Only NGN and USD are offered; GBP, EUR, CAD and AUD are refused before
any provider call even though the provider's USD_CARD corridor now lists them,
because Nantty does not yet persist and reconcile price, payment and settlement
amounts, currencies and fees separately. No client input changes the payable
currency, and adaptive FX stays disabled. The current recurring-billing
reference still states subscriptions bill USD cards only; one-time corridors do
not widen subscription support.

A saved payout destination that is `approved` and `is_usable` is provider
usability only. It proves neither holder identity nor KYC nor cash-out
entitlement: destination links and refresh are refused, and direct payouts are
not prepared, until Nantty's own verification passes. Bachs' separate
`identity_link` and `GET /identity_check` selfie/ID check is not called by this
integration; Nantty's existing verification case remains the seller identity
gate, BVN person data is not treated as completion of it, and any adoption of
Bachs' identity check needs separate sandbox design. No official Node/Python
SDK is added; revisit only if a future service needs one.

### Hosted validation record

Backend (`373921331`), Frontend (`374255294`) and Security (`374255295`)
support manual runs on a selected branch ref. Backend and Frontend dispatch
select all existing path-filtered jobs; Security runs its existing jobs.
GitHub requires the workflow file on the default branch for dispatch; the
trigger may need to reach that branch before a manual run can be initiated.
Dispatch on this branch is not evidence that checks ran until their run URLs,
head SHA and conclusions are inspected. Existing approvals still apply.

Follow-up implementation head `abbd47d6dcf2006346bd6e08b1911597f6c5d41e`
passed the same uncached race command below on GitHub: **245 top-level tests
and 186 subtests passed**, with **0 failures** and the same one opt-in manual
server skipped. All 65 Bachs fake flows ran. Scoped vet, payment builds and
backend conventions passed. Changed-file secret scanning found no secrets.
Embedded CodeQL found no Actions or Python alerts but **skipped Go analysis
because the database was too large**. Current-head hosted security checks
remain outstanding; no real-provider acceptance is claimed.

Round-two head `894e257915bdcfea0a5a2d53b73ea35f4848c756` (includes upstream #142 head
`64c653be0807e96a988aa7abfa9095507a156a12`) passed the same uncached race
command on GitHub: **250 top-level tests and 188 subtests passed**, 0 failures,
1 opt-in manual-server skip, all Bachs fake flows included. New regressions
cover pinned `billing_currency`, refused GBP/EUR/CAD/AUD, fake currency
substitution, and destination approval not authorizing payout. Go CodeQL
remains skipped for database size. Any squash or merge message must omit
`Co-authored-by` trailers; shared branch commits are not rewritten.

Exact tested implementation head:
`5d969f9e4bce4872071e3debe69c9057324f449d`. On the GitHub runner, from
`/home/runner/work/nantty/nantty/services/go`, with the disposable PostgreSQL
database reachable through `MONEY_TEST_DATABASE_URL`, the uncached command was:

```sh
go test -race -count=1 -json ./modules/payments/... ./deployables/bachsFlows/tests
```

| Suite | Passed top-level tests | Passed subtests | Failed | Skipped |
| --- | ---: | ---: | ---: | ---: |
| Payments, including adapters and negative fake contracts | 174 | 159 | 0 | 1 |
| Bachs fake flows, including Nigerian account reuse and Ghana direct USD | 65 | 0 | 0 | 0 |
| Total | 239 | 159 | 0 | 1 |

The only skip is `TestServeFakeBachsForLocalApiSmoke`, an opt-in blocking manual
server, not a financial regression. No database-backed regression was skipped.
Initial database connection/role setup and a new test helper error were corrected
before the final run; no failing tests were removed. The previous Ghana fixture's
non-Nigerian BVN shortcut was replaced with its existing approved-identity path.
Focused adapter/negative-wire and Nigerian/Ghana flow runs also passed. Scoped
`go vet`, Payments/Bachs builds, gofmt, both backend convention scripts and
`git diff --check` passed; changed-file secret scanning found no secrets.

The requested CodeQL check reported zero alerts but **skipped Go analysis because
the database was too large**. This is not a successful Go security certification;
current-head hosted security checks and sandbox acceptance remain required.
Upstream #142 head `fe6d487b47da659e98206713633041d89f192627` was integrated
in merge commit `81507a80a215e822597bf54a9210413ca1e037f2`. Upstream remains
active; recheck and integrate its current head and rerun current-head checks
before considering this draft ready.

## Configuration

| Variable | Meaning |
| --- | --- |
| `PAYMENTS_PROVIDER` | Must be `bachs` (the default). Any other value fails startup with `PAYMENTS_PROVIDER_MUST_BE_BACHS` |
| `BACHS_ENVIRONMENT` | `sandbox` (with an `sk_sandbox_` key) or `live` (with an `sk_live_` key). A mismatched key prefix fails startup |
| `BACHS_SECRET_KEY` | API secret key. Required outside development and test; without it every provider call returns `ErrProviderNotConfigured` |
| `BACHS_WEBHOOK_SECRET` | Signing secret (`whsec_`) of the `https://<api host>/webhooks/bachs` endpoint. Required outside development and test |
| `BACHS_SUPPORTED_CURRENCIES` | Default `NGN,USD` |
| `BACHS_ACCOUNT_ID` | Optional platform `X-Account-Id` scope |
| `BACHS_MAXIMUM_READ_ATTEMPTS` | Read retries in `providerHttp` (writes are never retried automatically) |
| `BACHS_API_BASE_URL` | Only for local fakes; must stay unset in production |

AWS: go-money reads `BACHS_SECRET_KEY` and `BACHS_WEBHOOK_SECRET` from its
Secrets Manager entry; `BACHS_ENVIRONMENT` is `live` in prod and `sandbox`
elsewhere (`bachs_environment` overrides it). The WAF requires an
`x-bachs-timestamp` header on `/webhooks/bachs`, rate-limits the path and redacts
the signature headers from its logs. Clients allow only `checkout.bachs.io` and
`sandbox-checkout.bachs.io` for hosted checkout and only `connect.bachs.io` for
hosted onboarding.

## Implemented capabilities

Paths are relative to `services/go/modules/payments/src`.

| Surface | Bachs endpoints | Code |
| --- | --- | --- |
| Hosted checkout (orders, coins, ads top-ups, wallet funding, verification and plan purchases) | Platform-only `POST /v1/checkout-sessions` with decimal `pricing`, `reference`, `success_url`, `cancel_url`, `expires_in_minutes`, `payment_method_types` and metadata; connected-account settlement and split requests are rejected | `integrations/bachsCharges.integration.go` |
| Charge verification | `GET /v1/checkout-sessions/{id}`, `GET /v1/payments/{id}`, reference scan of `GET /v1/payments` | `integrations/bachsPayments.integration.go`, `bachsCharges` |
| Refunds and refund lookup | `POST /v1/refunds` (`Idempotency-Key` = refund reference), `GET /v1/refunds/{id}`, `GET /v1/refunds/by-charge/{id}` | `integrations/bachsRefunds.integration.go` |
| Saved cards and off-session charges | Checkout with `save_payment_method` and `customer_creation`, then `POST /v1/charges` against the customer's default card | `integrations/bachsSavedCards.integration.go` |
| Webhooks | HMAC-SHA256 over `timestamp.body`, `X-Bachs-Signature` and `X-Bachs-Signature-V2`, 5-minute tolerance; payment, refund, payout, transfer, dispute, subscription, invoice, virtual-account and account/capability events | `integrations/bachsWebhook*.integration.go`, `modules/webhooks` |
| Payouts | `POST /v1/payouts/destinations`, `POST /v1/payouts`, `GET /v1/payouts/{id}`, `GET /v1/balances`; fees follow the documented payout fee schedule | `integrations/bachsPayouts.integration.go` |
| Connected USD payout destinations | `POST /v1/accounts/{id}/account-links` with `type: payout_destination`, account-scoped `GET /v1/payouts/destinations`, `GET /v1/payouts/destinations/{id}` | `integrations/bachsPayoutDestinations.integration.go`, `modules/gateway/services/payoutDestinations.service.go` |
| Wallets | One connected account per user (`POST /v1/accounts`), its permanent NGN virtual account (`POST /v1/virtual-accounts` with `X-Account-Id`), balances, two-leg transfers between the platform and accounts | `integrations/bachsWallets.integration.go`, `bachsTransfers` |
| Seller and creator KYC | Connected accounts, `/v1/accounts/{id}/persons` (BVN), person and company documents, `/v1/files`, `/v1/accounts/{id}/capabilities`, account links (hosted onboarding), business structures, `/v1/reference/banks`, `/v1/misc/bank-accounts/resolve` | `integrations/bachsConnect.integration.go`, `modules/gateway/services/accountVerification.service.go` |
| Payees | Connected accounts and payout destinations under `X-Account-Id` | `integrations/bachsPayees.integration.go` |
| Disputes | `GET /v1/disputes/{id}` and dispute listing | `integrations/bachsDisputes.integration.go` |
| Nantty-managed subscription renewals | Billing checkout explicitly saves a card; Nantty retains its verified customer association and schedules `POST /v1/charges`. Card revocation, consent, cancellation and renewal accounting remain in Nantty | `integrations/bachsSavedCards.integration.go`, subscription billing services |
| Bachs-managed subscriptions (USD) | Recurring-product checkout, product creation, subscription read and period-end cancellation, customer portal sessions; direct creation from an existing customer is unsupported | `integrations/bachsDisputes.integration.go` (subscription half) |

KYC flow: the payout identity step creates (or reuses, with
`Idempotency-Key: account:<userId>`) the user's connected account and adds the
representative person with the BVN. The account country follows the verified
profile country; non-Nigerian accounts request the documented international
payout capability. `POST /api/v1/payments/payout-onboarding/me/bank-validation`
returns `{ status, verificationUrl?, requirements? }`; `verificationUrl` is a
`https://connect.bachs.io` account link, returned only when Bachs needs more than
we collected. `GET …/bank-validation` and `account.*` / `capability.*` webhooks
re-read capabilities and requirements: an active `payouts` capability verifies
the user, `restricted` with no resolution fails them, and outstanding
requirements keep them pending. The legacy provider's BVN consent flow is gone.
Nantty binds the result to encrypted submitted identity details, normalized
authoritative profile country, and the exact resolved bank account; missing
country fails closed. Bachs capability status is not a bank ownership check.
Changing those details invalidates the result. Existing unbound records and
existing Bachs persons cannot establish which BVN was verified, so reverification
is refused and requires support. The committed API reference does not establish
that changing a person triggers a fresh BVN verification.
Apply both Users country-revision and reader-lock grant migrations before
deploying the Payments reader. The reader role receives column-scoped SELECT
and UPDATE on `country_revision` for `FOR SHARE`; the database trigger replaces
direct revision assignments, and no other profile fields become writable.
The database advances a profile's revision for every normalized
country change, including SQL writes, and retains it on same-country and
unrelated updates. Validation binds both the profile ID and revision, so a
change-and-restore or a recreated profile invalidates the old binding. Older
sealed validations lack these fields and fail closed; Bachs reverification
remains explicitly unsupported rather than being silently approved.

The connected payout-owner snapshot is also checked after account preparation.
This does not independently bind previously stored payout destinations or
certify all KYC and payout paths. Authorized shortfall resolution, ambiguous
provider-write reconciliation, and provider activation remain release gates.

Nantty's billing scheduler is separate from Bachs-managed subscriptions. The
[saved-card guide](bachs/reference/guides/payments/charge-a-saved-card.md)
documents server-scheduled renewals through `POST /v1/charges`. Initial billing
checkouts request `save_payment_method` and `customer_creation`; ordinary
commerce checkouts do not automatically enroll a card in recurring billing.
The USD-only restriction below applies to Bachs's recurring-product service,
not to every individually scheduled saved-card charge. Available card rails
and cardholder consent still need sandbox and launch verification.

Withdrawals collect the saved amount plus fee from the user's connected account
before the platform payout. Delivery requires a matching paid collection, and
confirmation checks the saved financial context. Branch codes are refused;
bank details outside NGN require an existing payout destination because the
adapter does not capture the currency-specific routing fields.

For direct-mode USD sellers, `POST
/api/v1/payments/payout-onboarding/me/payout-destination-link` creates a hosted
`payout_destination` link scoped to the seller's verified connected account;
creating a link requires a single-use step-up proof. Verified eligible sellers
can enroll and refresh the destination from desktop and mobile payout setup.
After the seller completes enrollment, `POST
/api/v1/payments/payout-onboarding/me/payout-destinations/refresh` reads and
revalidates destinations under that account and persists only a provider-
returned approved, usable USD bank destination. The client cannot choose a
destination ID. USD seller checkout is refused until this verified binding is
usable; NGN bank and identity binding is unchanged.
Provider verification outages fail closed with a temporary-unavailable response
rather than asking the seller to replace a valid destination.

The current platform-only checkout does not credit the seller's connected
balance. After authoritative settlement, a durable platform-to-connected-account
movement funds the seller's gross payable, including the payout fee. Nantty
waits for that movement to succeed before issuing the account-scoped payout, so
the connected balance is not collected into the platform and debited again.
For integer fee boundaries, the payout uses the smallest net whose actual quoted
fee plus net covers the seller payable. If that gross exceeds the payable by one
minor unit, the platform funds and books the difference as a payment-processing
expense; a larger difference is rejected rather than charged to the seller.
Successful direct USD settlement is covered by the hosted fake-provider flow;
live/sandbox certification is still required. A failed payout returns the
verified funded gross amount before the seller's failure outcome releases any
hold; unresolved funding or returns remain held for reconciliation.

Each Bachs collection, delivery, payout and compensation leg now has a durable
`provider_money_legs` intent with immutable amount, fee, currency, source,
destination and idempotency context, plus its claim/submission times, attempts,
provider ID and outcome. Competing workers claim a leg under a database lock.
Recovery re-reads the exact provider leg before resending, so a paid collection
can resume delivery, while a pending or failed collection never triggers
delivery. An intent that crashed before provider submission remains safe to
resume.

A confirmed failed delivery or payout after collection starts a separate
idempotent compensation transfer for the gross collected amount, including the
retained payout fee. Nantty verifies that return before applying the upstream
failure outcome that releases the hold. Pending or failed compensation keeps
the operation processing and its hold in place, with a reconciliation case for
a verified rejection. Submitted writes whose outcomes cannot be proven are marked
reconciliation-required with an auditable reason, even within Bachs's
24-hour idempotency window; provider pagination or a not-found response is not
proof that a write never occurred. A saved provider ID is re-read directly
and checked against the saved context. Pre-submission intents can still be sent
after a crash because they have no submitted timestamp. A claim is fenced by
its attempt number and must be current when the submission boundary is recorded.
Once that boundary is committed, a crash before the actual HTTP request is
indistinguishable from a lost reply and remains held for reconciliation.

## Explicitly unsupported (returns `ErrCapabilityNotSupported`)

**Parent #116 Connect cutover blocker:** the current account-creation request
still includes the old `transfers` and `virtual_accounts` capability names.
The mirrored [Connect migration guide](bachs/reference/connect/migrate/changes.md)
states that New Connect rejects those names in favor of `platform_transfers`
and `ngn_virtual_accounts`, while capability-list and webhook responses may
still use legacy names. The documented cutover is 22 December 2026 at 22:59
UTC. The parent integration must migrate and verify its request and response
handling before launch; this coin-safety follow-up does not implement that
provider-contract migration.

| Capability | Behaviour |
| --- | --- |
| Funding reversal of a wallet deposit | No Bachs API. The gateway releases the deposit hold and returns `422 FUNDING_REVERSAL_NOT_SUPPORTED`; finance handles the return manually |
| Look up a wallet by virtual-account number | No Bachs API. Deposits are matched by the connected account on the event |
| Connected-account checkout settlement and split charges | The current adapter accepts platform-only checkout. Nonempty settlement accounts, platform-fee fields and split entries are rejected before creating a checkout; documented Bachs destination-charge support is not yet exposed by this adapter |
| Settlement and subaccount settlement listings | Bachs settles to balances; settlement lag is tracked in our ledger (`providerSettlements`: NGN immediately, other currencies after 72 hours) |
| Bachs-managed subscriptions in currencies other than USD | Bachs recurring-product subscriptions are USD only |
| Direct creation of a Bachs-managed subscription from an existing customer | Bachs requires a recurring-product checkout; the generic direct-create interface returns `ErrCapabilityNotSupported` |

Clients show these as explicit states (for example the funding-reversal error
and the identity verification card); nothing reports a fake success.

## Loss-prevention invariants

1. Every intent, wallet, movement, refund, transfer, saved authorization and
   webhook event stores its provider; historical records are never re-routed.
2. Integer minor units internally, decimal strings at currency precision at the
   Bachs boundary. `fee_usd` is never booked as an NGN fee.
3. A charge succeeds only when the settled amount and currency equal the intent
   and nothing remains due. Underpaid while the checkout is open is pending;
   underpaid after it closes, overpaid and `accepted` are failures carrying the
   real paid amount so the gateway records a mismatch instead of fulfilling.
4. Refunds: `processing` is pending and never success; a `409` conflict is
   resolved through the by-charge lookup. Failures before the refund POST is sent
   are wrapped with `interfaces.RefundNotSubmitted` (safe to retry); failures of
   the POST itself stay ambiguous.
5. Payouts and transfers: timeouts, 5xx, lost replies and
   `409 IDEMPOTENCY_IN_PROGRESS` are unknown outcomes that stay pending until a
   read by reference resolves them; they are never marked failed.
6. Every POST carries an `Idempotency-Key` derived from our reference. Bachs only
   caches 2xx replies for 24 hours, so an ambiguous write is reconciled by a read
   before it is ever resent.
7. Webhooks are triggers only: the signature is checked on the raw body, the
   event is stored once in the inbox, and refund and dispute outcomes are
   re-fetched from Bachs (pinned to the webhook's provider) before posting.
8. `X-Account-Id` is set explicitly on every connected-account call; a missing
   header would silently act on the platform account.

## Money bugs fixed during the migration

- Refund webhooks could complete a refund without re-reading the provider; the
  outcome is now re-fetched through `ReadRefund`.
- Dispute webhooks were resolved through the default provider instead of the
  provider that sent them; disputes are now pinned to the webhook's provider.
- A funding reversal that the provider cannot perform left the deposit stuck in
  reversal-pending; it now releases the hold and reports the unsupported state.
- Lost replies of off-session saved-card charges were not recoverable; the
  charge is now looked up by its idempotent reference before any retry.
- Escrow direct payouts waited forever for a settlement record that Bachs never
  sends; settlement is now marked after the per-currency lag.
- A duplicate card charge (a late or racing card payment on an already-paid
  checkout) is recorded under a derived `-late-` reference, but the Bachs payment
  keeps the original reference; the refund check refused it, so the buyer stayed
  charged twice. Refunds and refund lookups now use the original reference.
- PR #119 separately keeps verification-billing refunds pending until the
  provider confirms them.

## Tests

- Adapter tests with an `httptest` server: `tests/integrations/bachs*_test.go`
  (happy paths, pending, mismatch, under/overpayment, signature failures,
  idempotency headers, `X-Account-Id` scope).
- The money harness and integration tests run against the fake Bachs API in
  `integrations/paymentsTesting/fakeBachs*.util.go`.
- End-to-end money flows: `services/go/deployables/bachsFlows/tests`. The Ghana
  buyer/verified Ghana seller direct USD payout flow enrolls and refreshes a
  seller-bound approved USD destination, rejects pending, wrong-owner and
  wrong-currency destinations before checkout, and asserts account scope and
  exact-once gross funding/payout balances. Raw unapproved USD bank details
  remain unsupported.
- A deterministic stale-reconciliation race regression verifies that a
  concurrent authoritative success cannot be overwritten by a stale update.
- Hosted run 49302027969 passed Payments, Wallet, focused recovery and backend
  convention checks; subsequent Ghana USD enrollment and direct payout coverage
  also passed using the fake. These results are not provider certification.
  Current-head external PR checks require maintainer approval. Embedded CodeQL
  skipped analysis because its database exceeded the size limit.
- The hosted runner follow-up passed the full Payments, Wallet and Bachs flow
  suites, including the one-minor-unit rounding and pending connected-payout
  return regressions. Real-provider sandbox checks and legal review remain
  launch gates.
- Sandbox smoke stack: `security/regression/startSandboxStack.sh` serves the same
  fake on 127.0.0.1:18998 (`TestServeFakeBachsForLocalApiSmoke`) for
  `services/scripts/apiSmoke` and `services/scripts/browserE2e`.

## Payout profile binding

Approved USD destinations use a versioned HMAC fingerprint over the provider
account, destination ID, personal profile ID, country revision, and country.
The existing fingerprint column persists this binding; no schema change or
automatic backfill of old approvals is performed. Provider account creation
idempotency also includes the profile ID and country revision.

Checkout, direct payout preparation, and payout dispatch recheck the current
profile against the binding. Preparation takes a profile row lock inside its
money transaction. Checkout rechecks after the provider's remote verification.
Changing country and restoring it cannot revive an old destination. Replacing
the profile also invalidates it, even when the country and revision match.
Destination refresh refuses to bless a stale binding using old verification.
The seller must complete payout identity verification and destination setup
again. Existing unversioned destination fingerprints require the same process.
Already prepared payouts remain pending when the binding is stale; this guard
does not discard earnings or mark a provider payment successful.

`payments.payoutProfileBinding_integration_test.go` covers unchanged bindings,
country reversions, profile replacement, checkout rejection, preparation and
dispatch rejection, and refresh rejection. Hosted database execution and a real
Bachs sandbox payout remain verification gates.

## Sandbox verification gates before launch

1. Connected accounts can each hold an NGN virtual account, and deposits arrive
   as payments on that account with the documented event shape.
2. Webhook payload shapes for payments, refunds (`refund.paid` / `status`),
   payouts, transfers, disputes, subscriptions and account/capability events.
3. Destination-charge settlement: `transfer_data` and `platform_fee` amounts and
   the fee bearer.
4. Payout fees and the `amount` (net delivered) semantics, plus destination
   review (`is_usable`).
5. Transfers back from a connected account (`destination: self` with
   `X-Account-Id`).
6. KYC: which requirements a BVN person satisfies, and how restricted
   capabilities resolve.
7. Fund ownership of connected-account balances, confirmed in writing by Bachs
   and reviewed by Nigerian counsel.
8. Live keys, the webhook endpoint registration and, if used, API-key IP
   allowlisting of `terraform output nat_public_ips`.

## BVN binding approval blocker

Bachs' [person read API](https://docs.bachs.io/api-reference/persons/read-a-person)
returns `bvn_provided` and a general verification status. The BVN is never
returned and the verification object does not report how verification was
established. These fields cannot attest that the verified representative used
the BVN in Nantty's sealed onboarding binding.

Bachs bank validation therefore cannot start, and existing Bachs validation
records cannot satisfy the current binding check. Payout eligibility must
remain blocked until Bachs documents and supplies an authoritative attestation
of the submitted BVN for the specific person and account, or an independently
approved verification method provides that binding. Do not treat a successful
person creation, `bvn_provided`, or an active payout capability as that proof.
