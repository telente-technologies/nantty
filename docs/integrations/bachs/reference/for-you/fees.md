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

> A complete breakdown of every fee on Bachs processing, withdrawals, conversions, and more.

Bachs charges only for what you use. There are no setup fees, no monthly costs, and no hidden charges. Every fee is shown upfront in your dashboard before you confirm any action.

***

## Processing fees

Processing fees are deducted from each payment at the time of collection in the currency they pay in. The rate depends on the payment method your customer uses.

### NGN payments

| Method | Fee | Notes |
| - | - | - |
| Checkout bank transfer | 1.5% capped at NGN 2,000 | Bank transfers started from a checkout |
| Virtual account deposit | 1% capped at NGN 300 | Deposits into a fixed NGN virtual account |
| Local Cards | 2% | Nigerian-issued Visa and Mastercard |

### Global payments

| Method | Fee | Notes |
| - | - | - |
| Cards | 5% + \$0.40 | Visa, Mastercard, and major digital wallets issued in the US |
| International Cards | +1.5% on top of the base rate | Charged when the card was issued outside the US |
| 3D Secure | \$0.03 per payment | Charged when a card payment uses 3D Secure |

Your USD balance can fund supported stablecoin payouts or payouts to your own bank accounts and mobile money wallets in supported currencies. See [Payout currencies and methods](https://docs.bachs.io/guides/payouts/global-payouts.md).

### International cards

A card issued outside the US costs more to process, and you pay that extra amount. It is 1.5% of the payment, charged on top of the base card rate.

You pay this fee even when your customer pays the processing fee. Choosing who pays the processing fee applies to that fee only.

The amount is taken out of the payment, together with the processing fee, and you see it in the fee breakdown on that payment.

### 3D Secure

A card payment that uses [3D Secure](https://docs.bachs.io/guides/disputes/3d-secure.md) costs \$0.03. This is the check where the buyer confirms the payment with their bank.

You pay this fee even when your customer pays the processing fee. It is taken out of the payment and shown in the fee breakdown on that payment.

### Mobile money

| Method | Fee | Notes |
| - | - | - |
| M-Pesa, MTN MoMo, Airtel Money, and others | 3.5% | Ghana (GHS) and Kenya (KES) |
| MTN MoMo, Airtel Money, and others | 4.5% | Rwanda (RWF) |

Mobile money is supported across major African markets and all your payments get converted to your preferred settlement currency without any extra hidden charges.

### Crypto

| Method | Fee | Notes |
| - | - | - |
| USDT / USDC | 1.5% | Supported EVM-compatible networks |

Crypto payments settle to your USD balance. From there you can withdraw to a supported stablecoin wallet or fund a fiat withdrawal to your own account in a supported currency.

***

## Withdrawal fees

Move funds from your Bachs balance to your own bank account, mobile money wallet or supported stablecoin wallet. You can initiate a payout manually or configure [automatic payouts](https://docs.bachs.io/guides/payouts/payout-schedules.md) for eligible settled customer collections.

The fee depends on the **currency you withdraw from** and the payout method.

> [!NOTE]
>
> Before confirming a payout, review the conversion rate, the amount your destination receives and the total debit including the fee. Account-specific fees can differ from the default rates below. See [Payout currencies and methods](https://docs.bachs.io/guides/payouts/global-payouts.md).

### Bank transfer

| Withdraw from | Fee |
| - | - |
| NGN | NGN 50 flat |
| USD | 1%, minimum \$1.00, capped at \$15.00 |
| USDT | 1%, minimum 1 USDT |
| Any other currency | 0.3% |

USD balances can be settled directly to your NGN account. The fee for this is 1% capped at \$15.00.

### Mobile money

| Withdraw from | Fee |
| - | - |
| USD | 1%, minimum \$1.00 |
| USDT | 1%, minimum 1 USDT |
| Any other currency | 0.3% |

### Crypto

| Withdraw from | Fee |
| - | - |
| USDT / USDC | 1%, minimum 1 |
| Any other asset | 1%, minimum 1 |

### How the fee is applied

The fee is charged in the currency you withdraw **from**, and it is added **on top** of the amount you withdraw. The amount you ask for is the amount that arrives, and your balance is debited that amount plus the fee.

**1. Fee is calculated**

Either a flat amount or a percentage, priced from the amount that leaves your balance.

**2. Minimum and cap are applied**

If the calculated fee falls below the minimum for that currency, the minimum is charged instead. If it rises above the cap, the cap is charged instead.

**3. Amount is sent, fee is added to the debit**

The full amount you asked for is converted at the current rate and sent to your destination. Your balance gives up that amount plus the fee.

**Example: NGN 500,000 to a Nigerian bank account**
A flat NGN 50 fee applies. NGN 500,000 arrives and NGN 500,050 leaves your balance.

**Example: \$80 USD withdrawn as USDT**
1% of \$80 is \$0.80, which is below the \$1.00 minimum, so \$1.00 is charged. \$80.00 is converted and sent, and \$81.00 leaves your balance.

**Example: \$10,000 USD withdrawn to a bank account**
1% of \$10,000 would be \$100, but if you choose to settle this to your Nigerian bank account, a cap of \$15.00 is applied. \$10,000 is converted and sent, and \$10,015 leaves your balance.

A withdrawal your balance cannot cover, once the fee is added, is rejected before it is submitted.

> [!NOTE]
>
> If you create a payout through the API, this is why `amount` and `total_debited` differ. Reconcile against `total_debited`. See [Create a payout](https://docs.bachs.io/guides/payouts/payout-using-api.md).

***

## When your funds become available

Money you collect is not always available to pay out the moment a payment succeeds. It first settles, which takes from no time for NGN to two days for USD, depending on the currency you collected in. [Understand your balance](https://docs.bachs.io/guides/payouts/balances.md#when-money-becomes-available) has the full timetable.

Once funds are available, they stay in your Bachs balance until you pay them out, yourself or with [automatic payouts](https://docs.bachs.io/guides/payouts/payout-schedules.md).

***

## Currency conversion

Convert between balances only when you need to. Bachs absorbs FX risk so you get a clean, predictable rate.

| Conversion | Fee |
| - | - |
| USD → NGN | Competitive FX rate, no hidden markup |

You are never forced to convert. You can hold a USD balance and withdraw as USDT or NGN on demand at the current rate.

***

## Refunds & disputes

| Event | Fee |
| - | - |
| Refund | No Bachs fee |
| Early dispute warning | \$29.00 per payment |
| Dispute / Chargeback | \$15.00 per dispute |

Bachs does not charge a fee to issue a refund. Where the underlying payment provider charges a reversal cost, that amount is passed through unchanged and shown on the refund record.

An early dispute warning is sent by the card network before a customer files a chargeback. It gives you a chance to sort the problem out with the customer first. The fee is charged once per payment, even if that payment gets more than one warning.

Dispute fees apply when a customer initiates a chargeback through their card network. If a warned payment goes on to become a full dispute, you pay both fees. Keeping dispute rates low protects your account standing.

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

There is no upfront cost to enable recovery. The 5% fee only applies to revenue that Bachs successfully recovers if nothing is recovered, you pay nothing.

***

## Fraud & security

Fraud protection is built into every charge on Bachs. There is no percentage fee added for fraud screening. Pricing is transparent and event-based you will never see a line item you did not expect.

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