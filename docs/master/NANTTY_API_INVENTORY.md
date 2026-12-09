# Nantty API inventory — focused current contracts

This is a maintained inventory for the coin pricing and creator ad revenue policy routes touched in the current implementation sessions. It is not a complete ecosystem API catalog.

| Method and route | Owner | Auth / authorization | Request and response | Status / evidence |
|---|---|---|---|---|
| `GET /api/v1/coins/packages` | Go Wallet | Public catalog; country signal uses configured trusted-proxy/profile/storefront resolution. `X-Client-Region` is only a hint. | Optional channel/storefront headers; returns `{ data, nextCursor }`, each package contains authoritative display `{amountMinor,currency}`, coin count, and channel. | Country override now wins only for matching resolved country/currency; currency and USD fallbacks are preserved. Focused Wallet integration verifies listing and checkout price selection. Native store localized amounts remain store-SDK authoritative. |
| `POST /api/v1/coins/purchases` | Go Wallet + Payments | Authenticated adult account; idempotency key required. App clients are directed to the store-IAP receipt flow. | `{packageId, returnTo?}`; response includes the persisted purchase amount/currency and web checkout authorization URL or store product reference. | Web server re-resolves trusted charge country, selects price and persists it in payment intent/purchase before provider checkout. Payment settlement remains server-authoritative. |
| `GET /api/v1/coins/iap/account-token` | Go Wallet | Authenticated account; token is scoped to current user and store. | Optional `platform`; returns stable opaque per-user/store account token. | Added for Apple `appAccountToken` and Google obfuscated account identifiers; stable token persistence is covered by Wallet PostgreSQL integration tests. |
| `POST /api/v1/coins/iap/receipts` | Go Wallet + Payments | Authenticated adult account; idempotency key required. Apple/Google verifier authoritatively validates receipt/transaction and product before ledger credit. The provider-verified account token must match the caller's stored token. | `{platform, productId, receipt, transactionId}`; returns verified status, credited coin count, balance and purchase receipt. | Mobile obtains the user-visible price from StoreKit/Play Billing and invokes this route after a completed purchase. The native client finishes the consumable only after a server `succeeded` result. Account binding and a retry path for unfinished transactions are implemented in PR #83; fresh-head CI and live store/device verification remain pending. |
| `GET /api/v1/admin/coins/price-table` | Go Wallet | Staff with monetization read/manage permission. | Returns channel-specific package rows with base `prices` and optional `countryPrices`. | Country overrides round-trip through the existing JSON price field; no migration. |
| `PUT /api/v1/admin/coins/price-table/{packageId}` | Go Wallet | Staff with monetization manage permission and single-use step-up; production fails closed if audit logging is unavailable. | Updates package channels, amount, currency prices, country overrides, active state, and requires reason for audit. | Country code must map to supported Nantty pricing region and its currency; amount must be positive. |

## Country override representation

Admin's `countryPrices` maps an ISO country code to `{currency, amountMinor}`. The current supported region map covers NGN, GHS, KES, ZAR, GBP, EUR for supported eurozone countries, and USD for the US. Backend storage encodes an override as an internal `@CC:CUR` key alongside legacy currency keys in the existing `coin_packages.prices` JSON. Existing rows therefore require no schema migration. Unknown countries retain the prior currency/USD fallback; they are not advertised as separately priced until added to the supported region policy.

For iOS and Android, this backend price book configures channel-specific offers and product mapping only. It is not the final localized store price; the client must display StoreKit/Play Billing's product price and the server must verify the receipt/transaction before granting coins.

## Creator ad revenue policy

| Method and route | Owner | Authorization | Response fields added | Status |
|---|---|---|---|---|
| `GET /api/v1/creators/revenue-rules` | Go Creators / Creator Money | Authenticated Nantty user; policy is read-only | `adRevenuePolicy.baseShareBasisPoints`; `adRevenuePolicy.rules[]` (`contentType`, `multiplierBasisPoints`, `effectiveShareBasisPoints`); `adRevenuePolicy.calculationNote` | Implemented; Go API integration and Creator Studio contract tests pass locally; deployed contract/runtime unverified |

`contentType` currently supports `original` and `ai_generated`. Active Admin `monetization.policy` rows override defaults; absent, malformed, out-of-range, or inactive values use Ads runtime defaults. Multipliers are accepted only in the Admin-supported 0–30000 basis-point range. Effective share is `min(baseShareBps * multiplierBps / 10000, 10000)` using integer arithmetic, matching Ads settlement behavior. Effective share applies to eligible delivered and settled revenue, not a guaranteed amount per view.

The response is informational and contains no permission to change settings or initiate payouts. Current policy audit history remains owned by Admin platform settings; per-impression applied rates remain the immutable historical inputs for settlement.
