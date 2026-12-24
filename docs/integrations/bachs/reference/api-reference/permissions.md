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

# Permissions

> Limit an API key's access to specific resources and actions in Bachs.

Permissions grant an API key access to specific resources or allow it to take specific actions in Bachs.

You can assign permissions to a key when creating or updating it in the dashboard.

If your key doesn't have the correct permissions, the API returns a `403 Forbidden` error.

## Permission types

Each permission targets a resource, like payments, customers, or products, and is one of two types:

* `resource:read`: Read and list the resource. Applies to `GET` requests.
* `resource:write`: Create, update, and delete the resource. Applies to `POST`, `PATCH`, and `DELETE` requests. Write permission automatically includes read.

## Available permissions

| Resource | Permission | What it covers |
| - | - | - |
| **Payments** | `payments:read` | Read and list payments |
| **Payments** | `payments:write` | Initiate and manage payment collections |
| **Customers** | `customers:read` | Read and list customers |
| **Customers** | `customers:write` | Create and update customers |
| **Payouts** | `payouts:read` | Read and list payout withdrawals and destinations |
| **Payouts** | `payouts:write` | Create payout destinations, request quotes, and initiate withdrawals |
| **Balance** | `balance:read` | Read balances and the payout schedule |
| **Balance** | `balance:write` | Set the payout schedule |
| **Refunds** | `refunds:read` | Read and list refunds |
| **Refunds** | `refunds:write` | Issue refunds |
| **Disputes** | `disputes:read` | Read and list disputes |
| **Disputes** | `disputes:write` | Submit evidence and manage disputes |
| **Quotes** Limited Access | `quotes:read` | Read conversion quotes |
| **Webhooks** | `webhooks:read` | Read and list webhook endpoints and events, including an endpoint's signing secret |
| **Webhooks** | `webhooks:write` | Create, update, enable, disable and delete webhook endpoints, rotate signing secrets, and resend events |
| **Products** | `products:read` | Read and list products and product groups |
| **Products** | `products:write` | Create, update, and archive products and product groups |
| **Discounts** | `discounts:read` | Read and list discounts and promo codes |
| **Discounts** | `discounts:write` | Create discounts and promo codes, and turn codes on or off |
| **Connected Accounts** | `connected_accounts:read` | Read connected accounts, their capabilities, requirements and people |
| **Connected Accounts** | `connected_accounts:write` | Create and manage connected accounts, and make login links |
| **Transfers** | `transfers:read` | Read and list transfers |
| **Transfers** | `transfers:write` | Move money between your platform and your connected accounts |
| **Virtual accounts** | `virtual_accounts:read` | Read an account's fixed bank account number |
| **Virtual accounts** | `virtual_accounts:write` | Create an account's fixed bank account number |

## Best practices

* **Follow the principle of least privilege.**\
  Only assign the permissions a key actually needs. A key used to sync product catalog data doesn't need `payments:write`.

* **Create separate keys per integration or team.**\
  Issue a distinct key per system or team so you can revoke access without affecting others.

* **Review permissions when access requirements change.**\
  When access requirements change, update or rotate the key rather than leaving unused permissions in place.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.