# Creator follower manifests

The Social graph publishes accepted follow rows to Analytics through
`POST /api/v1/internal/analytics/creator-follower-manifests`. Configure
`ANALYTICS_FOLLOWER_MANIFEST_URL` with the trusted Analytics base URL and
`ANALYTICS_FOLLOWER_MANIFEST_TOKEN` with the dedicated token configured on
Analytics. Use TLS or a protected internal transport. The token must be distinct
from the other Analytics evidence tokens. Both variables are required to enable
the job. Jobs must be enabled.

The database trigger advances a durable per-creator revision for changes to
accepted relationships, including deletions. The migration seeds creators with
existing accepted follows. The worker locks the publication row while reading
the complete accepted inventory and persisting the manifest. Retries reuse
its ID, revision, timestamp and body. Successful delivery schedules a refresh
after 12 hours, ahead of Analytics' 24-hour expiry. Failed delivery is retried
after 30 seconds. Concurrent delivery can repeat an identical revision and
Analytics must accept idempotent duplicates.

Inventories above 100,000 relationships publish an inactive withdrawal with an
empty array. Database failures never publish a partial inventory. Creators with
no historical accepted follows have no seeded manifest. Removing the last
accepted follow publishes an active empty inventory.

This is at-least-once delivery. A graph change can precede its delivery, so
Analytics may temporarily retain the previous observation. Monitor publication
backlog, delivery errors and observation age. Database restores require
reconciling revisions with Analytics before resuming publication. Social
supplies relationship membership only. Fraud clearance and viewer verification
must come from their separately authenticated evidence producers.

Blocked relationships in either direction are excluded. Block changes invalidate the affected creator inventories and trigger a new revision.
