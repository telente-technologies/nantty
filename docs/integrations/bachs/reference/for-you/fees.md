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

# Fees

> Every fee on Bachs, with what you keep: processing, withdrawals, refunds and disputes.

There are no setup fees and no monthly costs. Before you confirm a payout, you see its fee, and every payment shows the fee it was charged.

The rates below are the standard rates. If we agreed a different rate with you, each payment shows the fee you were actually charged.

| What you do | What it costs |
| - | - |
| Collect a payment | A processing fee, taken from each payment when it succeeds. It depends on how the customer pays: see [Processing fees](#processing-fees). |
| Move money between your platform and a connected account | Nothing. A [transfer](https://docs.bachs.io/connect/transfers.md) has no fee. |
| Pay out to your bank, mobile money or crypto wallet | NGN 50 from an NGN balance. 1% of what leaves a USD balance, at least USD 1.00, and at most USD 15.00 to a bank. See [Withdrawal fees](#withdrawal-fees). |
| Refund a payment | No Bachs fee. A crypto refund can carry the network fee for sending it back. |
| Receive a dispute | USD 15.00 a dispute, and USD 29.00 for an early dispute warning. Details are under Refunds and disputes below. |

***

## Processing fees

We take our fee from each payment when it succeeds, in the currency the customer paid in. The rate depends on how the customer paid.

### NGN payments

| How the customer pays | Our fee | Example payment | Fee | You keep |
| - | - | - | - | - |
| Bank transfer at checkout | 1.5%, never more than NGN 2,000 | NGN 100,000 | NGN 1,500 | NGN 98,500 |
| | | NGN 500,000 | NGN 2,000 (1.5% would be NGN 7,500) | NGN 498,000 |
| Pay with OPay | 1.5%, never more than NGN 2,000 | NGN 20,000 | NGN 300 | NGN 19,700 |
| Virtual account deposit | 1%, never more than NGN 300 | NGN 20,000 | NGN 200 | NGN 19,800 |
| | | NGN 250,000 | NGN 300 (1% would be NGN 2,500) | NGN 249,700 |
| Nigerian card (Visa, Mastercard) | 2%, never more than NGN 2,000 | NGN 50,000 | NGN 1,000 | NGN 49,000 |
| | | NGN 300,000 | NGN 2,000 (2% would be NGN 6,000) | NGN 298,000 |

**How the cap works.** The fee is a percentage of the payment until it reaches the cap. After that, the fee stays at the cap. It is never the cap plus the percentage.

* **Bank transfer and OPay:** a payment up to NGN 133,333.33 pays 1.5%. Any payment above that pays NGN 2,000.
* **Nigerian card:** a payment up to NGN 100,000 pays 2%. Any payment above that pays NGN 2,000.
* **Virtual account deposit:** a deposit up to NGN 30,000 pays 1%. Any deposit above that pays NGN 300.

The cap is per payment. Two payments of NGN 500,000 by bank transfer pay NGN 2,000 each.

### International card payments

A card can pay in USD, GBP, EUR, CAD or AUD. The fee is the same in each: 5% + 0.40, in the currency the customer pays in.

| How the customer pays | Our fee | Example payment | Fee | You keep |
| - | - | - | - | - |
| Card (Visa, Mastercard and major digital wallets) | 5% + \$0.40 | \$100.00 | \$5.40 | \$94.60 |
| | | \$20.00 | \$1.40 | \$18.60 |
| Card paying in GBP | 5% + £0.40 | £100.00 | £5.40 | Credited to you in USD |

Two extra card fees can apply on top:

| When | Extra fee |
| - | - |
| The card was issued outside the US | 1.5% of the payment |
| The payment uses 3D Secure | \$0.03 |

On a card paying in GBP, EUR, CAD or AUD, these two can apply as well, in the customer's currency. You pay them, even when your customer pays the processing fee.

Your USD balance can fund supported stablecoin payouts or payouts to your own bank accounts and mobile money wallets in supported currencies. See [Payout currencies and methods](https://docs.bachs.io/guides/payouts/global-payouts.md).

### Cards issued outside the US

A card issued outside the US costs more to process, and you pay that extra amount. It is 1.5% of the payment, charged on top of the base card rate.

You pay this fee even when your customer pays the processing fee. Choosing who pays the processing fee applies to that fee only.

The amount is taken out of the payment, together with the processing fee, and you see it in the fee breakdown on that payment.

### 3D Secure

A card payment that uses [3D Secure](https://docs.bachs.io/guides/disputes/3d-secure.md) costs \$0.03. This is the check where the buyer confirms the payment with their bank.

Who pays it follows who pays the processing fee. If you pay the processing fee, the \$0.03 is taken from the payment. If your customer pays the processing fee, the \$0.03 is added to what they pay. Either way it is shown in the fee breakdown on that payment.

### Mobile money

| Where the customer pays | Our fee | Example payment | Fee | Left after the fee |
| - | - | - | - | - |
| Ghana (GHS) and Kenya (KES): M-Pesa, MTN MoMo, Airtel Money and others | 3.5% | GHS 1,000 | GHS 35 | GHS 965 |
| Rwanda (RWF): MTN MoMo, Airtel Money and others | 4.5% | RWF 20,000 | RWF 900 | RWF 19,100 |
| Tanzania (TZS), Uganda (UGX), Malawi (MWK), Zambia (ZMW), and the CFA franc countries (XAF, XOF) | 4% | TZS 50,000 | TZS 2,000 | TZS 48,000 |

There is no cap on mobile money fees.

A mobile money payment settles into your settlement currency.

### Crypto

| What the customer pays with | Our fee | Example payment | Fee | Left after the fee |
| - | - | - | - | - |
| USDT, USDC and every other coin we accept, on every network we accept | 1.5% | 100.00 USDT | 1.50 USDT | 98.50 USDT |

The coins and networks are listed in [Supported currencies](https://docs.bachs.io/for-you/supported-currencies.md). Crypto payments settle to your USD balance. From there you can withdraw to a supported stablecoin wallet or fund a fiat withdrawal to your own account in a supported currency.

***

## Withdrawal fees

Move funds from your Bachs balance to your own bank account, mobile money wallet or supported stablecoin wallet. You can initiate a payout manually or configure [automatic payouts](https://docs.bachs.io/guides/payouts/payout-schedules.md) for eligible settled customer collections.

When you create a payout, the fee is added **on top** of the amount you send. The amount you choose is the amount that arrives, and your balance pays that amount plus the fee. The fee depends on the **balance you pay out from** and where the money goes.

A [scheduled payout](https://docs.bachs.io/guides/payouts/payout-schedules.md) works the other way round: it pays out your settled money, so the fee comes out of what it sends. With NGN 9,000 settled, NGN 8,950 reaches your bank and NGN 50 pays the fee.

On a [connected account](https://docs.bachs.io/connect/payouts.md#who-pays-the-payout-fee), the account pays its own payout fee, unless its platform took on its fees when it created the account. Then the platform's balance pays the fee.

> [!NOTE]
>
> Before confirming a payout, review the conversion rate, the amount your destination receives and the total debit including the fee. Account-specific fees can differ from the default rates below. See [Payout currencies and methods](https://docs.bachs.io/guides/payouts/global-payouts.md).

### Bank transfer

| Paid from | Fee | Smallest payout | Example: you send | Fee | Leaves your balance |
| - | - | - | - | - | - |
| NGN balance | NGN 50 per payout | NGN 100 | NGN 200,000 | NGN 50 | NGN 200,050 |
| USD balance | 1% of what leaves your balance, never less than \$1.00 and never more than \$15.00 | \$1.20 | \$50.00 | \$1.00 (1% would be \$0.50) | \$51.00 |
| | | | \$800.00 | \$8.08 | \$808.08 |
| | | | \$5,000.00 | \$15.00 (1% would be \$50.00) | \$5,015.00 |

A USD bank payout costs \$1.00 on any amount up to \$99.00, and \$15.00 on any amount from \$1,485.00. The \$15.00 limit applies to every USD bank payout, whether the bank is in Nigeria or another country.

### Mobile money

| Paid from | Fee | Smallest payout | Example: you send | Fee | Leaves your balance |
| - | - | - | - | - | - |
| USD balance | 1% of what leaves your balance, never less than \$1.00. No upper limit | \$1.20 | \$5,000.00 | \$50.51 | \$5,050.51 |

### Crypto

| Paid from | Fee | Smallest payout | Example: you send | Fee | Leaves your balance |
| - | - | - | - | - | - |
| USD balance | 1% of what leaves your balance, never less than \$1.00 | \$1.20 | \$80.00 | \$1.00 (1% would be \$0.80) | \$81.00 |

If your account holds a stablecoin balance: a USDT payout costs 1% of what leaves your balance, never less than 1 USDT, wherever it goes. A USDC payout to a crypto wallet costs 1%, never less than 1 USDC, and a USDC payout to a bank or mobile money costs 0.3%. The smallest payout is 1.20 of that coin. From a balance in any other currency, a payout to a crypto wallet costs 1%, never less than 1 of that currency, and a payout to a bank or mobile money costs 0.3%.

### How the fee is applied

The fee is charged in the currency you pay out **from**.

**1. Fee is calculated**

Either a flat amount, or a percentage of what leaves your balance: the amount you send plus the fee. So 1% on a USD 800.00 payout is USD 8.08, because USD 808.08 leaves your balance.

**2. Minimum and cap are applied**

If the calculated fee falls below the minimum for that currency, the minimum is charged instead. If it rises above the cap, the cap is charged instead.

**3. Amount is sent, fee is added to the debit**

The full amount you asked for is converted at the current rate and sent to your destination. Your balance gives up that amount plus the fee.

**The smallest payout is measured before the fee.** To send the smallest USD payout, \$1.20, you need \$2.20 available: \$1.20 plus the \$1.00 fee.

**Example: \$10,000 from your USD balance to a bank account.** 1% would be \$100.00. That is above the \$15.00 most a USD bank payout costs, so the fee is \$15.00. \$10,000 is converted if the bank is in another currency and sent, and \$10,015 leaves your balance.

A withdrawal your balance cannot cover, once the fee is added, is rejected before it is submitted.

> [!NOTE]
>
> If you create a payout through the API, this is why `amount` and `total_debited` differ. Reconcile against `total_debited`. See [Create a payout](https://docs.bachs.io/guides/payouts/payout-using-api.md).

***

## When your funds become available

Money you collect is not always available to pay out the moment a payment succeeds. It first settles. NGN payments are available at once. A USD card payment is available 2 days later, or up to 4 days when the second day falls on a Saturday or Sunday, because card dates on a weekend move to Monday. [Understand your balance](https://docs.bachs.io/guides/payouts/balances.md#when-money-becomes-available) has the day for each currency.

Once funds are available, they stay in your Bachs balance until you pay them out, yourself or with [automatic payouts](https://docs.bachs.io/guides/payouts/payout-schedules.md).

***

## Refunds & disputes

| Event | Fee |
| - | - |
| Refund | No Bachs fee |
| Early dispute warning | \$29.00 per payment |
| Dispute / Chargeback | \$15.00 per dispute |

Bachs does not charge a fee to issue a refund. A crypto refund can carry the network fee for sending the crypto back, shown as `refund_fee_amount` on the refund. `fee_bearer` decides whether you or the customer pays it. No other refund carries a fee.

An early dispute warning is sent by the card network before a customer files a chargeback. It gives you a chance to sort the problem out with the customer first. The fee is charged once per payment, even if that payment gets more than one warning.

Dispute fees apply when a customer starts a chargeback through their card network. The fee is charged once, when the dispute is recorded, in the payment's settlement currency at the day's rate with no markup. It is not charged when the customer's bank refunded the customer itself. If a warned payment goes on to become a full dispute, you pay both fees. Keeping dispute rates low protects your account standing.

***

## Billing & revenue tools Coming Soon

These are optional add-ons. You only pay if you use them.

| Feature | Fee |
| - | - |
| Subscriptions & usage billing | +0.5% on billing volume |
| Invoicing | Included |
| Analytics & reporting | Included |

Subscription fees are applied on top of the base processing fee for the underlying payment. Invoicing, analytics, and reporting are available at no extra charge.

### Revenue recovery Coming Soon

Recover failed or abandoned revenue automatically.

| Feature | Fee |
| - | - |
| Abandoned checkout recovery | Free to enable |
| Subscription dunning | Free to enable |
| Successfully recovered revenue | 5% |

There is no upfront cost to enable recovery. The 5% fee only applies to revenue that Bachs successfully recovers. If nothing is recovered, you pay nothing.

***

## Fraud & security

There is no separate fee for fraud screening.

***

## Fee visibility

Every charge in your dashboard shows a full breakdown: the amount collected, the processing fee deducted, and the net amount credited to your balance. Withdrawal records include the amount sent, the fee, and the total debited from your balance.

Your balance activity lists every movement of your available balance, each one named and linked to what caused it. Anything charged on its own rather than out of a payment appears there, such as a [dispute fee](https://docs.bachs.io/guides/disputes/overview.md).

***

> [card] [Pay-ins and Payouts](https://docs.bachs.io/for-you/payins-payouts.md)
>
> How customers pay you and how you receive funds.

> [card] [Supported Currencies](https://docs.bachs.io/for-you/supported-currencies.md)
>
> Full list of collection and withdrawal currencies.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.