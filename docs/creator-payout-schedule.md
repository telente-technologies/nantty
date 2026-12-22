# Creator payout schedule

The worker uses a configured UTC midnight anchor (YYYY-MM-DD) and consecutive 14-day periods. Without a valid past anchor,
automatic creator transfers are disabled. The first eligible worker run in
each period may enqueue one transfer per creator and currency. This is a
period-based schedule, not a promise of payment on a specific date.

Below-minimum balances remain in the payable ledger. They carry forward and
are never forfeited. Late settlements after a period's transfer remain
payable for a later period. Provider delays and failed movements require
reconciliation before another transfer can be initiated. The NGN default
minimum is 2,000,000 kobo (₦20,000).

Administrators with config:revenue or settings:edit can change
creator.payoutSchedule using the versioned platform settings API, with a
reason recorded in the audit log. An empty anchor disables scheduling.
The setting must be present and valid for automatic transfers to run. The NGN
minimum is stored with the schedule in kobo.
Approval of the exact cutoff and creator notices remains required before
production activation. Forfeiture is disabled pending legal and policy approval.

## Boundaries and retries

Periods are half-open intervals starting at 00:00 UTC on the anchor date and
every 14 days thereafter. The end instant belongs to the next period. The
worker evaluates the period again inside the creator lock. A unique persisted
provider movement reference permits one enqueue per creator, currency and
period. Earnings settled after that enqueue remain payable for the next
eligible period. A failed movement does not free the period reference.
Pending or processing movements block a new enqueue even in a later period.
The existing provider reconciler handles uncertain outcomes using the original
reference. A definitive failure requires reconciliation and a later eligible
period before a new movement can be queued.

Anchor changes cannot enqueue a second movement for the same creator and
currency within 14 days of the previous enqueue, regardless of its outcome.
This conservative guard can delay a payout when the worker runs late.
Rollout from the earlier credit-total reference scheme requires an operational
review of outstanding and already completed movements.
The schedule governs automatic earnings transfers only.
