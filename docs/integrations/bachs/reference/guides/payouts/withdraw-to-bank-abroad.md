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

# Create a payout

> Create and track a payout from the dashboard or through the API.

Send money from your Bachs balance to your own bank account or wallet, from the dashboard or through the API. Pick the tab for the way you want to work.

Either way, the account must meet the [payout requirements](https://docs.bachs.io/guides/payouts/how-payouts-work.md#before-you-start), the destination must belong to you, and the available balance must cover the payout and its fee. International bank and mobile money routes are paid from your USD balance.

> [tab] Dashboard
>
> The dashboard labels the payout action **Withdraw**, and these steps use the names you will see on screen. You need no API key and no separate quote: the form gets the quote for you. Check that you are in the account and environment you mean to use, because sandbox payouts are simulated.
>
> ## 1. Open the payout form
>
> Open **Balances**, choose the balance to pay out from and click **Withdraw**. Pick the **Currency Balance**, enter the amount and click **Continue**.
>
> Pay a Nigerian bank in NGN from your available NGN balance. International bank and mobile money routes are paid from your available USD balance. Pending funds can't be paid out until they are available.
>
> *Image: The first step of Withdraw funds: withdraw to bank from the USD balance, an amount of 10 dollars, the available balance and a Withdraw max link, and Continue.*
>
> ## 2. Choose or add a destination
>
> On **Select destination**, pick one of your saved destinations that is ready to use, then click **Continue**.
>
> Each one shows its type and currency. Save a destination once and you can choose it again for every payout after.
>
> *Image: The Select destination step of Withdraw funds, with the Payout Destination list open on two saved NGN bank accounts.*
>
> No destination yet? Select **Add payout destination**, or **Add new destination** to add one alongside those you have. Choose the type the route offers (bank account, mobile money or crypto wallet) and fill in the details: the country for a bank or mobile money wallet, or the asset and network for a crypto wallet. [Payout currencies and methods](https://docs.bachs.io/guides/payouts/global-payouts.md#prepare-your-destination-details) lists what each one needs.
>
> *Image: The Add payout destination panel: destination type, name, bank country, bank and account number, with Cancel and Add destination.*
>
> Bank accounts, mobile money wallets and crypto wallets are approved the moment you save them. You can also add, edit and set a default destination in **Settings → Payout destinations and currencies**.
>
> *Image: The Payout destinations card in settings: two saved NGN bank accounts, both approved, one the default, with Set as default, Edit and Delete.*
>
> ## 3. Review and confirm
>
> **Confirm withdrawal** shows what will happen before any money moves:
>
> * **To receive** is what your bank account or wallet gets.
> * **Withdrawal fee** or **Conversion fee** is the fee for the route.
> * **Total debited** is what leaves your balance, fee included.
> * **Exchange rate** appears when the currencies differ.
>
> *Image: The Confirm withdrawal step: 10 dollars to the Lagos operations account, the exchange rate, a 1 dollar conversion fee, the naira to receive and 11 dollars debited.*
>
> Check the figures, then click **Confirm withdrawal**. If the form offers **Retry quote**, get a fresh quote and check the new figures before you confirm.
>
> Your first payout can need a one-time account review. That can delay it, but you track it the same way.
>
> ## 4. Track the payout
>
> **Withdrawal started** means the payout has started, not that it has arrived.
>
> Open **Balances → Withdrawals** and select the record to follow its status and timeline until it completes. If the confirmation failed or you can't tell what happened, check the records before you start another payout, and contact [support](mailto:support@bachs.io) if you still can't tell.
>
> *Image: Withdrawal started: 10 dollars being processed with an estimated payout in naira, and the withdrawal's record moving from Requested and In review to In transit.*

> [tab] API
>
> Your key needs `payouts:write` to create destinations and payouts, and `payouts:read` to retrieve them. These examples use illustrative sandbox values. Replace the API key, account details and returned IDs with your own values. Sandbox does not move real money.
>
> The API flow is the same for every supported destination: save it, check usability, create the payout and track the result. Get a quote first if the source and destination currencies differ.
>
> ## 1. Save your destination
>
> Choose a destination type and currency from [Payout currencies and methods](https://docs.bachs.io/guides/payouts/global-payouts.md). Use the fields required for that destination. The examples below show bank accounts; wallet destinations use the same endpoint with their own type and fields.
>
> For a local bank, get its `bank_code` from [List Banks](https://docs.bachs.io/api-reference/reference/list-banks.md), using the destination country. For example, use `country=NG` for Nigeria.
>
> ```bash NGN bank theme={"dark"}
> curl -X POST https://sandbox-api.bachs.io/v1/payouts/destinations \
>   -H 'Authorization: Bearer sk_sandbox_example' \
>   -H 'Content-Type: application/json' \
>   -d '{
>     "type": "bank_account",
>     "currency": "NGN",
>     "bank_code": "058",
>     "account_number": "0123456789"
>   }'
> ```
>
> ```bash USD bank using ACH theme={"dark"}
> curl -X POST https://sandbox-api.bachs.io/v1/payouts/destinations \
>   -H 'Authorization: Bearer sk_sandbox_example' \
>   -H 'Content-Type: application/json' \
>   -d '{
>     "type": "bank_account",
>     "currency": "USD",
>     "name": "US operating account",
>     "scheme": "ach",
>     "account_name": "Example Business LLC",
>     "bank_name": "Bank of America",
>     "routing_number": "026009593",
>     "account_number": "3010001234567",
>     "bank_address": {
>       "line1": "100 North Tryon Street",
>       "city": "Charlotte",
>       "state": "NC",
>       "postal_code": "28255",
>       "country": "US"
>     }
>   }'
> ```
>
> ```bash GBP bank using Faster Payments theme={"dark"}
> curl -X POST https://sandbox-api.bachs.io/v1/payouts/destinations \
>   -H 'Authorization: Bearer sk_sandbox_example' \
>   -H 'Content-Type: application/json' \
>   -d '{
>     "type": "bank_account",
>     "currency": "GBP",
>     "name": "UK operating account",
>     "account_name": "Example Business Ltd",
>     "bank_name": "Barclays",
>     "sort_code": "20-00-00",
>     "account_number": "55779911"
>   }'
> ```
>
> Store the returned destination ID (`pd_...`) and reuse it for future payouts. Check that the account details belong to you. For NGN banks, confirm that the resolved `account_name` matches your account; a separate bank-account resolve request is optional.
>
> For other bank routes and wallet types, see [Payout currencies and methods](https://docs.bachs.io/guides/payouts/global-payouts.md#prepare-your-destination-details) and [Create Destination](https://docs.bachs.io/api-reference/payouts/create-payout-destination.md). USD and CAD banks require a `scheme`. The US `bank_address` describes the bank branch, not your personal address. A EUR `swift_bic` identifies the bank for SEPA; it does not select a SWIFT payout.
>
> ## 2. Check that the destination is usable
>
> Read `is_usable` before sending a payout. If it is `false`, retrieve the destination to see why, from its `status` and `status_reason`:
>
> ```bash theme={"dark"}
> curl https://sandbox-api.bachs.io/v1/payouts/destinations/pd_example \
>   -H 'Authorization: Bearer sk_sandbox_example'
> ```
>
> Replace `pd_example` with the saved ID. Check `status` and any `status_reason`, and proceed when `is_usable` is `true`. Creating a destination does not always make it usable immediately.
>
> ## 3. Create the payout
>
> Choose the request based on the source balance and destination currency.
>
> ### Same currency
>
> Send the destination ID and the amount your destination should receive. The fee is charged on top. Do not request a conversion quote.
>
> `reference` is your own ID for the payout, and must be unique on your account. `narration` is a short note for the recipient's bank statement. Keep it under 15 characters, with the part that matters first, such as an invoice number. We accept up to 100, but many banks show only the first few characters, and some show their own label instead. Without one, bank and mobile money payouts carry `Bachs Payout`.
>
> ```bash NGN to NGN theme={"dark"}
> curl -X POST https://sandbox-api.bachs.io/v1/payouts \
>   -H 'Authorization: Bearer sk_sandbox_example' \
>   -H 'Content-Type: application/json' \
>   -H 'Idempotency-Key: example-ngn-payout-001' \
>   -d '{
>     "destination": "pd_example_ngn",
>     "amount": "9000.00",
>     "reference": "example-ngn-001",
>     "narration": "Invoice 1042"
>   }'
> ```
>
> ```bash USD to USD theme={"dark"}
> curl -X POST https://sandbox-api.bachs.io/v1/payouts \
>   -H 'Authorization: Bearer sk_sandbox_example' \
>   -H 'Content-Type: application/json' \
>   -H 'Idempotency-Key: example-usd-payout-001' \
>   -d '{
>     "destination": "pd_example_usd",
>     "amount": "500.00",
>     "reference": "example-usd-001"
>   }'
> ```
>
> ### Different currencies
>
> International bank and mobile money routes use your available USD balance. An NGN balance cannot fund those routes.
>
> For a supported conversion, request a quote immediately before the payout. This example converts USD to GBP; the quote's `amount` is the source amount before the fee:
>
> ```bash theme={"dark"}
> curl -X POST https://sandbox-api.bachs.io/v1/payouts/quotes \
>   -H 'Authorization: Bearer sk_sandbox_example' \
>   -H 'Content-Type: application/json' \
>   -d '{
>     "from_currency": "USD",
>     "to_currency": "GBP",
>     "amount": "500.00",
>     "payout_method": "BANK_TRANSFER"
>   }'
> ```
>
> Read `from_amount`, `to_amount`, `exchange_rate` and `expires_at`. `to_amount` is what the destination receives. Quotes last 30 seconds. Use the returned `quote_id` to create the payout, leaving `amount` out:
>
> ```bash theme={"dark"}
> curl -X POST https://sandbox-api.bachs.io/v1/payouts \
>   -H 'Authorization: Bearer sk_sandbox_example' \
>   -H 'Content-Type: application/json' \
>   -H 'Idempotency-Key: example-gbp-payout-001' \
>   -d '{
>     "destination": "pd_example_gbp",
>     "quote_id": "pqt_example_usd_gbp",
>     "reference": "example-gbp-001"
>   }'
> ```
>
> Replace the example destination and quote IDs with the returned values. Use the payout method corresponding to your destination when requesting a quote; this bank example uses `BANK_TRANSFER`.
>
> For either request, store the returned payout ID. In the response, `amount` is in the destination currency; `fee` and `total_debited` are in `source_currency`. Reconcile against `total_debited`.
>
> Use one `Idempotency-Key` per intended payout. If a request times out or returns `5xx`, follow [Recover from an uncertain request](https://docs.bachs.io/guides/payouts/how-payouts-work.md#recover-from-an-uncertain-request) before you send it again. An expired quote does not establish that an earlier payout request failed.
>
> ## 4. Track the result
>
> A successful create response means acceptance, not delivery. Listen for [`payout.paid`](https://docs.bachs.io/guides/webhooks/events/payout-paid) and [`payout.failed`](https://docs.bachs.io/guides/webhooks/events/payout-failed), or retrieve the payout:
>
> ```bash theme={"dark"}
> curl https://sandbox-api.bachs.io/v1/payouts/pay_example \
>   -H 'Authorization: Bearer sk_sandbox_example'
> ```
>
> Replace `pay_example` with the returned payout ID. Continue tracking `pending` and `processing`. Record `completed` as completion; for `failed`, inspect `failure_reason` and reconcile the returned funds.
>
> If you did not store the payout ID, find the payout by your own `reference`. The result is a list holding at most one payout, and an empty list when none matches:
>
> ```bash theme={"dark"}
> curl 'https://sandbox-api.bachs.io/v1/payouts?reference=example-ngn-001' \
>   -H 'Authorization: Bearer sk_sandbox_example'
> ```
>
> When a payout to a Nigerian bank account completes, `session_id` holds its NIP session ID. If the recipient says the money has not arrived, give them this ID: their bank uses it to trace the transfer. The [`payout.paid`](https://docs.bachs.io/guides/webhooks/events/payout-paid) event carries the same value.
>
> ## Reuse or change a destination
>
> Reuse its saved ID for another payout, with a new idempotency key. You can save several of your own destinations and choose any usable one.
>
> To switch bank accounts, create another destination. You can also change the routing details on an existing one; it stays usable. See [Update Payout Destination](https://docs.bachs.io/api-reference/payouts/update-payout-destination.md) for renaming a destination or making it the default.
>
> ## Common problems
>
> | Error | What to check |
> | - | - |
> | `BANK_ROUTING_DETAILS_INVALID` | Required bank fields, their formats and the selected scheme. Use `detail` to identify the problem. |
> | `PAYOUT_SOURCE_CURRENCY_UNSUPPORTED` | The source balance must be able to fund the route. International bank and mobile money routes require USD funds. |
> | `PAYOUT_RECIPIENT_INCOMPLETE` | The account's name, contact email and address. `detail` names the one that is missing. |
> | `INTERNATIONAL_PAYOUTS_NOT_ENABLED` | Only for a connected account. Its platform has not turned on [international payouts](https://docs.bachs.io/connect/reference/fields.md#capabilities) for it. |
> | `PAYOUT_CURRENCY_NOT_ENABLED` | Check the supported route and contact support with the error details if it should be available. |
> | `AMOUNT_NOT_ALLOWED_WITH_QUOTE` | Remove `amount` when sending `quote_id`. |
> | `QUOTE_EXPIRED` | After establishing that no earlier payout was created, get a new quote immediately before a new attempt. |
> | `BAD_REQUEST` with `Reference already exists for this organization` | You already used this `reference`. Find that payout with `GET /v1/payouts?reference=...` before sending a new one with a new reference. |
> | `VALIDATION_ERROR` on `reference` or `narration` | A `reference` holds letters, digits, `.`, `-` and `_` only. A `narration` is at most 100 characters, with no line breaks. |
>
> See [Errors](https://docs.bachs.io/errors.md) for the response format.
>
> ## Connected accounts and automatic payouts
>
> For a connected account, use `X-Account-Id` consistently for its own balance, destination and payout. Funding it with a transfer is a separate operation; see [Connected account payouts](https://docs.bachs.io/connect/payouts.md).
>
> [Automatic payouts](https://docs.bachs.io/guides/payouts/payout-schedules.md) apply to eligible settled customer collections. If your integration funds a connected account through transfers, initiate its payouts separately instead of enabling a schedule.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.