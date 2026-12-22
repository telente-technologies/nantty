# Creator standing rollout

Ads checks `creator_program_members` in the creators schema for each content-ad attribution decision. Only `approved` rows with a null `suspended_at` qualify. Existing balances and previously issued tokens are unchanged. Content signals and event projections cannot authorize a share. Serving also checks the ads monetisation hold projection. A paused creator receives no share, and a hold lookup error declines the ad.

Set `CREATORS_DATABASE_SCHEMA` to the creators schema (default `creators`). The ads database connection needs schema USAGE and SELECT on `user_id`, `status`, and `suspended_at` in `creator_program_members`. The creators reader grants already cover these columns. Verify that the ads runtime role inherits the reader grants before deployment.

The startup and five-minute reconciliation job refreshes the advisory projection from existing members. Decisions read the source directly, including when events arrive late. A source error declines the ad rather than silently assigning the creator share to the platform.

Deploy the read grants and configuration first. Check an existing approved member without a projection, a suspended member, and a missing member in staging. Monitor reconciliation warnings and creator-standing lookup errors before expanding rollout. Reconcile accrued earnings against the ledger and investigate any historical missed attribution separately. This rollout performs no balance adjustments. Roll back the ads deployment if source access fails, retaining existing ledger entries and reviewing any missed revenue before resuming.
