> ## Documentation Index
> Fetch the complete documentation index at: https://docs.bachs.io/llms.txt
> Use this file to discover all available pages before exploring further.

> ## Agent Instructions
> Money is always a decimal string at the currency's precision (for example "29.00"), paired with an ISO 4217 currency field. Never use minor units.
> Build against the sandbox first: base URL https://sandbox-api.bachs.io with sk_sandbox_ keys. Production is https://api.bachs.io with sk_live_ keys; going live is a key swap.
> Treat webhooks (for example collection.succeeded) as the source of truth for fulfilment, never client-side events or redirects.
> Subscriptions are created by completing a checkout for a recurring product. There is no direct create-subscription endpoint.
> IDs carry resource prefixes (cust_, prod_, sub_, chk_, inv_, ref_) and timestamps are ISO 8601 UTC.

# Fees: what Bachs charges and what you keep

> Two fees can leave a sale on Connect: Bachs's processing fee and your platform's fee. Who pays each depends on who the customer paid.

Two fees can come out of a sale: **our processing fee**, for taking the payment, and **your platform fee**, which is how you earn. They are separate amounts for separate reasons.

*Diagram: A customer pays a Shopwise store 20,000 naira by naira card. The Bachs fee is 400 naira, Shopwise's fee is 600 naira, and the store keeps 19,000 naira.*

***

## Why there are two

Our fee pays for taking the payment. It depends on how the customer paid: 1.5% for a naira bank transfer at checkout, 2% for a Nigerian card, and so on. Rates can also be set per account, so read the fee on each payment instead of working it out. See [Fees](https://docs.bachs.io/for-you/fees.md).

Your fee is yours to set. You choose it for each sale, as an amount, and Bachs moves it to you. It never changes what we charge.

***

## Who pays each fee

It follows who the customer paid.

**The customer pays you** (Ojà, destination charges). The sale is yours, so Bachs bills your platform. It comes out of your commission first. On a ₦10,000 sale where the trader gets ₦9,000, our ₦150 comes out of Ojà's ₦1,000, and Ojà keeps ₦850. On the checkout, Ojà states either its commission or the trader's share, and the other is the rest.

**The customer pays your user, and Bachs manages their risk** (Shopwise). Bachs bills your user: the sale is the store's, so our fee comes out of the store's payment. A customer pays a store ₦20,000 by card. Our fee is ₦400, Shopwise's fee is ₦600, and the store keeps ₦19,000.

**The customer pays your user, and you manage their risk** (Ledger). Bachs bills your platform: you pay our fee from your own balance, so your user keeps more of each sale. A caterer on Ledger is paid ₦50,000 by bank transfer. Ledger takes a ₦1,000 fee and pays our ₦750, so the caterer keeps ₦49,000 and Ledger nets ₦250. If your balance cannot pay our fee when the payment settles, it comes out of the payment instead.

**Why we bill you when you manage your user's risk:** you control their money, so you are the one we bill. Where Bachs manages their risk, they run their own business and pay their own fees.

***

## What changes it

* **The customer can pay our fee.** A user, or a single checkout, can add our fee on top of the price. Then neither you nor your user pays it.
* **Refunds return neither fee.** The customer gets back what they paid. Your fee and ours stay where they are, so on a refund the party who was paid gives back more than they kept.
* **When your fee arrives.** On your user's sale, your fee reaches your balance when their payment settles, never sooner.
* **Paying out costs a fee too.** Sending money to a bank has its own fee, taken from the balance that pays out. See [Payouts](https://docs.bachs.io/connect/payouts.md).

***

## In the API

* `platform_fee` on a checkout sets your fee, as an amount. Read what you earned at `GET /v1/platform_fees`.
* `responsibilities.fees.collector` on the account says who pays our fee on its sales: `bachs` takes it from the sale, `platform` takes it from your balance.
* `fee_paid_by` on a payment says who paid our fee in the end.

Every field, the limits on `platform_fee` and how amounts are rounded are on [Money fields](https://docs.bachs.io/connect/reference/money.md#fees).


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.