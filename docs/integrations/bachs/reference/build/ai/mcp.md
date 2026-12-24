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

# Connect Bachs to an AI app

> Connect your Bachs account to Claude, ChatGPT, Cursor or another AI app, ask about your payments, payouts, disputes, compliance and API calls in plain words, and let it make the changes you allow. You can disconnect it at any time.

The Bachs MCP server lets an AI app read your Bachs account, and make changes in it if you allow them. Ask "Which payments failed this week?" or "Why can't I get paid out?", and the app looks up the answer in your account. Ask "Make a ₦25,000 checkout for Ada Obi", and it can do that too.

It works with any AI app that supports remote MCP servers (sometimes called connectors), such as Claude, ChatGPT, Cursor and VS Code.

The app can only change what you tick when you connect it, and nothing is ticked to start with. It can never refund or withdraw money by itself: it can only ask, and you approve each one on Bachs. See [What the app can change](#what-the-app-can-change).

## Connector URLs

| Connector | URL | Sign-in |
| - | - | - |
| Live account | `https://mcp.bachs.io/mcp` | Your Bachs login |
| Bachs docs only | `https://mcp.bachs.io/docs` | None |

The account connector reads your live Bachs account.

The **Developer Portal > Connected apps** tab in the dashboard shows the connector URL, ready to copy.

## Connect an app

**1. Add the connector**

Add the connector URL to your AI app as a custom connector or remote MCP server.

> [tab] Claude
>
> In Claude, open **Settings > Connectors**, choose **Add custom connector**, and paste the URL.

> [tab] Claude Code
>
> ```bash Terminal theme={"dark"}
> claude mcp add --transport http bachs https://mcp.bachs.io/mcp
> ```

> [tab] Cursor
>
> Add the server to `.cursor/mcp.json`:
>
> ```json .cursor/mcp.json theme={"dark"}
> {
>   "mcpServers": {
>     "bachs": { "url": "https://mcp.bachs.io/mcp" }
>   }
> }
> ```

> [tab] VS Code
>
> Add the server to `.vscode/mcp.json`:
>
> ```json .vscode/mcp.json theme={"dark"}
> {
>   "servers": {
>     "bachs": { "type": "http", "url": "https://mcp.bachs.io/mcp" }
>   }
> }
> ```

> [tab] Other apps
>
> Follow your app's instructions for adding a remote MCP server, and use the URL from the table above.

**2. Sign in to Bachs**

The app opens the Bachs login. There is no API key to copy or paste.

**3. Allow access**

The Allow page lists what the app will be able to read, in four groups: payments and customers, money movement, account and compliance, and developer.

Under **It can also make changes, if you tick them**, tick only the changes you want the app to make. Leave them all unticked for an app that only reads. Then choose **Allow**.

**4. Ask a question**

For example: "What's my balance, and what settles tomorrow?"

## What you can ask about

| Area | What the app can read | For example |
| - | - | - |
| Find anything | One search across customers, payments and subscriptions, by name, email, reference or ID | "Find Ada Obi's payment." |
| Payments | Payments filtered by status, customer, currency, amount and date; one payment with its fees, refunds and status history; checkout sessions; payment links | "Which payments failed this week, and why?" |
| Customers and billing | Customers, their saved cards, subscriptions, invoices, products and product groups | "Show my open invoices." |
| Money and payouts | Balances per currency; what settles on which day; balance movements; the payout schedule; payouts and why one failed; payout accounts, fees and currencies; currency conversions; virtual accounts | "Why did my last payout fail?" |
| Disputes and risk | Disputes with their deadlines; dispute alerts; your dispute win rate and amount at risk; refunds; your payment health and the reasons for it | "Do I have disputes due soon?" |
| Account and compliance | Your account, payment methods and capabilities; what is blocking your account and what you still need to submit; onboarding progress | "Why can't I get paid out?" |
| Platforms | Transfers to connected accounts and platform fees | "Show my latest transfers." |
| Developers | Webhook endpoints, every event sent and whether it arrived; your own API calls, with the error for any that failed | "Why did my API call fail this morning?" |
| Bachs docs | Guides and the API reference | "How do I create a checkout session?" |

## What the app can change

Each change is a separate choice on the Allow page. The app gets only the ones you tick.

| Choice on the Allow page | What the app can do | Permission |
| - | - | - |
| Create checkout sessions | Make a payment page for one customer and one payment, and give you its link | `payments:write` |
| Add customers and edit their details | Add a customer, and change their name, phone number, billing address and metadata | `customers:write` |
| Add, edit and archive products | Add a product, change it, take it off sale and put it back | `products:write` |
| Cancel subscriptions | Cancel a subscription now, or at the end of the period it is paid for | `subscriptions:write` |
| Ask to refund payments | Ask for a refund of all or part of a payment. You approve it on Bachs | `refunds:write` |
| Ask to withdraw to your saved payout accounts | Ask for a withdrawal to a payout account you already added. You approve it on Bachs with a code from your authenticator app | `payouts:write` |

The app cannot:

* **Refund or withdraw by itself.** Bachs refuses those requests from an AI app. See [Refunds and withdrawals need your approval](#refunds-and-withdrawals-need-your-approval).
* **Change a customer's email.** Customers sign in to the customer portal with a code sent to their email, so a new email would hand their portal to someone else. Change it in the dashboard.
* **Change a subscription in any other way.** It cannot change a plan, price, seats or trial, or undo a cancellation, because those can charge the customer's saved card with nobody there to agree. Do these in the dashboard.
* **Add a payout account**, create or edit payment links, or change your account settings, compliance details, API keys or webhooks.

The app is told to show you what it is about to do and wait for your yes before each change.

### Refunds and withdrawals need your approval

When you ask the app for a refund or a withdrawal, nothing moves yet. Bachs makes an approval request, and the app gives you a link to it on Bachs.

**1. Open the link**

The link opens the request on the Bachs dashboard. It shows the payment or payout account, the amount and the currency.

**2. Approve or decline it**

Only a team member who can manage refunds can approve a refund, and only one who can manage payouts can approve a withdrawal. A withdrawal also needs a code from your authenticator app.

**3. Bachs makes the refund or withdrawal**

Bachs does it only after you approve. Ask the app whether it went through.

A request nobody approves expires on its own, and nothing happens:

| Request | Expires after | Most an AI app can ask for in 24 hours |
| - | - | - |
| Refund | 30 minutes | 20 |
| Withdrawal | 15 minutes | 5 |

An AI app can ask for at most NGN 5,000,000, USD 5,000, GHS 50,000 or KES 500,000 in one request. It cannot ask in any other currency. For more, or another currency, refund or withdraw in the dashboard.

> [!WARNING]
>
> Only approve a request from a link that opens on the Bachs dashboard, and only one you asked for. If a link does not open on Bachs, do not enter your code. Open the dashboard yourself instead.

## Dashboard links

When an answer is about a specific record, the app can link you to that record in the dashboard, so you can act on it there. Ask for the link, for example "Link me to the dispute I need to respond to first."

These records have a dashboard page:

* Payments
* Customers
* Subscriptions
* Invoices
* Products
* Payment links
* Disputes
* Webhook endpoints
* API request logs

Payouts, refunds and transfers have no page of their own in the dashboard yet, so answers about them come without a link.

The dashboard remembers whether it is in live or sandbox mode, and a link cannot change that. Links point to your live account, so if one shows "not found", switch the dashboard out of sandbox mode and open the link again.

> [!NOTE]
>
> A general question such as "What can you link me to?" doesn't read any records, so the app answers from the docs instead. Ask about a payment, a dispute or another record to get dashboard links.

## What the app sees

* **Reads, plus the changes you tick.** An app you connected without ticking any changes can only read. See [What the app can change](#what-the-app-can-change).
* **Customer details are shown.** The app sees customer names, emails and phone numbers, so it can find the right payment. The Allow page tells you this before you connect.
* **Card and bank numbers are hidden.** Card, bank, wallet and mobile money numbers show only their last four digits.
* **Secrets are never shown.** This includes webhook signing secrets and API keys.

## Disconnect an app

Open **Developer Portal > Connected apps** in the dashboard and disconnect the app. Its access stops at once. You can also disconnect it from the AI app, but disconnecting in the dashboard is what removes its access to Bachs.

## Limits

* **Reconnect for new permissions.** An app keeps the permissions it was given when you connected it. When Bachs adds a new permission, an app connected before that gets an error for it until you disconnect it and connect it again.
* **Customer search only finds customers who have paid.** A customer you created through the API, who has no successful payment yet, does not show up in search.
* **No totals over a period yet.** "How much did I make this month?" means reading every payment for the month, which is slow on a busy account. Ask about specific payments, or use the dashboard for totals.

## Related

* [Use tested AI prompts](https://docs.bachs.io/build/ai/prompts.md) and [Build with AI](https://docs.bachs.io/build/ai/skills.md), for building a Bachs integration with an AI coding assistant.
* [Scopes](https://docs.bachs.io/authentication.md#scopes), the permissions a connection is given.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.