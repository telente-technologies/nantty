> ## Documentation Index
> Fetch the complete documentation index at: https://docs.bachs.io/llms.txt
> Use this file to discover all available pages before exploring further.

> ## Agent Instructions
> Money is always a decimal string at the currency's precision (for example "29.00"), paired with an ISO 4217 currency field. Never use minor units.
> Build against the sandbox first: base URL https://sandbox-api.bachs.io with sk_sandbox_ keys. Production is https://api.bachs.io with sk_live_ keys; going live is a key swap.
> Treat webhooks (for example collection.succeeded) as the source of truth for fulfilment, never client-side events or redirects.
> Subscriptions are created by completing a checkout for a recurring product. There is no direct create-subscription endpoint.
> IDs carry resource prefixes (cust_, prod_, sub_, chk_, inv_, ref_) and timestamps are ISO 8601 UTC.

# Connect: take payments for the businesses on your platform, and pay them

> Connect gives each business or person on your platform their own Bachs account, so you can take payments for them and pay them out.

**Connect** opens a Bachs account for each business or person on your platform. You take payments for them, pay them their share, and send their money to their bank.

*Diagram: A customer pays either your platform or your user's connected account. Your platform and the connected account move money between them with transfers. The connected account is paid out to its own bank.*

Each of these accounts is a **connected account**. It has its own balance, and Bachs checks who is behind it, but you open it, you act for it, and it only exists inside your platform. To work with a business that already has its own Bachs account, build a [Bachs app](https://docs.bachs.io/apps/overview.md) instead.

Any registered business can use Connect, with nothing to apply for, and every account can try it in sandbox. See [Become a platform](https://docs.bachs.io/connect/become-a-platform.md).

> [!NOTE]
>
> Moving from the old Connect API? See [Moving to the new Connect](https://docs.bachs.io/connect/migrate/overview.md). The old API stops on 22 December 2026.

***

## Three ways to use it

Two questions choose your setup: who your customer pays, and who is responsible for your users' negative balances. [Choose your Connect setup](https://docs.bachs.io/connect/choose-your-integration.md) asks them one at a time.

> [card] [Marketplace: you take the payment and pay your sellers](https://docs.bachs.io/connect/guides/marketplace.md)
>
> *Diagram: The customer pays you, and you pay your user their share.*
>
> **Ojà**, a marketplace for Lagos traders. The most common setup. Your users only add a bank.

> [card] [Platform: your users take payments, and you manage their risk](https://docs.bachs.io/connect/guides/platform-you-manage-risk.md)
>
> *Diagram: The customer pays your user. You manage your user's risk and are responsible for their negative balances.*
>
> **Ledger**, software that runs payroll. You control your users' money and are responsible for their negative balances.

> [card] [Platform: your users take payments, and Bachs manages their risk](https://docs.bachs.io/connect/guides/platform-bachs-manages-risk.md)
>
> *Diagram: The customer pays your user. Bachs manages your user's risk and is responsible for their negative balances.*
>
> **Shopwise**, a store builder. Bachs checks your users and is responsible for their negative balances.

***

## The ideas behind it

Each idea has one page.

* [**Connected accounts**](https://docs.bachs.io/connect/accounts.md): the account you open for each user, and the people behind it.
* [**Who is responsible for negative balances**](https://docs.bachs.io/connect/responsibilities.md): you or Bachs, fixed when the account is opened.
* [**Capabilities**](https://docs.bachs.io/connect/capabilities.md): what an account can do with money, such as take card payments or be paid out.
* [**Requirements**](https://docs.bachs.io/connect/requirements.md): what your user gives before a capability goes on.
* [**How money moves**](https://docs.bachs.io/connect/money-movement.md): charges bring it in, transfers move it between you and your users, payouts send it to a bank.

**The rule under all of them: we check whoever can move the money.** A user who takes payments from the public is checked in full, because nobody else answers for them. A user who only receives money from you gives only what a bank asks for, because the money is yours and we already know you.

***

## Things to know first

* **An account keeps its setup for life.** We checked it under that setup. A different setup means a new account.
* **Sandbox switches everything on at once.** Live mode runs the real checks. See [Testing Connect](https://docs.bachs.io/connect/testing.md).
* **Money moves only once it has settled.** See [Balances](https://docs.bachs.io/connect/balances.md).
* **Accounts do not nest.** A connected account cannot open accounts of its own, and two accounts cannot pay each other.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.