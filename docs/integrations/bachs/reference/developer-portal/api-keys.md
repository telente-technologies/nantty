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

# Manage API keys

> Secret keys that authenticate your backend requests to Bachs. Scoped, rotatable, and revocable on demand.

API keys are how your server authenticates with Bachs. Every request to the API must carry a key in the `Authorization` header. Keys are environment-scoped. A key created in sandbox will not work against the live API, and vice versa.

The **API keys** tab in the Developer Portal is where you create, inspect, and manage every key for your organization.

*Image: The Developer portal's API keys tab: Create Secret Key above a list of keys with their names, scopes and creation dates.*

***

## Create a key

Click **+ Create Secret Key** and give the key two things:

**A name.** Pick one that says what uses the key, like `production-backend` or `data-export-worker`. It is only for you.

**Its scopes.** The permissions the key carries. Select all of them for a fully privileged key, or only what the key needs.

*Image: The Create API key form: the name checkout-server, and the View payments and Create and charge scopes ticked, beside a summary of the key's configuration and selected scopes.*

> [!WARNING]
>
> The plain key is shown exactly once, immediately after creation. Copy it and store it in a secrets manager or environment variable before closing the dialog. There is no way to retrieve it again. If you lose it, rotate the key to generate a new one.

***

## Scopes

Scopes limit what a key can do. A key without the required scope returns a `403 Forbidden` response for that operation, regardless of other permissions.

| Category | Scope | What it allows |
| - | - | - |
| **Payments** | View payments | Read payment records |
| **Payments** | Create & charge | Create checkouts and initiate charges |
| **Payouts** | View payouts | Read payout and withdrawal records |
| **Payouts** | Send payouts | Create withdrawals |
| **Refunds** | View refund | Read refund records |
| **Refunds** | Issue refund | Create refunds against charges |
| **Disputes** | Manage disputes | Read and respond to disputes |

Leaving **Select all** checked creates an unrestricted key that can perform any operation your organization has access to.

> [!NOTE]
>
> Scope down keys wherever possible. A key used by a webhook handler that only needs to read payments should not also have permission to send payouts.

***

## Key details

Click any key in the list to open its detail panel.

The panel shows:

* **Name and creation date**: When the key was created.
* **Key prefix**: A short identifier (e.g. `8dab0752`) that lets you match a key to a log entry without exposing the full secret.
* **Scopes**: All permissions currently assigned to this key, shown as tags.
* **API requests**: A chart of successful and failed requests from this key over the past week.

*Image: An API key's detail panel: its creation date, the key prefix with Rotate API Key, its scopes with Edit scopes, a week of API requests, and Revoke key.*

### Edit scopes

Click **Edit scopes** to change the permissions assigned to an existing key. The key itself is not regenerated, only the allowed operations change. Changes take effect immediately.

### Rotate a key

Click **Rotate API Key** to invalidate the current secret and generate a new one. The new plain key is shown once. The key's ID, name, and scopes are preserved.

Rotate a key whenever you suspect it has been leaked, when offboarding a service, or as part of a regular key hygiene policy.

> [!WARNING]
>
> Rotating a key immediately invalidates the old secret. Any request using the old key will fail with `401 Unauthorized`. Update your deployment before or immediately after rotating.

### Revoke a key

Click **Revoke key** to permanently delete the key. This cannot be undone. All requests authenticated with this key will immediately return `401 Unauthorized`.

Only revoke a key you are certain is no longer in use. If you are unsure, rotate instead. That gives you time to update your deployment before the old credential stops working.

***

## Use a key

Pass your key as a Bearer token in the `Authorization` header:

```http theme={"dark"}
Authorization: Bearer sk_live_...
```

```python Python theme={"dark"}
import httpx

response = httpx.post(
    "https://api.bachs.io/v1/checkout-sessions",
    headers={"Authorization": "Bearer sk_live_..."},
    json={...},
)
```

```javascript Node.js theme={"dark"}
const response = await fetch("https://api.bachs.io/v1/checkout-sessions", {
  method: "POST",
  headers: {
    Authorization: "Bearer sk_live_...",
    "Content-Type": "application/json",
  },
  body: JSON.stringify({...}),
});
```

```go Go theme={"dark"}
req, _ := http.NewRequest("POST", "https://api.bachs.io/v1/checkout-sessions", body)
req.Header.Set("Authorization", "Bearer sk_live_...")
```

***

## Rate limits

Key creation is rate-limited to **one new key per minute** per user. This is a safeguard, not a quota. If you need to create multiple keys in quick succession during setup, space the requests out by at least 60 seconds.

***

> [card] [Logs](https://docs.bachs.io/developer-portal/logs.md)
>
> Trace requests back to the key that made them.

> [card] [Sandbox Environment](https://docs.bachs.io/integrate/sandbox.md)
>
> Sandbox keys are separate from live. Generate them from within your sandbox account.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.