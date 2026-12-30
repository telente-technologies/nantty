# Payments architecture

> **Provider (owner, 2026-12-12):** Bachs is the only fiat payment provider, including seller and creator KYC through Bachs Connect. Apple App Store and Google Play billing stay as they are for mobile digital goods. Each verified Nigerian user's wallet is a Bachs connected account in their name with its own NGN virtual account, and Nantty never holds customer money. Detailed coverage, unsupported capabilities, loss-prevention invariants and sandbox gates: [`bachsMigration.md`](../integrations/bachsMigration.md). This file keeps the architecture view. Flutterwave, the previous provider, was removed from the codebase on 2026-12-12; only applied database migrations still mention it.

Status date: 2026-12-12.

Labels: **EXISTING** (in code), **MOCK-ONLY** (frontend mocks), **PROPOSED**, **OPTIONAL FUTURE**.

## 1. What exists today

Updated 2026-12-12 from the code. Later sections still carry some PROPOSED labels from earlier drafts; where they disagree with this table, the table and the code win.

| Item | State | Evidence |
| --- | --- | --- |
| go-money deployable with the payments, wallet, ledger, escrow, subscriptions and creators modules, routed by the gateway | EXISTING | `services/go/deployables/goMoney/server.go`, `services/typescript/gateway/src/routes/upstream.routes.ts` |
| Bachs adapter: platform-only checkout sessions (connected settlement and split fields rejected), exact-settlement verification, saved-card charges, refunds, disputes, payouts and payout destinations, transfers, connected accounts (wallets and KYC), virtual accounts, subscriptions | EXISTING; the only fiat provider; see capability limits below | `services/go/modules/payments/src/integrations/bachs*.integration.go` |
| Apple App Store and Google Play receipts and server notifications | EXISTING | `payments/src/integrations/appleAppStore*.go`, `googlePlay*.go` |
| Webhooks: `POST /webhooks/bachs` through the gateway (raw body), HMAC-SHA256 over `timestamp.body` (`X-Bachs-Signature` / `X-Bachs-Signature-V2`, 5-minute tolerance), stored in the webhook inbox, used only as a trigger; every monetary outcome is re-fetched from Bachs before posting | EXISTING | `payments/src/integrations/bachsWebhook*.integration.go`, `webhookEvent.schema.go` |
| Seller and creator KYC: Bachs Connect account, representative person with BVN, requirements and capabilities, hosted onboarding link when Bachs needs more, `account.*` / `capability.*` webhooks refresh the state | EXISTING | `bachsConnect.integration.go`, `payments/src/modules/gateway/services/accountVerification.service.go` |
| gRPC `LiveMoneyService`, `CheckoutMoneyService`, `AdsMoneyService` served by go-money and called by go-live, go-commerce and go-ads | EXISTING | `services/contracts/proto/nantty/money/v1/*.proto`, `wallet`, `creators`, `escrow` `src/app.go` |
| Escrow locked in the buyer's own wallet (`CustodyBuyerWalletLock`), release, disputes, refunds, clawback and seller debt | EXISTING | `services/go/modules/escrow/src/modules/escrows/services/escrowWallet*.service.go` |
| Selling eligibility: outside the wallet countries (`WALLET_PSA_COUNTRIES`, default `NG`) a seller must be payout-verified; debt over the limit blocks selling | EXISTING | `payments/src/modules/gateway/services/sellingEligibility.service.go` |
| Idempotency: money requests stored in Postgres (`idempotentRequest.schema.go`); HTTP replay cache in Valkey; every Bachs POST carries an `Idempotency-Key` derived from our reference | EXISTING | `payments/src/databases/schema`, `services/go/platform/idempotency` |
| Daily reconciliation against Bachs balances, payments, refunds and payouts | EXISTING | `payments/src/modules/reconciliation` |
| Wallet and balance screens in mobile, the seller dashboard and Studio | Read the wallet ledger in backend mode; mocks remain for mock mode | `apps/mobile/src/screens/{wallet,escrow}`, `apps/seller`, `apps/studio` |
| Money flow tests against a fake Bachs server | EXISTING | `services/go/deployables/bachsFlows/tests/*_test.go`, `payments/src/integrations/paymentsTesting/fakeBachs*.util.go` |
| Production go-live | BLOCKED on live keys and the sandbox verification gates | [bachsMigration.md](../integrations/bachsMigration.md) launch gates |

## 2. Two economies

Rule: **the product being sold decides the rail, not the app it is sold from.**

| | Physical economy | Digital economy |
| --- | --- | --- |
| Goods | Marketplace products, shipping fees | NanttyCoins, gifts, premium, creator subscriptions, in-app boosts |
| Unit | Fiat `Money` (int64 minor + currency, store currency) | Coins (plain integer, own unit; **never money, never mixed with fiat**) |
| Rail | Bachs hosted checkout (card, bank transfer) or the buyer's funded wallet, one intent per checkout | Mobile apps: Apple IAP / Google Play Billing. Web: Bachs checkout or wallet, into Nantty's platform balance |
| Holding | Escrow per order group, locked in our ledger inside the buyer's own Bachs wallet account until release; release moves buyer account → seller account with Bachs transfers. Card money settles to the platform and is moved into the buyer's account. Outside NG (no wallet): direct payment, no escrow | Spendable coins (bought) and earned coins (creator side) |
| Payee | Seller's wallet account, then a withdrawal: the amount plus the payout fee is collected from the seller's account to the platform and paid out to their bank. Commission goes seller account → platform | Creator share of gifts, paid platform → creator account, then withdrawn |
| Owner | go-money (payments, escrow, seller balances, payouts) + go-commerce (orders) | go-money (coins, gifts, subscriptions, creators) |
| Refund | Before release: unlock in the buyer's wallet (or refund to the card on request). After release: refund only the amount released to the seller; Nantty keeps the escrow and processing fees and any shortfall becomes seller debt | Store refund notification: claw back coins or flag account |

### 2.1 App-store rules (owner-relevant, verify before launch)

Store policies change and differ by region. **Re-check Apple App Review Guidelines section 3.1 and Google Play Payments policy, plus any regional alternative-billing programs, before launch and again on each major release.** Treat the table as the working assumption, not legal advice.

| Rule | Consequence for design |
| --- | --- |
| Digital goods consumed inside the iOS/Android app (coins, gifts, premium, creator subscriptions, in-app boosts) must be sold with Apple IAP / Google Play Billing | Mobile coin store uses store products only. No web checkout, no external payment link inside the apps |
| Store takes about 15 to 30 percent | 1 coin is not NGN 1. Each channel has its own price and coin amount so that the **net value per coin after the channel cost is the same**: `coins = floor(price x (1 - channelFee) / netValuePerCoin)`. App packs give fewer coins per naira (store cut 15 to 30 percent); web packs through Bachs give more (only the card processing fee). `CoinPack` needs a `channel` (`app_ios`, `app_android`, `web`) and per-channel price and coin amount |
| Creator share must be computed after the store fee | Ledger records the store fee as an expense or contra account at purchase. The gift split applies to coins already minted, so the **coin-to-payout rate is a platform decision**: coins bought through stores must be backed at net-of-fee value. Finance sets the payout rate per coin; do not promise a rate in UI copy |
| Physical goods and services delivered outside the app must use external payment | Marketplace checkout stays on Bachs hosted checkout in the apps (the hosted link in an in-app browser with universal-link return) |
| Web (webapp, ads., dashboard., web coin store) may use Bachs checkout | Web coin pack is the better-value path for users. **In-app, never link to or mention the cheaper web price**, except in regions whose steering rules allow it (US and EU rules are the ones to check). **FLAG: re-check Apple 3.1, Google Play payments policy and each region's anti-steering rules before launch and on each major release.** Default is no steering anywhere |
| Seller dashboard plans (seller subscription tiers) | Safest to sell **only on web** (`apps/seller`), never as an in-app purchase prompt in the mobile app |
| Refunds are store-initiated | Server-side receipt verification plus App Store Server Notifications v2 and Google Real-Time Developer Notifications (RTDN) are mandatory, not optional |

## 3. Provider adapters to ledger

Owner direction: **Nantty does not hold customer money.** Fiat payments run on Bachs only. Coverage, gaps and launch gates: `docs/integrations/bachsMigration.md`. This file keeps the architecture view.

Go capability interfaces in go-money: `PaymentProvider` (collections), `RefundLookupProvider`, `WalletProvider` (connected-account wallets), `PayoutProvider` (payouts, fees, balances), `IdentityVerifier` and `AccountVerificationProvider` (Connect KYC, bank account resolve), `ComplianceDocumentProvider`, `PayeeProvider`, `DisputeProvider`, `SubscriptionProvider`, `SavedCardProvider`. Active adapters: `bachs`, Apple IAP, Google Play. The interfaces carry no provider-specific types; a capability Bachs does not offer returns `ErrCapabilityNotSupported` instead of a faked success.

```mermaid
flowchart LR
  subgraph Providers
    BX[bachs adapter]
    AP[Apple IAP adapter]
    GP[Google Play adapter]
  end
  BX --> PT[(payment_intent / provider_movement<br/>provider, ref, status, amount, currency)]
  AP --> PT
  GP --> PT
  WH[Webhook inbox<br/>HMAC signature, store-first, re-fetch by id] --> PT
  PT -->|"posts balanced entries"| LG[(Ledger<br/>source of truth for what money means)]
  LG --> W[User wallet views<br/>derived, never edited directly]
  W --> SS[Escrow locked in the buyer's connected account]
  W --> DS[Seller and creator connected accounts<br/>available, 24h lock, reserved payout]
  W --> CS[Withdrawals<br/>collect from the user's account, payout from the platform]
  W --> PL[Nantty revenue and store-fee accounts]
  PB[(Connected-account and platform balances,<br/>payments, refunds, payouts)] -.->|daily reconcile| LG
```

The ledger decides what every naira means; Bachs balances, payments and payouts are reconciliation evidence. A mismatch opens a case and freezes the affected wallet; corrections are compensating commands only.

| Adapter | Capabilities | Verification | Status |
| --- | --- | --- | --- |
| bachs | Platform-only checkout sessions (decimal `pricing`, `payment_method_types`; no connected settlement or split fields), payment lookup by checkout and reference, saved-card charges (`POST /v1/charges`) including Nantty-scheduled renewals, refunds (`/v1/refunds`, by charge), disputes, payout destinations, payouts with the documented fee schedule, balances, transfers between the platform and connected accounts, connected accounts with persons, documents, files, capabilities and account links, virtual accounts, USD recurring-product subscriptions and the customer portal | HMAC-SHA256 webhook signature over `timestamp.body`, 5-minute tolerance; the webhook is only a hint, every outcome is re-fetched by id. Only an exact settled amount and currency marks a charge succeeded (underpaid and overpaid never do). Every POST carries an `Idempotency-Key`; a `409 IDEMPOTENCY_IN_PROGRESS` or a lost reply is an unknown outcome, never a failure | EXISTING |
| Apple IAP | verify transaction, receive refund/revoke/renewal notifications | StoreKit 2 signed JWS verified against Apple chain on the server; App Store Server API for status; Notifications v2 | EXISTING verifier in go-money; notifications PROPOSED |
| Google Play | verify purchase token, acknowledge, consume, RTDN via Pub/Sub push | Play Developer API `purchases.products/subscriptions` get; RTDN authenticated push | EXISTING verifier in go-money; RTDN PROPOSED |

Bachs facts that shape the model (`docs/integrations/bachsMigration.md`):

- Money is a decimal string at currency precision; the adapter converts from int64 minor units and never sends floats.
- Each Bachs account has one permanent NGN virtual account, so every wallet is a connected account per user.
- `X-Account-Id` selects the connected account; a missing header silently acts as the platform, so every wallet call sets it explicitly.
- Idempotency keys are cached for 24 hours and only for 2xx replies.
- Bachs has no funding-reversal API and no lookup of an account by virtual-account number; both return `ErrCapabilityNotSupported` and the gateway handles them explicitly.
- Fund ownership in connected accounts must be confirmed by counsel and Bachs in writing before launch.

### 3.1 Data model (PROPOSED, `money` schema owned by go-money)

```mermaid
erDiagram
  PAYMENT_TRANSACTION ||--o{ PAYMENT_EVENT : "has"
  PAYMENT_TRANSACTION ||--o| LEDGER_JOURNAL : "posts"
  LEDGER_JOURNAL ||--|{ LEDGER_ENTRY : "balanced, sum = 0"
  LEDGER_ACCOUNT ||--o{ LEDGER_ENTRY : "debit or credit"
  PAYMENT_TRANSACTION }o--o| ORDER_GROUP_REF : "physical"
  PAYMENT_TRANSACTION }o--o| COIN_PURCHASE : "digital"
  PAYMENT_TRANSACTION {
    uuid id PK
    text provider
    text provider_ref "UNIQUE with provider"
    text idempotency_key "UNIQUE per actor"
    text status
    bigint amount_minor
    text currency
  }
  PAYMENT_EVENT {
    uuid id PK
    text provider_event_id "UNIQUE with provider"
    uuid payment_id FK
    jsonb raw
  }
  LEDGER_JOURNAL {
    uuid id PK
    text kind
    text idempotency_key "UNIQUE"
  }
  LEDGER_ENTRY {
    uuid id PK
    uuid journal_id FK
    uuid account_id FK
    bigint amount_minor "signed"
    text currency
  }
  LEDGER_ACCOUNT {
    uuid id PK
    text owner_type
    text owner_id
    text currency "COIN allowed"
  }
```

Key constraints: unique `(provider, provider_ref)`, unique `(provider, provider_event_id)`, unique journal `idempotency_key`; a deferred constraint or a code-level check that entries per journal sum to zero per currency; index on `(account_id, created_at)`; balances in a materialized row updated in the same transaction with a `version` column (optimistic lock, plus `SELECT ... FOR UPDATE` on debit paths). Reconciliation target: trial balance equals zero per currency.

## 4. Payment flow (physical, Bachs checkout)

One payment intent per **checkout** (whole cart). Card money settles to the platform balance and is moved into the buyer's wallet account, where escrow is locked per group.

```mermaid
sequenceDiagram
  autonumber
  participant C as Client
  participant GW as Gateway
  participant CM as go-commerce
  participant M as go-money
  participant P as Bachs
  C->>GW: POST /orders/checkout, Idempotency-Key
  GW->>CM: forward
  CM->>CM: recompute totals, payment mode per group, reserve stock (session timeout)
  CM->>M: InitPayment(checkoutId, total, groups, key)
  M->>M: tx1: payment_transaction pending (unique key)
  M->>P: POST /v1/checkout-sessions (reference, pricing, success_url, Idempotency-Key)
  P-->>M: checkout_id, checkout_url (hosted checkout)
  M-->>C: link (redirect on web, in-app browser on mobile)
  C->>P: pays by card or bank transfer
  P->>M: webhook payment.succeeded (X-Bachs-Signature)
  M->>M: HMAC check with timestamp tolerance, store in webhook inbox (unique), 200
  M->>P: GET /v1/checkout-sessions/{id}, then GET /v1/payments/{id} (never trust the body)
  M->>M: tx: mark paid, lock escrow per group in the buyer's wallet account, fee, outbox payment.succeeded
  M-->>CM: event via outbox, SQS
  CM->>CM: commit reservation, groups paid
```

| Concern | Control |
| --- | --- |
| Idempotency key | Required on every money-moving POST, scoped to actor, stored with the request hash; same key + different body returns `IDEMPOTENCY_KEY_REUSED`. `services/go/platform/idempotency` is EXISTING and wired in orders, catalog, inventory, ads and live; payments keeps its durable `idempotentRequest` record in Postgres, with Valkey only as the replay cache |
| Webhook verification | HMAC-SHA256 over `timestamp.body` checked in constant time before parsing, 5-minute tolerance; reject on mismatch with 401; always re-fetch by id; status, `reference`, the exact settled amount and currency must match the pending row (underpaid and overpaid are never success), and the payment id must be unused; no ordering guarantee, so transitions are conditional |
| Duplicate protection | Unique `(provider, provider_event_id)` and `(provider, provider_ref)`; state transition is a conditional update (`WHERE status = 'pending'`), so replays are no-ops |
| Reconciliation | Scheduled job (`jobs-payouts` queue, EXISTING locally) compares the ledger with Bachs daily: every wallet account balance, `GET /v1/balances`, pending transfers and payouts, refunds and disputes; opens reconciliation cases and freezes affected wallets on mismatch; admin ledger page shows breaks (`apps/admin` commerce/ledger, wired through the admin BFF to the ledger API; mocks are only the local default) |
| Late or missed webhook | A sweeper verifies `pending` payments older than N minutes by API poll |
| Failed payment | No successful charge before the session timeout; reservation released at TTL; no ledger entry; retry opens a new checkout with a new reference |
| Amount tampering | Amount comes from the server-computed checkout, never the client; provider amount compared before marking paid |

### 4.1 Refund and chargeback

```mermaid
sequenceDiagram
  autonumber
  participant A as Admin or seller return
  participant M as go-money
  participant P as Bachs
  participant L as Ledger
  A->>M: Refund(orderGroupId, amount, key)
  M->>M: check escrow state and refundable amount
  alt before release
    M->>L: unlock escrow in the buyer's wallet account (no provider call)
  else buyer asks for a card refund
    M->>P: buyer account → platform transfer, then POST /v1/refunds (Idempotency-Key = refund reference)
  else after release
    M->>P: refund the seller-released portion; Nantty keeps its fees; any shortfall is booked as seller debt
  end
  Note over P,M: chargeback (hourly poll + webhook)
  P->>M: chargeback initiated
  M->>M: freeze matching escrow, pause auto-release, submit evidence
  M->>L: recover from the buyer's account, then the seller's account, then seller debt
```

Refund capacity counts succeeded refunds only; a `processing` refund stays pending and in-flight amounts are released only if the refund fails. Disputes are withheld from the platform balance when opened, freeze remaining escrow, notify the seller and feed risk signals (fraud.md). Source: `docs/integrations/bachsMigration.md`.

### 4.2 Fee lines: direct vs escrow (4 Oct 2026; historical proposal)

The fee amounts below are a superseded design proposal, not the current fee policy. The founder's intended launch policy is
0% sales commission; actual payment-processing and withdrawal charges are passed through at provider cost and disclosed
before confirmation. Fresh-install settings default to zero, but previously persisted revenue settings still require an
audited check before staging or launch. Do not use the historical percentages as current checkout promises.

The old design described two separate fee lines per order group:

| Line | Escrow group | Direct group (verified store only) |
|---|---|---|
| Escrow fee | Historical proposal: 1.5% of the group total including shipping (1% for Business plan); superseded by the zero-commission policy | none |
| Bachs processing fee | Historical allocation proposal; current amount must equal the provider charge and be shown in checkout | Historical allocation proposal; current amount must equal the provider charge and be shown in checkout |

Unverified stores are escrow only. All amounts are int64 minor units. Detail: `docs/pricing.md`.

### 4.3 Verification checkmark share refund

When an identity check is rejected, `subscriptions` emits `verificationCase.refundRequested`; go-money refunds on the original charge:

- Standalone Blue, Gold-only, Black and bundle tiers: the full charge, and the subscription is disabled.
- Seller Pro, Seller Business and Premium: the plan keeps running and only the checkmark share is refunded, capped at the amount paid. Share = the standalone checkmark price for the buyer's region, channel and interval (Blue for Premium, Gold-only for Pro and Business), `regionpricing.CheckmarkShareMinor`. Example (NG, web, monthly): Pro refunds 300000 of 500000 minor units.
- The ledger entry is posted first, under idempotency key `verification-share:{caseId}`, then a Bachs partial refund is requested. The subscription keeps renewing. Google Play and App Store purchases are flagged for manual review (no partial refund API wired).
- Outcome events carry `refundScope` (`full` or `checkmark_share`) and `refundAmount`. Code: `services/go/modules/subscriptions/src/modules/billing/services/verificationRefunds.service.go`, `checkmarkShare.service.go`. Test: `services/go/modules/payments/payments.checkmarkShareRefund_integration_test.go`. Product rules: `docs/pricing.md` section 2.1.

## 5. Digital economy flows

### 5.1 Coin purchase in app (IAP)

```mermaid
sequenceDiagram
  autonumber
  participant App as Mobile app
  participant S as Store (Apple or Google)
  participant GW as Gateway
  participant M as go-money
  App->>S: purchase product id
  S-->>App: signed transaction or purchase token
  App->>GW: POST /coins/iap/receipts
  GW->>M: forward with user id
  M->>S: server-side verify
  M->>M: unique (store, transaction id), risk check
  M->>M: tx: mint coins, journal store-fee and revenue, outbox coins.purchased
  M-->>App: new balance
  App->>S: finish transaction
  S->>M: refund / revoke notification
  M->>M: claw back coins if unspent, else debit to negative and restrict, flag account
```

| Case | Rule |
| --- | --- |
| Coins already spent when refund arrives | Balance may go negative; gifting and cash-out blocked until zero; repeated refunds raise a fraud flag (fraud.md IAP refund abuse) |
| Gifts already received by creators from refunded coins | Creator earned coins from refunded purchases are **not** clawed back by default; track `refunded_source_coins` per sender and hold payouts on high-refund senders; policy decision for owner |
| Unfinished or pending purchase | Verify on app start and via store notifications; mint is idempotent on transaction id |
| Never trust the client | No mint without server verification |

### 5.2 Gift charge and battle settlement (go-live to go-money, internal gRPC)

Contract EXISTING (`live_money.proto`), implementation PROPOSED. Phoenix only fans out events; it never decides money.

```mermaid
sequenceDiagram
  autonumber
  participant V as Viewer app
  participant GW as Gateway
  participant GL as go-live
  participant M as go-money
  participant PX as Phoenix realtime
  V->>GW: POST /lives/:id/gifts, Idempotency-Key
  GW->>GL: forward
  GL->>GL: live active? target on stage? battle active?
  GL->>M: ChargeGiftAndCreditCreator (internal gRPC)
  M->>M: one tx: lock sender, debit coins, split by bps (floor to creator), credit creator or battle holding, gift_transaction, journal, outbox
  M-->>GL: GiftTransaction, balance, replayed flag
  GL-->>V: receipt
  M->>PX: gift.sent via outbox, SNS
  PX-->>V: fan-out to live topic
  Note over GL,M: battle end
  GL->>M: SettleBattle (rule, winner, participants)
  M->>M: keep-own or winner-takes-all transfers, one journal
  M-->>GL: BattleSettlement
```

Errors per proto: `INSUFFICIENT_COINS`, `CANNOT_GIFT_SELF`, `BATTLE_ALREADY_SETTLED_DIFFERENTLY` (FAILED_PRECONDITION), `IDEMPOTENCY_KEY_REUSED` (ALREADY_EXISTS). Status `HELD_FOR_REVIEW` exists in the proto: the deterministic policy engine in go-money may hold a gift or settlement; Python only supplies an advisory score (fraud.md). Single Postgres transaction means no cross-service money saga.

### 5.3 Creator share after store fee

| Step | Account movement |
| --- | --- |
| Coin pack bought in app, price P | Cash/store receivable +P, store fee expense -fee, revenue (deferred coins liability) +(P - fee), coins minted to buyer |
| Gift of N coins | Buyer coins -N, creator earned coins +floor(N x share bps), platform coins +remainder |
| Creator cash-out | Approved creators convert only creator-earned coins at the configured currency rate; the default NGN minimum is ₦20,000. Below-minimum conversion leaves earned coins untouched. This is not a biweekly period policy: cadence, timezone/cutoff, and any forfeiture remain disabled pending explicit product/legal approval. The payout run moves platform → creator wallet account (a Bachs transfer), after which the creator withdraws. Needs the Bachs platform balance funded first (IAP money arrives in Nantty's bank, not Bachs) |

Coin purchases (web via Bachs, app via the stores) and gifts are Nantty revenue in Nantty's own account, so only the creator share is owed to anyone. The rate must keep payout cost below net revenue after the **worst-channel** store fee. This is a finance decision; flag it before pricing UI is built.

## 6. Payout flow

```mermaid
sequenceDiagram
  autonumber
  participant U as Seller or creator
  participant M as go-money
  participant R as Risk and policy
  participant AD as Admin review
  participant P as Bachs
  U->>M: POST /withdrawals, Idempotency-Key, step-up re-auth (escrow releases after the 24h lock, creator earnings)
  M->>M: owner or finance role, verified recipient, available balance lock
  M->>R: score payout (timeout 50 ms, default by rules)
  R-->>M: allow / review / hold
  alt review or hold
    M->>AD: queue item
    AD-->>M: approve or reject
  end
  M->>M: ledger available to payout requested
  Note over M,P: worker, one attempt per withdrawal
  M->>P: POST /v1/transfers (X-Account-Id = user account, destination self, amount + fee, leg collect)
  M->>P: POST /v1/payouts (destination, amount, Idempotency-Key = wd-uuid)
  P-->>M: payout.* webhook or 15-minute sweep, confirmed by GET /v1/payouts/{id}
  M->>M: success: journal to paid out. failed (after the GET): back to available. Timeouts and unknown replies stay pending
```

| Rule | Value |
| --- | --- |
| Who can request | Owner and finance roles only; step-up auth; a new bank account triggers a cooling-off hold (hours configurable) |
| Limits | Daily and per-request limits in config tables, higher after KYC tier |
| Concurrency | Row lock plus version; concurrent withdrawals cannot overdraw (plan acceptance test) |
| Control | Only go-money holds the Bachs secret key; NAT IPs allowlisted when the key uses IP allowlisting; `requires_approval` waits for a human, never auto-approved |
| Settlement | Escrow release is a ledger transition, then `locked24h`, then `available`, then a withdrawal collected from the seller's wallet account and paid out |
| Fee | Quoted per withdrawal from the documented Bachs payout fee schedule and shown before confirming |
| Debt | Open seller debt is netted from payouts and turns direct mode off |
| Audit | Every release, refund, payout and ledger adjustment written to the audit log |

## 7. Settlement timeline and escrow release

See `marketplace.md` section 6 for the escrow state machine. Money rule: only go-money moves escrow; go-commerce requests transitions through events or an internal call and never writes ledger tables (read-only grants only). Escrow funds stay in the buyer's wallet account, locked by the ledger; the `escrow` rows decide when the release transfer may be sent.

## 8. Recommendations (checked 2026-10-21; resolved rows are kept for history)

| # | Problem | Current | Why it matters | Recommendation | Complexity | Risk | Priority |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | App-store rule not reflected in the model | `CoinPack` in the monolith has per-currency price, no channel | Selling coins via an external web checkout inside the iOS or Android app risks rejection or removal, and store fees make a single price lose money | Add `channel` to `CoinPack` and a separate IAP product catalogue before building the mobile coin store; remove any in-app web-checkout coin path | M | High if skipped | P0, blocks store approval and margin |
| 2 | Webhook verification and durable idempotency | **Done.** go-money verifies raw-body signatures, stores `payment_event` uniquely and keeps Postgres idempotency records; integration tests cover replay and amount mismatch | Replay or forged webhook credits money | Keep the fail-closed tests green; no new build needed | M | High | Done (2026-10) |
| 3 | IAP verification and store notifications | **Done.** Apple App Store, signed-data and Google Play adapters (including subscription revoke/RTDN) exist in go-money | Refund abuse and unverified mints | Keep store credentials current and test sandbox notifications before each release | L | High | Done (2026-10) |
| 4 | Payout economics undefined | Rate and minimum are config only | Creator payouts could exceed net revenue after store fees | Finance signs off coin-to-fiat rate and store-fee accounting before launch | S | High | P1, pricing launch gate |
| 5 | Single provider (Bachs) | One provider, capability interfaces | A Bachs outage stops checkout and payouts | Keep the capability interfaces free of provider-specific fields so another provider can be added later; outage mode hides the pay button and keeps browse and cart | M | Medium | P2, MVP optional, Near term |
| 6 | Reconciliation | Daily Bachs reconciliation in code (cases, wallet freezes, alerts) | The ledger can silently diverge from wallet account balances and the platform balance | Keep the daily per-account and platform recon plus the trial-balance check in CI e2e | M | Medium | P1, money integrity, MVP |
| 8 | Control of funds and licensing | Owner rule: Nantty holds no customer money. Escrow is locked in the buyer's own Bachs connected account | Connected-account fund ownership must be confirmed; a regulator could still treat Nantty as controlling buyer funds | Bachs's written answers and a Nigerian fintech lawyer's review before launch | S | High | P0, launch gate |
| 9 | Prepaid ad credit and unspent coins | Not modelled | Stored value held by Nantty | Postpaid or threshold ads billing; lawyer review of coin terms | S | Medium | P1 |
| 7 | Ledger at scale | Single Aurora | Hot ledger rows (platform account) serialize writes | MVP: split platform accounts per shard key (per day or per creator bucket); Scale stage: only consider partitioning ledger entries when write p95 exceeds a defined budget. No sharding trigger is met today | M | Low | P3, Scale stage |

The money-module task list and launch gates are in `docs/integrations/bachsMigration.md`.

Store policy items are time-sensitive; schedule a pre-launch policy re-read as an explicit launch checklist item.
