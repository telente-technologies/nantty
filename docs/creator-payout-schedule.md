# Creator payout schedule

The worker uses a configured UTC midnight anchor (CREATOR_PAYOUT_ANCHOR_UTC,
YYYY-MM-DD) and consecutive 14-day periods. Without a valid past anchor,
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
The setting must be present and valid for automatic transfers to run. The NGN minimum is stored with the schedule in kobo.
Approval of the exact cutoff and creator notices remains required before
production activation. Forfeiture is disabled pending legal and policy approval.
