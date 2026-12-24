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

# Set up automatic payouts

> Pay out settled customer collections on a schedule, set from the dashboard or the API.

A payout schedule sends your settled customer collections to your default destination for you. Each balance currency has its own schedule, so you can pay out NGN twice a week and keep USD on `manual`.

Set it in the dashboard or through the API. The schedule decides when Bachs starts a payout, not when the bank or wallet receives it. Once a scheduled payout is created, it completes the same way as one you start yourself.

*Image: Setting up automatic payouts: How often with Weekly chosen, Thursday at 10:00 AM Lagos time, and the Check and turn on summary sending to the Lagos operations account every Thursday.*

## Which funds are eligible?

Schedules pay out **settled customer collections**, rather than sweeping every credit to your balance.

| Balance credit | Eligible for a schedule? |
| - | - |
| A customer collection that has settled | Yes |
| A connected account's settled share of a destination charge | Yes |
| A top-up you funded | No |
| A standalone transfer received from another account | No |
| A currency conversion | No |

If a scheduled payout fails, its original collections become eligible again when their claim is released. The returned balance credit is not a new customer collection.

Each run takes whole eligible collections, newest first, up to the amount your available balance covers. It stops at the first collection it cannot cover. A payout does not list the collections it covers, so do not use this order to match payments to a payout. A `minimum_amount` is a floor in the balance currency: if the eligible total is below it, the run pays nothing and waits for a later run. It is not the amount each payout will send. Bachs also never sends a payout below NGN 100 or \$1.20, whatever your `minimum_amount`.

## Choose an interval

The API uses the interval names below. The dashboard offers Instant, Daily, Weekly and Monthly, with a separate control to disable an existing schedule.

| `interval` | When a payout is attempted |
| - | - |
| `manual` | Automatic payouts are off. Create payouts yourself when needed. |
| `instant` | Triggered after eligible funds settle. This is not a bank delivery-time guarantee. |
| `daily` | Every day at `anchor_hour_utc`. |
| `weekly` | On the days in `weekly_payout_days`, at `anchor_hour_utc`. |
| `monthly` | On the dates in `monthly_payout_days`, at `anchor_hour_utc`. |

* `anchor_hour_utc` accepts `0` to `23` and defaults to `10` for clock-based intervals.
* `weekly_payout_days` accepts full weekday names, such as `["monday", "thursday"]`. Its default is `["monday"]`.
* `monthly_payout_days` accepts days `1` to `31`. Its default is `[1]`.
* Send weekly days only with `weekly`, and monthly days only with `monthly`. Other pairings are rejected.

The API's `anchor_hour_utc` is in UTC. The dashboard time picker displays a named local timezone; check that label when choosing a time.

A day that does not exist in a shorter month runs on that month's last day. For example, `[31]` runs on April 30. Dates that collapse onto the same day produce one scheduled run.

For `instant`, `next_run_at` is `null` because it reacts to settlement instead of a clock schedule. Collections that settle close together can be grouped into one payout. A minimum can hold small eligible totals until there is enough to send.

## Set a default destination

The schedule uses the approved, active default destination for the payout currency. The dashboard setup lets you choose it. API integrations set `is_default` with [Update Destination](https://docs.bachs.io/api-reference/payouts/update-payout-destination.md).

If there is no usable default destination, the schedule cannot pay out that currency. Before deleting or replacing a default destination, prepare and approve a replacement.

By default, `payout_currency` matches the balance currency. For a supported conversion, such as USD to NGN, set `payout_currency` explicitly. Bachs gets the conversion quote when the run happens, so the rate is not locked when you save the schedule. NGN to USD is not a supported schedule conversion.

A scheduled payout costs the same fee as a payout you start yourself, but the fee is taken from the collections it sends, not added on top. For example, a run with NGN 9,000 of eligible collections pays out to a Nigerian bank: the fee is NGN 50, NGN 8,950 reaches the bank, and NGN 9,000 leaves your balance. If what is left after the fee is below NGN 100 or \$1.20, the run sends nothing and waits for more to settle. Every fee is on [Fees](https://docs.bachs.io/for-you/fees.md).

## Set up automatic payouts

> [tab] Dashboard
>
> ## 1. Open the setup
>
> Open **Balances** and find the balance currency whose settled collections you want to pay out. Select its **Automatic withdrawals** control; **Set up withdrawals** appears as the setup action.
>
> ## 2. Choose the destination
>
> Choose the approved, active destination you want the schedule to use. If you need another destination, select **Add a bank account** to open destination settings, then return to the setup when it is usable.
>
> The selected destination becomes the default used for the payout currency. Check it carefully before continuing.
>
> ## 3. Choose the schedule
>
> Select Instant, Daily, Weekly or Monthly. For a clock-based schedule, choose the day where applicable and the time in the timezone shown by the picker. You can also set a minimum to hold eligible collections until the total is worth sending.
>
> The dashboard currently lets you choose one weekly or monthly day, with monthly dates from 1 to 28. Use the API for multiple weekly or monthly days, or month-end dates from 29 to 31.
>
> ## 4. Review and enable
>
> Review the destination, schedule and any minimum on **Check and turn on**, then click **Turn on auto-payout**.
>
> To change an existing setup, open the balance card's **Edit withdrawals** action. The summary offers **Edit automatic withdrawal settings**; save your edits with **Save changes**. To stop automatic payouts, select **Disable**.
>
> Created payouts appear under **Balances → Withdrawals**. Check their records for completion; the saved schedule does not establish that a payout was sent or received.

> [tab] API
>
> Use `GET /v1/balance_settings` with `balance:read` to read the settings, and `POST /v1/balance_settings` with `balance:write` to update them. Neither endpoint takes an account ID in its path.
>
> This illustrative sandbox example schedules NGN payouts for Mondays and Thursdays at 09:00 UTC, provided eligible collections total at least NGN 5,000:
>
> ```bash theme={"dark"}
> curl -X POST https://sandbox-api.bachs.io/v1/balance_settings \
>   -H 'Authorization: Bearer sk_sandbox_example' \
>   -H 'Content-Type: application/json' \
>   -d '{
>     "schedule_by_currency": {
>       "NGN": {
>         "interval": "weekly",
>         "weekly_payout_days": ["monday", "thursday"],
>         "anchor_hour_utc": 9,
>         "minimum_amount": "5000.00"
>       }
>     }
>   }'
> ```
>
> Read the saved configuration after updating it:
>
> ```bash theme={"dark"}
> curl https://sandbox-api.bachs.io/v1/balance_settings \
>   -H 'Authorization: Bearer sk_sandbox_example'
> ```
>
> See [Get payout schedule](https://docs.bachs.io/api-reference/payouts/get-payout-schedule.md) and [Update payout schedule](https://docs.bachs.io/api-reference/payouts/update-payout-schedule.md) for the full field reference.
>
> ### Understand what an update replaces
>
> * **An omitted currency keeps its current schedule.** Sending only NGN leaves USD unchanged.
> * **A named currency's schedule is replaced in full.** Send the complete intended configuration for that currency, including fields you want to retain. Omitted fields are cleared or revert to their defaults.
> * **Use `"interval": "manual"` to turn a currency off.** Leaving that currency out of the request does not turn it off.
>
> The old `cadence`, `enabled` and `anchor_day` fields are rejected. Use the documented interval and day fields.

## Connected accounts

An automatic payout can include the connected account's settled direct charges and its share of [destination charges](https://docs.bachs.io/connect/guides/marketplace.md). Set the schedule for the balance currency the seller receives. For example, if the seller's share settles in USD, set up automatic payouts on their USD balance.

The connected account needs an active `payouts` capability and an approved default destination for the payout currency.

If your platform pays the account's fees (`responsibilities.fees.collector` is `platform`), the payout fee is taken from your balance, and the run pays out the account's collections whole.

* **If you manage the platform**, use the same balance settings endpoints with the connected account's ID in `X-Account-Id`.
* **If you manage your own payout schedule**, follow the dashboard steps above. If your platform manages it for you, ask them to set the schedule or [enable payout schedule access](https://docs.bachs.io/connect/reference/fields.md#dashboard).

For funds received through a standalone transfer, [create a separate payout](https://docs.bachs.io/connect/reference/money.md#payouts).

## Track runs and payouts

On the dashboard, review the saved schedule on its balance card and track created payouts in **Balances → Withdrawals**.

API integrations read these fields in the schedule response:

| Field | What it tells you |
| - | - |
| `next_run_at` | The next clock-based run. `null` for `manual` and `instant`. |
| `last_run_at` | When a run last happened; it does not establish bank delivery. |
| `last_withdrawal_id` | The payout created by the last run that moved money. Retrieve it with Get Payout. |
| `disabled_reason` | Why the schedule was automatically set back to `manual`, if that happened. |

Scheduled payouts appear in [List Payouts](https://docs.bachs.io/api-reference/payouts/list-payouts.md), can be retrieved with [Get Payout](https://docs.bachs.io/api-reference/payouts/get-payout.md), and emit `payout.paid` and `payout.failed`. Their generated `reference` begins with `auto_`.

If the schedule cannot create a payout for three consecutive attempts, it returns to `manual` and records `disabled_reason`. Investigate the cause before enabling it again. Setting an automatic interval clears the failure count and resumes scheduling.


This documentation is built and hosted on [Mintlify](https://mintlify.com), a developer documentation platform.