# Bachs alternative: coverage and launch gates

**Status: groundwork only, not a working or launch-ready Bachs adapter.**
Flutterwave remains the only registered fiat provider. Do not set
`PAYMENTS_PROVIDER=bachs` yet. The isolated reader retrieves a checkout, payment
or refund by ID without interpreting the provider's status, and the signature
verifier is not connected to a public webhook route. Neither can fulfill
payments or move money.

## Documentation availability

Direct retrieval failed DNS resolution in the agent environment, but a
GitHub-hosted snapshot retrieved 295 resources, including the index, both
requested guides and the OpenAPI 3.0.3 specification with 80 paths. Ten links
returned 404, including six API-reference
pages and four placeholder links. The snapshot is preserved as the
`bachs-documentation` artifact of Actions run `48781746211` until 18 December
2026; its manifest records the missing URLs. **The complete documentation has
not been established:** unlinked or dynamically rendered content may also be
missing. Revalidate request and response schemas against the provider sandbox
and resolve contradictory
refund guidance with Bachs before enabling financial operations.

The archive also contains apparent replacements for the six broken API links:
the account, product-unarchive, transfer and platform-fee retrieval pages use
the current `/accounts/get-an-account`, `/products/unarchive-a-product`,
`/transfers/get-a-transfer` and `/platform-fees/get-a-platform-fee` paths under
`/api-reference`; the webhook pages use `/webhooks/retrieve-an-endpoint-event`
and `/webhooks/retrieve-a-webhook-event`. Confirm these replacements against
the relevant integration before relying on them.

Official sources to retrieve and archive when reachable:

| Topic | Official source | Observed contract or unresolved question |
| --- | --- | --- |
| Index | <https://docs.bachs.io/llms.txt> | Retrieved documentation index; some linked pages returned 404 |
| API | <https://docs.bachs.io/api-reference/overview> | Production `https://api.bachs.io`; sandbox `https://sandbox-api.bachs.io`; Bearer secret keys |
| Standards | <https://docs.bachs.io/guides/idempotency> | Public POST/PATCH `/v1/` supports `Idempotency-Key`, scoped to the API key and acting account; only successful JSON responses are cached, for 24 hours |
| Checkout | <https://docs.bachs.io/guides/checkout/checkout-sessions> | Hosted sessions support product carts or decimal-string `pricing`; redirects are not settlement evidence |
| Checkout API | <https://docs.bachs.io/api-reference/payments/create-checkout-session> | POST `/v1/checkout-sessions`; complete response, expiry, reference correlation and hosted hostname still need verification. The captured OpenAPI describes lookup by checkout ID but no checkout list or reference-search endpoint |
| Payment | <https://docs.bachs.io/api-reference/payments/get-payment> | `succeeded`, `accepted`, under/overpayments and refund states differ; examples include `amount_paid` and `fee_usd` |
| Refunds | <https://docs.bachs.io/guides/refunds> | POST `/v1/refunds`; asynchronous; a successful partial refund prevents later refunds on that payment. The guide lists NGN bank transfer as unsupported but also gives bank-transfer timing |
| Refund API | <https://docs.bachs.io/api-reference/refunds/create-refund> | Decimal-string amount; `processing`, `success`, `failed`; verify settled currency, fee treatment and retry rules |
| Accounts | <https://docs.bachs.io/connect/overview> | Platform-owned connected accounts have separate balances, requirements and capabilities |
| Account scope | <https://docs.bachs.io/connect/acting-as-an-account> | `X-Account-Id` selects a connected account. A missing or unrecognized header silently operates on the platform account; validate scope and test it in the sandbox |
| Virtual accounts | <https://docs.bachs.io/guides/virtual-accounts/overview> | One permanent NGN account per Bachs account, not per customer; deposits must be matched to the sender |
| Virtual account API | <https://docs.bachs.io/api-reference/virtual-accounts/create-a-virtual-account> | POST `/v1/virtual-accounts`; issued only in NGN; returns an existing account for the currency |
| Virtual account object | <https://docs.bachs.io/api-reference/virtual-accounts/object> | Permanent platform/connected-account bank number; each deposit becomes a payment |
| Transfers | <https://docs.bachs.io/connect/transfers> | Internal platform/connected-account balance movement, **not an external bank payout** |
| Payouts | <https://docs.bachs.io/connect/payouts> | External payouts debit the account's available balance and require an eligible account and approved destination; no cancellation endpoint |
| Connect migration | <https://docs.bachs.io/connect/migrate/overview> | Old Connect API stops on 17 December 2026 at 22:59 UTC; target the new capabilities and onboarding model |
| Billing | <https://docs.bachs.io/guides/billing/overview> | Recurring checkout products, saved-card renewals and a hosted customer portal |
| Subscriptions | <https://docs.bachs.io/guides/subscriptions/overview> | Subscriptions begin with recurring checkout products; no POST `/v1/subscriptions`; verified events control entitlements |
| Webhooks | <https://docs.bachs.io/guides/webhooks/overview> | HMAC-SHA256 of timestamp, dot and raw body; legacy headers and V2 rotation signatures; 300-second tolerance |

## Backend replacement map

Paths below are relative to `services/go/modules/payments/src` unless qualified.
Existing interfaces are reusable boundaries, **not proof that Bachs offers the
same financial semantics**.

| Money surface | Current boundary / implementation | Required Bachs work |
| --- | --- | --- |
| Provider selection | `container/{payments,providerCapabilities}.container.go`, `configs/payments.config.go`, `constants/payments.constant.go` | Register separately configured adapters; remove Flutterwave-only validation only after capabilities work; retain both providers for existing records |
| Order checkout | `interfaces/paymentProvider.interface.go`, `integrations/flutterwaveCharges.integration.go`, `modules/checkoutPayments` | Implement hosted checkout and server verification; correlate the stored reference and expected amount/currency; preserve split allocations and escrow rules |
| Web coin purchases, wallet and ad top-ups | Charge interface; `constants/payments.constant.go` purpose/reference mapping; gateway and wallet modules | Route each purpose through its stored provider; mint/credit only after verified exact settlement; preserve provenance and fee accounting |
| Mobile digital purchases | Apple/Google receipt integrations and store notifications | **Remain Apple IAP / Google Play**; Bachs is not a blanket replacement for digital goods consumed in mobile apps |
| Physical purchases on mobile | Order checkout and mobile commerce flows | Verified hosted checkout plus existing return flow; no entitlement or balance mutation from the return URL |
| Settlement and asset accounting | `modules/gateway/services/{paymentCollectionPosting,providerSettlements}.service.go` | Replace provider-name financial assumptions with verified settlement semantics; do not credit a provider asset or seller allocation twice |
| Escrow, seller debt and refunds | Escrow module; `interfaces/{paymentProvider,refundLookup}.interface.go`; Flutterwave refunds | Confirm custody, release and reversal support; track asynchronous refund completion; block unsupported bank-transfer refunds rather than inventing success |
| Provider wallets and virtual accounts | `interfaces/walletProvider.interface.go`, Flutterwave wallets/reversals; `modules/providerWallets` | Map users to connected accounts before issuing a permanent NGN bank number; confirm ownership, balances, statements, closure, funding reversal and account capabilities |
| Seller/creator connected accounts | `interfaces/payeeProvider.interface.go`; `modules/connectedAccounts` | Do not reuse Flutterwave recipient or subaccount IDs; implement connected-account creation, requirements, capability activation and account-scoped requests |
| Bank directory and payout identity | `interfaces/identityVerifier.interface.go`; `modules/{banks,payoutOnboarding}` | Verify Bachs bank/account resolution and identity/onboarding APIs; do not treat a Bachs account ID as completed BVN consent |
| External withdrawals | `interfaces/payoutProvider.interface.go`; Flutterwave transfers; `modules/gateway/services/walletPayouts.service.go` | Implement account-scoped payout destinations and payouts with verified fees, outcomes and reconciliation; internal Connect transfers cannot satisfy this interface by themselves |
| Internal money moves and donation revenue | Wallet movements; wallet/creator/live modules | Move between the correct provider accounts exactly once; preserve coin donations, creator eligibility and earned-coin conversion; do not reintroduce gifts or games |
| Chargebacks and disputes | `interfaces/disputeAndSubscriptionProvider.interface.go`; `modules/gateway/services/chargebackLedger.service.go` | Fetch authoritative dispute state, reserve exposure, submit evidence and compensate final losses; current withholding code explicitly checks Flutterwave |
| Saved cards and recurring charges | `interfaces/savedCardProvider.interface.go`; `modules/savedCards` | Verify consent, customer ownership, reusable authorization and off-session charging; never pass Flutterwave card tokens to Bachs |
| Platform and creator subscriptions | Subscription interface, subscriptions module and store verifiers | Use verified recurring product/checkout contracts and renewal/invoice events; adapt the existing plan/subscription interface rather than guessing an unsupported create-subscription endpoint |
| Webhook inbox and replay | `modules/webhooks`, `interfaces/webhookNotification.interface.go` | Authenticate raw bytes, persist provider/event identity, normalize only documented envelopes, process idempotently and re-fetch monetary outcomes |
| Reconciliation and staff tooling | `modules/reconciliation`, `modules/providerWallets/controllers/staffPayments.controller.go` | Provider-scoped statements, funding/reversal/settlement imports, mismatch freezes, replay and audit; remove staff Flutterwave-only filter only with real Bachs support |
| Transport and operational failure | `integrations/providerHttp` | Reuse timeouts and breakers; read retries only; authenticated money writes with stable idempotency and outcome reconciliation, never automatic cross-provider failover |

## Client, sandbox and deployment map

| Surface | Files / applications | Required change before activation |
| --- | --- | --- |
| Hosted navigation | `apps/{webapp,seller,ads}/src/utils/hostedCheckout.util.ts` | Verify Bachs' actual hosted checkout hostname, then add exact HTTPS allowlists; never accept arbitrary hosts, userinfo or wildcard domains |
| Browser security policy | `apps/{seller,ads}/src/server/contentSecurityPolicy.service.ts` | Add only verified hosted origins where needed; keep frame restrictions and safe return handling |
| Mobile | `apps/mobile/src/types/{commerce,providerWallet}.type.ts`, payment copy, wallet/checkout screens | Provider-neutral labels, verified physical checkout URL handling, funding instructions and explicit unsupported-operation feedback; preserve store billing |
| Consumer web | `apps/webapp` wallet/BVN consent components, wallet service, commerce types | Connected-account and funding-account presentation; do not label Bachs account requirements as Flutterwave BVN consent |
| Seller dashboard | `apps/seller` billing settings, wallet account card, order/subscription types | Correct settlement, currency, fees and billing portal; pending/failure states; neither provider's identifiers reused |
| Ads | `apps/ads` payment settings, top-up dialog, billing types and environment | Verified top-up settlement, receipts and balances; provider-neutral presentation without changing ad redirects |
| Creator Studio | `apps/studio` payout wallet and consent components | Bachs onboarding/capability state and real bank payout availability, not a virtual-account-only success screen |
| Admin | `apps/admin` payment webhook workspace, pricing and payout views | Provider filters, original-provider replay, reconciliation cases and clear capability errors |
| Public product/legal copy | `apps/web` seller fees and money/privacy terms; mobile/web legal mocks | Accurate fund ownership, refunds, fees and processor disclosures; financial/legal review before promises change |
| Developer sandbox and mocks | Provider-wallet/billing/order mocks across these apps; `integrations/paymentsTesting` | Separate simulated Bachs fixtures, deterministic event/replay cases and no accidental live writes; validate against official sandbox |
| Infrastructure | `infra/aws/modules/platform/deploy.tf`, `infra/aws/modules/edge/{waf,variables}.tf` | Runtime secrets and default selection; provider-specific raw-body webhook routing/authentication/rate limits; retain old webhook endpoints |
| Docs and launch runbooks | `docs/architecture/payments.md`, `docs/integrations/flutterwaveMigration.md` | Describe both rails only after implemented; keep Flutterwave-specific operational instructions for historical transactions |

## Loss-prevention invariants

1. Persist the provider on each intent, connected account, wallet, movement,
   refund, transfer, saved authorization and webhook event. Changing the default
   must not redirect historical verification, refunds or payouts.
2. Use exact integer minor units internally and decimal strings at the Bachs
   boundary. Validate currency exponents, precision, positivity and overflow.
   `fee_usd` must not be booked as NGN fees without an authoritative conversion.
3. Underpaid, overpaid or `accepted` payments must not automatically mint the
   requested full coin pack or release the requested full order amount. Compare
   authoritative settled amount/currency with the stored intent.
4. Reserve outgoing funds before dispatch. Timeouts, 5xx and unknown outcomes
   are not failed payouts: reconcile the same provider/reference before retry,
   compensation or reservation release.
5. Use stable `Idempotency-Key` values and database uniqueness. A valid webhook
   signature does not prevent replay or make an event final; the inbox, verified
   provider lookup and ledger journal idempotency remain mandatory.
   Bachs caches only successful JSON responses for 24 hours, without extending
   the lifetime on replay. A timeout or 5xx can have an uncached side effect;
   even the same key is not proof that an ambiguous write can safely be resent.
   Preserve the exact request and account scope and reconcile first.
6. Never auto-failover an ambiguous write from Bachs to Flutterwave, or vice
   versa. Keep balances, credentials, IDs and customer authorizations separate.
7. Unsupported capabilities return explicit errors; no fake success, guessed
   endpoints, silent settlement skips or fallback to another provider.
8. Confirm fund ownership, account scope, regulatory responsibilities and refund
   obligations before replacing the PSA custody model with Connect accounts.

## Billing refund safety finding

The existing verification-billing refund path currently records any provider
outcome other than explicit failure as successful, including a pending refund.
Its callers can consequently mark a verification refund complete before the
provider confirms it. A negative lookup after an ambiguous provider response
can also lead to another refund attempt without proof that the original was not
accepted. PR #119 proposes keeping unconfirmed outcomes pending and requiring
provider confirmation rather than resending them. It is not yet validated or
merged. Historical refunds previously recorded as successful need provider-side
reconciliation; this change cannot establish their real outcomes.

## Included groundwork and remaining acceptance gates

The draft also routes existing web-subscription charge verification and
cancellation through the provider stored on the subscription, with regression
coverage for default changes and missing original adapters. The unregistered
Bachs reader uses the documented payment-by-ID endpoint with explicit platform
or connected-account scope, checks the returned ID and parses NGN and USD decimal
amounts exactly; it rejects other currencies. The checkout lookup checks the
session ID and expected reference before returning a payment ID; the payment
lookup also exposes a valid checkout ID when present. Its scoping
behavior still needs sandbox verification. An isolated exact-settlement check
rejects mismatched checkout/payment IDs, references, currency, amounts and
statuses, including underpayments and overpayments, and requires the same
explicitly configured account scope for both reads. It is not connected to
fulfillment or ledger posting; effective provider account scope still needs
independent sandbox validation.
Other mapped
provider-pinning gaps remain open.

The read-only refund lookup requires matching refund, charge and reference IDs.
It preserves processing status, requested and returned amounts, fee and fee
bearer separately; its currency must come from the independently verified
settlement currency of the charge. It cannot issue or reconcile refunds and
does not determine whether a refund succeeded.

`VerifyBachsWebhookSignature` implements authentication of the documented legacy
and V2 headers with exact raw-body HMAC, constant-time comparison, rotation
signatures, a five-minute window and no downgrade from malformed V2 to legacy.
Focused tests cover changed bytes, wrong/missing secrets, duplicate/malformed
headers, rotation, overflow timestamps and both exact tolerance boundaries.
It deliberately does not register Bachs or expose a partly working payment rail.

Launch requires all mapped capabilities to be either implemented and verified or
explicitly disabled in backend and every client with an approved product policy.
Required evidence includes official sandbox checkout/funding/refund/bank-payout
contracts, a complete retrieved documentation index, connected-account ownership
confirmation, event fixtures, concurrent/replayed/ambiguous outcome regressions,
provider-pinning regression cases, reconciliation equality and passing current-head
GitHub Actions. No local builds, tests or dependency installations are required
by this work.
