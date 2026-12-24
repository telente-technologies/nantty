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

# Payout currencies and methods

> Where you can pay out, by currency, method and mobile money network, and the details each destination needs.

Every currency you can pay out to, the methods each one supports, and the details to have ready for each kind of destination. You can save several destinations of your own and pick one for each payout.

## Supported currencies and methods

| Destination currency | Method |
| - | - |
| NGN | Nigerian bank transfer |
| GHS, KES, TZS, UGX | Bank transfer |
| GBP | Faster Payments |
| EUR | SEPA |
| USD | ACH, Wire or RTP |
| CAD | EFT, Interac to a bank account or Interac to an email address |
| GHS, KES, TZS | Mobile money |
| USDT, USDC | Stablecoin payout on a supported network |

A supported currency does not support every method. For example, KES supports bank transfer and mobile money, while UGX supports bank transfer.

EUR bank destinations cover Austria, Belgium, Cyprus, Germany, Estonia, Spain, Finland, France, Greece, Croatia, Ireland, Italy, Lithuania, Luxembourg, Latvia, Malta, the Netherlands, Portugal, Slovenia and Slovakia.

SWIFT payouts are not currently offered. The BIC required for a SEPA destination identifies the bank; it does not select a SWIFT payout.

For stablecoins, choose the exact asset and network your wallet supports: `USDT_TRC20`, `USDT_BEP20`, `USDT_ERC20`, `USDT_SOL`, `USDC_ERC20`, `USDC_BEP20`, `USDC_SOL` or `USDC_BASE`. See [Supported currencies](https://docs.bachs.io/for-you/supported-currencies.md#withdrawals) for the wider currency reference.

## Mobile money networks

Mobile money payouts reach these networks. A network that is not listed cannot receive a payout in that currency, even if you can collect from it.

| Currency | Country | Networks | Smallest payout | Largest payout |
| - | - | - | - | - |
| GHS | Ghana | MTN, Telecel (formerly Vodafone), AirtelTigo | GHS 5 | GHS 25,000 |
| KES | Kenya | M-Pesa (Safaricom), Airtel, T-Kash (Telkom) | KES 20 | KES 250,000 |
| TZS | Tanzania | Vodacom M-Pesa, Tigo Pesa, Airtel, Halopesa | TZS 1,000 | TZS 5,000,000 |

The smallest and largest amounts apply to one payout, in the currency that arrives.

Mobile money payouts are not available in UGX, RWF, MWK, ZMW, XAF or XOF yet. UGX can pay out to a bank account.

When you save a mobile money destination through the API, send the network name in `mobile_provider` exactly as the network list returns it:

```bash theme={"dark"}
curl 'https://sandbox-api.bachs.io/v1/payouts/mobile-money-providers?country_code=GH' \
  -H 'Authorization: Bearer sk_sandbox_example'
```

```json theme={"dark"}
{
  "country": "GH",
  "providers": [
    { "name": "AIRTEL", "country": "GH" },
    { "name": "MTN", "country": "GH" },
    { "name": "VODAFONE", "country": "GH" }
  ]
}
```

| Country | `mobile_provider` values |
| - | - |
| Ghana (`GH`) | `MTN`, `VODAFONE`, `AIRTEL` |
| Kenya (`KE`) | `SAFARICOM`, `AIRTEL`, `T-KASH` |
| Tanzania (`TZ`) | `Vodacom`, `Tigo`, `Airtel Tanzania`, `Halopesa` |

Send `phone_number` with the country code, for example `233240000000` for Ghana. A network outside this list is accepted when you save the destination, but the payout fails when it is sent.

## Which balance funds the payout?

* Payouts to Nigerian bank accounts in NGN can use your available NGN balance.
* International bank and mobile money routes use your available USD balance. Your NGN balance cannot fund these routes.
* USDT and USDC payouts use your USD balance, or a stablecoin balance if you hold one, one for one: USD 99.00 sends 99 USDT, plus the USD 1.00 fee. An NGN balance cannot fund them.
* For a payout in a different currency from its source balance, get a quote before creating the payout.
* Keep enough available funds for the payout and its fee.

[How payouts work](https://docs.bachs.io/guides/payouts/how-payouts-work.md#amounts-conversion-and-fees) explains what each amount and fee means. The currency a destination receives is separate from the [currencies you can hold as balances](https://docs.bachs.io/for-you/supported-currencies.md#balance-currencies).

## Smallest payout

Each balance has a smallest payout. It is the amount you send, before the fee. The fee is added on top, so your available balance must cover both.

| Paid from | Smallest payout | Fee on the smallest payout | You need available |
| - | - | - | - |
| NGN balance | NGN 100 | NGN 50 | NGN 150 |
| USD balance, any route | \$1.20 | \$1.00 | \$2.20 |

On a USD payout the fee is 1% of what leaves your balance, but never less than $1.00. On a $1.20 payout 1% is about $0.02, so the fee is $1.00, and $1.20 + $1.00 = \$2.20 leaves your balance. A payout below the smallest amount is refused with `AMOUNT_BELOW_MINIMUM`. Mobile money also has each network's own limits, in the [table above](#mobile-money-networks). Every fee is on [Fees](https://docs.bachs.io/for-you/fees.md).

## Prepare your destination details

| Destination | Details to prepare |
| - | - |
| Bank in Nigeria, Ghana, Kenya, Uganda or Tanzania | Supported bank code, account number and account holder information |
| GBP / Faster Payments | Account holder name, bank name, six-digit sort code and account number |
| EUR / SEPA | Account holder name, bank name, IBAN and BIC |
| USD / ACH, Wire or RTP | Selected scheme, account holder name, bank name, nine-digit routing number, account number and US bank address |
| CAD / EFT or Interac to a bank account | Selected scheme, account holder name, bank name, three-digit institution number, five-digit transit number and account number |
| CAD / Interac to an email address | Selected scheme, account holder name and your Interac email |
| Mobile money in GHS, KES or TZS | Supported provider and your wallet phone number |
| Stablecoin wallet | Wallet address and the exact supported asset/network combination |

Use [List Banks](https://docs.bachs.io/api-reference/reference/list-banks.md) for supported local bank codes. The US bank address is the bank branch's address, not your personal address; prepare its street address, city, state, postal code and country.

On the dashboard, choose the destination type and follow the country or asset/network fields shown in the form. You can save a destination during the payout flow or in **Settings → Payout destinations and currencies**.

Through the API, send `type` explicitly to distinguish a bank account, mobile money wallet or crypto wallet. Select `scheme` for USD and CAD bank destinations. The [destination object](https://docs.bachs.io/api-reference/payout-destinations/object.md) describes the API fields.

## Check the destination before paying out

Payouts are available to all users, subject to account requirements and destination approval. Complete the account's required identity information and checks, then confirm its destination is approved and usable in the dashboard or read `is_usable` through the API.

`GET /v1/currencies/payout-supported` lists configured payout currencies. It does not establish that every method or destination is usable for your account. If a supported route returns `PAYOUT_CURRENCY_NOT_ENABLED`, contact [support](mailto:support@bachs.io) with the error details.

For connected accounts, the inline onboarding `payout_destination` field does not accept banks that require international routing schemes. Register GBP, EUR, USD and CAD bank destinations through `POST /v1/payouts/destinations`, acting for the account with `X-Account-Id`, and complete its other [onboarding requirements](https://docs.bachs.io/connect/requirements.md).

## Create a payout

Follow [Create a payout](https://docs.bachs.io/guides/payouts/payout-using-api.md) using the Dashboard or API instructions to save a destination, send a same-currency or converted payout, and track the result.

For what happens after you create it, and how to recover from a request that timed out, see [How payouts work](https://docs.bachs.io/guides/payouts/how-payouts-work.md).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.