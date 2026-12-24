# Nantty Payment, Ledger, Escrow & Subscription Security Assessment

## Verified direct-sale fee allocation — 2026-12-19

Platform-collected checkouts allocate the verified provider processing fee across all direct and escrow groups using integer largest-remainder weights. They no longer retain a direct group's old 1.4%-capped estimate or push its variance into escrow groups. A 100,000 payment with a verified 2,000 fee produces a 98,000 direct payable; original quote metadata is not mutated. Gross group application matches platform collection and direct-sale fee recovery remains represented in the balanced ledger. Provider-split collections retain the existing externally committed share contract. This changes future settlement only; already settled financial rows are not edited. Runtime verification remains pending in GitHub.

## Saved payout-failure recovery — 2026-12-19

The finalizer checks persisted definitive payout-leg failure before generic provider queries, avoiding a missing-resource response hiding a compensation obligation. Confirmation and prepared sending use the same guard. Saved provider, amount, fee, currency and destination must match the transfer or recovery fails closed. The guard does not infer failure from timeout/absence and does not retry a bank payout. Compensation still uses the existing stable money-leg identity and verified original gross amount; pending, ambiguous, absent-history or failed compensation keeps the hold and reconciliation state. Only verified returned funds allow the existing terminal-failure transition and hold release. Hosted regressions are pending; no real provider payout is claimed.

## Coin provenance correction — 2026-12-18

Account posting order is now assigned in PostgreSQL under the ledger account row lock, with a positive per-account unique sequence and the existing append-only protections. Caller-supplied sequence values are overwritten by the trigger. Timestamps and UUIDs remain descriptive, not authoritative replay order. Roll out the migration before the application; legacy histories with ambiguous balance chains require reviewed reconciliation rather than guessed order, and downgrade cannot silently remove sequence evidence.

Outgoing transfer replay records the original FIFO lot allocations (gross sender debit including transfer fee). The reversal credit must match those allocations exactly and restores their original provenance; it does not create a fresh purchase/earnings lot. Missing or repeated reversals fail reconciliation rather than granting new withdrawal rights. No wallet balance, financial amount, public authorization policy or provider verification rule is weakened. Hosted database/race verification is pending.

Staff purchase reversals now reject purchases with persisted finalized chargebacks under the same purchase row lock used by chargeback ingestion. This is the fail-closed overlap policy: it prevents a second full circulation reversal/cash refund and avoids treating previously clawed coins as user spending. It includes zero-coin rounding cases because a cash chargeback still exists. Query errors also abort the transaction. Existing earlier-refund-then-chargeback handling continues to suppress another coin clawback. Residual cash refunds after a partial chargeback require reconciliation; this change does not silently approve them.

## Coin price selection update — 2026-11-27

The country-specific coin package change keeps price selection server-side. Package discovery resolves an account/profile or trusted proxy country; checkout independently resolves the charge country and records the chosen amount/currency on the payment intent and purchase. Country override keys are validated against supported country/currency pairs and cannot override a different region's currency. Admin inputs are normalized to uppercase currency/ISO country codes, and duplicate aliases are rejected before persistence so Go map iteration cannot select an arbitrary value. The existing currency and USD fallback remains available. Idempotency binds the purchase request to country and currency, preventing replay under a changed region from silently reusing a different-priced purchase. StoreKit and Play Billing remain authoritative for app-store localized prices; a server-side amount or client callback is not proof of settlement. Focused local tests do not constitute live provider or native-store verification.

Mobile coin StoreKit/Play Billing follow-up: the app now requests the store's localized product display price and submits completed purchase receipt data to the authenticated Wallet receipt endpoint. It acknowledges/finishes the consumable only after the backend reports successful authoritative verification. Client-side tests verify this ordering, but do not validate live Apple/Google credentials, storefront configuration, account-intent binding, pending-purchase restart recovery, or refund notification behavior. Do not represent the store purchase path as end-to-end verified until those are exercised and the remaining recovery/binding gaps are addressed.

## Creator cash-out authorization update — 2026-11-27

`POST /api/v1/creators/earnings/convert` now fails closed unless the account is an approved Creator Program member, has the existing verified payout account and required payout verification level, is not under a monetisation hold, and has no unresolved wallet risk flag. The approved-membership row is locked in the same database transaction as conversion. Scheduled movement from creator payable to the provider wallet repeats the program/hold/risk check in its own transaction, so an old payable cannot bypass revoked creator standing. Integration regressions cover non-member denial, hold denial, open-risk denial, approved conversion, payout, and unchanged balances on denied calls. Local Wallet suite, vet, backend-file-length and diff checks passed on 2026-11-27. This is not provider sandbox or staging verification; production Creators schema access grants and live payout behavior remain unverified. Other purchase, fee, reversal and payout-policy controls retain their statuses in the sections below.

- **Scope**: `services/go/modules/{ledger,payments,wallet,subscriptions,escrow,creators}` (`goMoney`), `services/go/modules/orders` (`goCommerce`), `services/go/modules/ads` (`goAds`), `services/go/modules/users` (`checkmarks`), and client billing surfaces (`webapp`, `mobile`, `ads`, `seller`, `admin`).
- **Verification Basis**: White-box Go/TS code review + frontend/gateway contract suites. **Go test execution, live PostgreSQL concurrency stress tests, and live PSP/Apple/Google sandboxes could not execute in this environment (`go`, PostgreSQL, and PSP credentials absent).**

## Verification correction — 2026-11-27

The dated environment limitation above is historical and no longer describes this checkout: Go and isolated PostgreSQL 17 are available. Full Go test suites for Users, Admin, Wallet and Ads passed against the isolated test database; the Ads suite now includes concurrent settlement exact-once assertions. Frontend Admin/Webapp/Mobile/Studio typechecks and the relevant contract/creator tests also passed. These local tests do **not** verify live Bachs/Apple/Google transactions, app-store revocation notifications, a production payout provider, deployed database grants, or AWS staging. Coin purchase/refund completion, creator payout cadence, and advertiser-to-creator reserve/refund reconciliation remain partial or externally blocked. Exact commands and boundaries are recorded in `docs/integration/NANTTY_VERIFICATION_AND_TEST_EVIDENCE.md`.

---

## 1. Financial Invariants & Control Review

| Domain | Control Verified in Code | Risk / Gap Status |
| --- | --- | --- |
| **Double-Entry Ledger & Concurrency** | Ledger postings balance debits/credits; checkout (`checkout.service.go`), stock reservations, wallet debits, and account deletion use PostgreSQL transactions with row-level `ForUpdate()` locks. | Static verified; concurrent race tests require Go + PostgreSQL CI run. |
| **Server-Authoritative Pricing** | Order checkout, ad boost pricing, subscription checkouts, and Black Government billing compute prices strictly server-side; client price tampering cannot alter settlement amounts. | Verified in Go services (`checkout.service.go`, `blackGovernmentBilling.service.go`). |
| **Idempotency & Replay Prevention** | Gateway & BFFs forward `Idempotency-Key`; payment webhooks persist `SHA-256` payload digest + `(provider, event_key)` uniqueness in `webhook_events` (`webhookProcessing.service.go`) before claiming & processing. | Static verified; `SEC-2026-002` fixed IAP `OriginalTransactionId` replay/rebind. |
| **Bachs Webhook & Card Security** | `webhooks.controller.go` enforces `1 MiB` `MaxBytesReader`; `HandleProviderWebhook` verifies provider signature before DB storage and redacts reusable card secrets (`utils.RedactReusableCardSecrets(rawBody)`). Amount mismatches route to `webhookNeedsFinanceReview` instead of crediting blindly. | Static verified; live Bachs sandbox unverified (`SEC-0012`). |
| **Apple App Store & Google Play IAP** | Apple JWS verifies certificate chain/OID/ES256; Google Play verifies push token / RS256 OIDC; `SEC-2026-002` binds `RedeemStoreSubscription` to `OwnerUserID` and `ProfileID`. | Fixed in code (`storeSubscriptionsSecurity_integration_test.go` awaits Go CI). |
| **Escrow & Seller Reserves** | Escrow transitions (`held -> released \| refunded \| disputed \| partiallyRefunded`) require `X-Internal-Token` or staff permission + single-use step-up (`PAR-015` `DELETE /admin/wallet/seller-reserves/:id` marked `sensitive`). | Verified in `apps/admin` (`82/82` non-CSS contract tests) + Go route/permission catalog. |
| **Creator Tiers (`GIFTING_EXCLUDED`)** | Preserves approved scope: creator subscriptions and payouts are enforced; gifting remains excluded per master specification. | Confirmed. |

---

## 2. Black Government Private Billing & Policy Verification

Aligned with the latest approved founder policy:
- **Private Eligibility & Hidden Pricing**: Government Black pricing/checkout is **never** exposed in public plan tables (`apps/admin/src/contracts/blackGovernmentContracts.test.ts` verifies zero unpaid Black grace days and USD-only monthly-only pricing).
- **Pricing**: **USD 300/month** for verified Nigeria (`NG`) legal jurisdiction; **USD 500/month** for verified non-NG jurisdictions; **annual billing disabled**; **discounts disabled** (`ErrBlackDiscountsDisabled`).
- **Manual Review & Checkout Authorization**: Requires manually approved Black verification, verified institutional email (`SendBlackInstitutionalEmailOtp` / `VerifyBlackInstitutionalEmail`, `SEC-0027` sealed OTP), and staff-issued time-bounded `PrivateCheckoutEnabled` window (`UpdateBlackCheckoutAuthorization`).
- **Card Removal Auto-Pause & Settlement Fail-Closed (`SEC-2026-001`)**: Removing the recurring USD card immediately auto-pauses entitlement; delayed/late webhook settlement (`renewalSettlement.service.go`) now fails closed if verification is missing, unapproved, revoked, or institutional email is unverified.

---

## 3. Environment & Runtime Verification Limits

### Native coin store account binding — PR #83, 2026-11-28

Wallet issues stable opaque account tokens per authenticated user and store. The mobile client binds Apple `appAccountToken` or Google's obfuscated account identifier to that token; receipt redemption validates the provider-verified token against the current authenticated user inside the idempotent credit transaction. Unfinished native purchases are retried and only acknowledged after successful server verification. PostgreSQL and focused mobile tests exist, but this rebased PR head still requires fresh CI; no App Store/Play sandbox or device purchase was run. Provider credentials, store notification/refund handling, and live rollout remain unverified.

> **Honesty Guardrail**: No payment flow is claimed "verified end-to-end against live PSPs" here. Full Go unit/integration tests (`services/go/deployables/bachsFlows/tests/...`, `services/go/modules/subscriptions/...`) and PostgreSQL snapshot/race checks (`security/database/moneySnapshot*.sh`) **must** pass in CI/staging with real DB + sandbox PSP credentials before launch.
The adult-authenticated conversion preview at `GET /api/v1/creators/earnings/convert/quote` returns configured rates only. It grants no payout rights. Conversion recalculates the rate server-side and rejects a mismatched expected cash amount. Payout fees and holds are not included in the preview.
