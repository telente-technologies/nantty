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

# Manage customers

> Create, find, and update the customers you bill through the Bachs API.

In this guide you'll create a customer, look them up, and update their details through the API. A customer groups a buyer's payments, subscriptions, and saved payment methods under one record.

You don't have to create customers up front. Bachs creates one automatically the first time someone completes a payment (matched by email). But creating them yourself lets you attach your own IDs, pre-fill checkout, and reconcile against your system.

## Before you start

* A **sandbox API key** (`sk_sandbox_...`) with the `customers:read` / `customers:write` scopes. See [Permissions](https://docs.bachs.io/api-reference/permissions.md).

## Steps

**1. Create a customer**

Call `POST /v1/customers` with at least an email. Attach your own data with `metadata`.

```bash Request theme={"dark"}
curl https://sandbox-api.bachs.io/v1/customers \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "ngozi@example.com",
    "name": "Ngozi Okafor",
    "phone_number": "+2348012345678",
    "metadata": { "user_id": "usr_1234" },
    "billing_address": {
      "line1": "40 Yaba Road",
      "city": "Lagos",
      "state": "Lagos",
      "postal_code": "101245",
      "country": "NG"
    }
  }'
```

```json Response theme={"dark"}
{
  "customer_id": "cust_1a2b3c4d5e6f",
  "email": "ngozi@example.com",
  "name": "Ngozi Okafor",
  "phone_number": "+2348012345678",
  "metadata": { "user_id": "usr_1234" },
  "billing_address": {
    "line1": "40 Yaba Road",
    "line2": null,
    "city": "Lagos",
    "state": "Lagos",
    "postal_code": "101245",
    "country": "NG"
  },
  "created_at": "2026-04-27T12:00:00Z",
  "updated_at": "2026-04-27T12:00:00Z"
}
```

`billing_address` is optional. Omit it and the customer has none, shown as `null`. `line1` and `country` are required whenever you do supply one, and `country` must be a real ISO-3166-1 alpha-2 code (for example `NG`, `FR`).

Keep the `customer_id` (prefixed `cust_`). You'll use it to attach the customer to a checkout or subscription.

**2. Find a customer**

Retrieve one by ID, or list and search by email or name.

```bash Retrieve by ID theme={"dark"}
curl https://sandbox-api.bachs.io/v1/customers/cust_1a2b3c4d5e6f \
  -H "Authorization: Bearer $BACHS_API_KEY"
```

```bash Search theme={"dark"}
curl "https://sandbox-api.bachs.io/v1/customers?search=ngozi@example.com" \
  -H "Authorization: Bearer $BACHS_API_KEY"
```

The list response returns `{ items, pagination }`. Page through with `limit` and the cursor. See [Pagination](https://docs.bachs.io/guides/pagination.md).

**3. Update a customer**

Send only the fields you want to change with `PATCH`. Everything else stays as it was.

```bash Request theme={"dark"}
curl https://sandbox-api.bachs.io/v1/customers/cust_1a2b3c4d5e6f \
  -H "Authorization: Bearer $BACHS_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{ "name": "Ngozi A. Okafor", "metadata": { "plan": "pro" } }'
```

```json Response theme={"dark"}
{
  "customer_id": "cust_1a2b3c4d5e6f",
  "email": "ngozi@example.com",
  "name": "Ngozi A. Okafor",
  "metadata": { "plan": "pro" },
  "updated_at": "2026-04-27T12:05:00Z"
}
```

> [!WARNING]
>
> `billing_address` is the one exception to "only the fields you send change." Omit it and it is untouched, send `null` and it is cleared, but send an object and it **replaces** the whole address. Any component you do not include becomes `null`; it does not merge with what is stored. See [the customer object](https://docs.bachs.io/api-reference/customers/object.md) for the full semantics and a worked example. `name` and `phone_number` don't have this behavior; they update normally.

## Attach a customer to a checkout

Once you have a `customer_id`, pass it when creating a checkout so the payment ties to that record. See [Accept a payment](https://docs.bachs.io/guides/checkout/checkout-sessions.md#attach-a-customer).

```json theme={"dark"}
{ "customer": { "customer_id": "cust_1a2b3c4d5e6f" } }
```

If you pass a new email at checkout instead, Bachs creates or matches a customer for you. The same email is never duplicated; later payments append to the existing record.

## When a checkout creates a customer

You don't have to pass a `customer` at all. Omit it on a standard hosted checkout and Bachs collects the buyer's email and name on the checkout page. By default they do not join your directory: you get the identity on `customer_details` instead. Send `customer_creation: "always"` to add them, matched by email so a buyer you already hold attaches to their existing record rather than a second one.

`customer` stays required for a subscription checkout, where recurring billing needs a durable record. See [Guest checkout](https://docs.bachs.io/guides/checkout/checkout-sessions.md#guest-checkout) for the full flow.

### Putting hosted-checkout buyers in your directory

The default, `customer_creation: "if_required"`, keeps a one-time buyer out of your directory. Their email and name still reach you, on `customer_details` on the checkout object and on [`checkout.completed`](https://docs.bachs.io/guides/webhooks/events/checkout-completed), and their purchases group together in your dashboard so you can look them up when they write in. What you do not get is a customer you can reach through this API: `customer` is `null` on every response and webhook for that checkout, and no [`customer.created`](https://docs.bachs.io/guides/webhooks/events/customer-created) or [`customer.updated`](https://docs.bachs.io/guides/webhooks/events/customer-updated) event fires.

Pass `customer_creation: "always"` when you create the checkout and the buyer is added to your directory like any other customer, matched by email to one you already hold. See [`customer_creation`](https://docs.bachs.io/guides/checkout/checkout-sessions#whether-a-guest-becomes-a-customer-customer-creation).

> [!WARNING]
>
> An email a buyer types on the checkout page is not verified. Under `always`, someone who knows one of your customers' email addresses can have their purchase recorded against that customer. They cannot see anything about that customer, and they cannot change their name, phone number or any other stored detail. Use the default, `if_required`, if you would rather a hosted-page buyer could never reach your existing customers at all.

> [!WARNING]
>
> `customer_creation` does not apply to a subscription or a `setup`-mode checkout. Both always create a customer, whatever you pass, because recurring billing needs a durable record to keep the renewal card on. Setting `if_required` everywhere will not stop subscription customers from appearing in your directory.

## From the dashboard

You can also create and manage customers without code. Open **Customers** to view a record's payments, subscriptions, and refunds in one place, or add a customer manually. Records created in the dashboard and via the API are the same customers.

## Next steps

* [The customer object](https://docs.bachs.io/api-reference/customers/object.md): every field the API returns.
* [Accept a payment](https://docs.bachs.io/guides/checkout/checkout-sessions.md): attach the customer to a checkout.
* [Sell a subscription](https://docs.bachs.io/guides/subscriptions/overview.md): bill the customer on a recurring plan.
* The [customer portal](https://docs.bachs.io/guides/customer-portal/overview.md) lets the customer manage their own subscriptions, invoices, and cards.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.