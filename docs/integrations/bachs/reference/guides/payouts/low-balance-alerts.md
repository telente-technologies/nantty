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

# Get a low balance alert

> Set an amount for each currency, and Bachs emails you and sends a webhook when your available balance drops below it.

In this guide you set a low balance amount for a currency, and Bachs tells you when your available balance falls below it. You get an email, and a webhook if you use webhooks. By the end you will have an alert set from the dashboard or the API, and a handler for the event.

An alert watches your **available** balance, the money you can pay out now. It does not count pending money or reserve. See [Understand your balance](https://docs.bachs.io/guides/payouts/balances.md).

## How an alert works

* You set **one amount for each currency**. Setting a currency that already has an alert replaces the amount. It does not add a second alert.
* When your available balance in that currency drops **below** the amount, you get one alert. A balance exactly equal to the amount is not low.
* After that, you get no more alerts while the balance stays below the amount. This keeps a slow drain from filling your inbox.
* When the balance comes back up to the amount or above, the alert is ready again. The next drop below the amount sends a new alert.
* If you set an amount and your balance is already below it, one alert goes out straight away.
* If you change the amount and your balance is below the new amount, you get one alert for it.

> [!NOTE]
>
> The alert goes to your account only. If you are a platform, your connected accounts' alerts are not sent to you.

## Set an alert in the dashboard

**1. Open Balances**

In the dashboard, open **Balances**. Each currency you hold has its own card.

**2. Open the alert**

At the bottom of the card, the **Low balance alert** row shows **Not set up**, or the amount you set before. Hover over it and click **Set up alert**, or **Edit alert** if one is set.

**3. Enter the amount and save**

Enter the amount below which you want to be told, in the currency of the card, and click **Save**. To stop the alert, open it again and click **Turn off**.

Only owners and admins can set, change or turn off an alert. Everyone else on the account can see the amount.

The amount must be above zero. It cannot have more decimal places than the currency allows. For example, an NGN or USD amount takes two decimal places.

## Set an alert with the API

Alerts are part of your balance settings, the same place as your [payout schedule](https://docs.bachs.io/guides/payouts/payout-schedules.md). Use a key with `balance:write` to change them and `balance:read` to read them. See [Permissions](https://docs.bachs.io/api-reference/permissions.md).

**1. Set the amount for a currency**

Send `low_balance_alert_by_currency` to `POST /v1/balance_settings`. The map is keyed by currency. A currency you leave out keeps its alert, so one call can change NGN without touching USD. Sending the same amount again changes nothing.

```ts Node.js SDK theme={"dark"}
await bachs.balanceSettings.update({
  low_balance_alert_by_currency: { NGN: { threshold: "50000.00" } },
});
```

```python Python SDK theme={"dark"}
bachs.balance_settings.update(
    low_balance_alert_by_currency={"NGN": {"threshold": "50000.00"}},
)
```

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/balance_settings \
  -H "Authorization: Bearer $BACHS_SECRET_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "low_balance_alert_by_currency": {
      "NGN": { "threshold": "50000.00" }
    }
  }'
```

```json Response theme={"dark"}
{
  "schedule_by_currency": {},
  "low_balance_alert_by_currency": {
    "NGN": { "threshold": "50000.00" }
  }
}
```

You can send `schedule_by_currency` and `low_balance_alert_by_currency` in the same call. If an alert amount is refused, nothing in the call is saved.

> [!NOTE]
>
> The SDK methods need `@bachs/sdk` 2.1.0 or later for Node.js, or `bachs` 2.1.0 or later for Python.

**2. Read your alerts**

`GET /v1/balance_settings` returns your payout schedules and your alerts. A currency with no alert is absent.

```ts Node.js SDK theme={"dark"}
const settings = await bachs.balanceSettings.get();
// Absent when the currency has no alert.
const ngn = settings.low_balance_alert_by_currency?.NGN;
```

```python Python SDK theme={"dark"}
settings = bachs.balance_settings.get()
# Absent when the currency has no alert.
ngn = (settings.low_balance_alert_by_currency or {}).get("NGN")
```

```bash cURL theme={"dark"}
curl https://sandbox-api.bachs.io/v1/balance_settings \
  -H "Authorization: Bearer $BACHS_SECRET_KEY"
```

```json Response theme={"dark"}
{
  "schedule_by_currency": {},
  "low_balance_alert_by_currency": {
    "NGN": { "threshold": "50000.00" },
    "USD": { "threshold": "100.00" }
  }
}
```

**3. Turn an alert off**

Send `null` for the currency. Turning off a currency that has no alert is not an error.

```ts Node.js SDK theme={"dark"}
await bachs.balanceSettings.update({ low_balance_alert_by_currency: { NGN: null } });
```

```python Python SDK theme={"dark"}
bachs.balance_settings.update(low_balance_alert_by_currency={"NGN": None})
```

```bash cURL theme={"dark"}
curl -X POST https://sandbox-api.bachs.io/v1/balance_settings \
  -H "Authorization: Bearer $BACHS_SECRET_KEY" \
  -H "Content-Type: application/json" \
  -d '{ "low_balance_alert_by_currency": { "NGN": null } }'
```

An amount that is zero or below, or that has more decimal places than the currency allows, returns `400` with the code `INVALID_BALANCE_ALERT_THRESHOLD`.

## What you receive

### The email

The email goes to the account owner. It names the currency, your available balance and the amount you set. If the owner has no usable email address, it goes to the account's contact email.

### The webhook

If you have a webhook endpoint subscribed to `balance_alert.triggered`, it receives the same alert:

```json Event theme={"dark"}
{
  "id": "evt_3c4d5e6f7g8h9i0j",
  "type": "balance_alert.triggered",
  "created_at": "2026-12-11T09:14:02.118000+00:00",
  "organization_id": "acct_3Wq8ZfT1yHnJ5sVe",
  "data": {
    "currency": "NGN",
    "available_balance": "40000.00",
    "threshold": "50000.00"
  }
}
```

See [balance\_alert.triggered](https://docs.bachs.io/guides/webhooks/events/balance-alert-triggered.md) for every field. To subscribe, see [Webhooks](https://docs.bachs.io/guides/webhooks/overview.md).

> [!TIP]
>
> Use the webhook to act, not only to read. For example, post to your team's chat, or move money into the balance from another account.

## Good to know

> [accordion] I set an alert and got an email right away
>
> Your available balance was already below the amount. One alert goes out when you set it. If you do not want that, set a lower amount.

> [accordion] My balance is low but I got no alert
>
> Check these in order. The alert is for the same currency as the balance. The amount is above your available balance, not your total. You may already have had an alert for this drop: you get one each time the balance falls below the amount, and the alert is ready again only after the balance rises back to the amount or above.

> [accordion] Can I have two alerts for one currency?
>
> No. You have one amount for each currency. To be warned at two levels, set the higher one here and watch for the lower one in your own system with the balance API.

## Next steps

* [Understand your balance](https://docs.bachs.io/guides/payouts/balances.md)
* [Set a payout schedule](https://docs.bachs.io/guides/payouts/payout-schedules.md)
* [balance\_alert.triggered](https://docs.bachs.io/guides/webhooks/events/balance-alert-triggered.md)
* [Webhooks overview](https://docs.bachs.io/guides/webhooks/overview.md)


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.