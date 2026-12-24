# Creator impression evidence

The internal observation endpoint records source event IDs, creator, viewer, post and occurrence time. It requires ANALYTICS_CREATOR_IMPRESSION_TOKEN. Source event IDs must be stable across retries.

The viewer-verification and fraud-clearance endpoints require ANALYTICS_VIEWER_VERIFICATION_TOKEN and ANALYTICS_FRAUD_CLEARANCE_TOKEN respectively. Each must be distinct from the other credentials. An unset or reused credential disables the affected evidence endpoint. Only independently authenticated authoritative services should receive these credentials.

Each evidence submission requires evidenceId, subjectId, revision and an explicit approved boolean. Verification subjects are account IDs. Fraud subjects are source event IDs. Sources must assign monotonically increasing revisions per subject. A higher revision with approved=false revokes approval. Identical retries are idempotent and conflicting IDs or revisions are rejected. Late older revisions cannot override newer decisions.

The internal aggregate endpoint returns the 30-day count and contributing event and evidence IDs. It uses the latest received revision for each subject at the cutoff. Verification reflects the latest account decision at the cutoff, not verification at impression time. Missing evidence excludes the observation. The aggregate is a partial metric and cannot establish completeness of upstream event delivery.

No upstream verification or fraud service is connected by this change. The aggregate is not a complete Users eligibility snapshot. Publishing requires authoritative follower and original-post counts, source completeness guarantees and the dedicated Users credentials. Revocations require recomputation before any future snapshot publication.

## Follower evidence

POST /api/v1/internal/analytics/creator-follower-manifests requires ANALYTICS_FOLLOWER_MANIFEST_TOKEN. The authoritative Social source must submit manifestId, creatorId, revision, observedAt, active and the complete relationships array of relationshipId and followerId. A higher revision with active=false withdraws the inventory. A manifest older than 24 hours is unavailable. Empty arrays explicitly assert an empty inventory. The endpoint accepts at most 100,000 relationships and 16 MiB per request. Sort order does not affect replay identity.

POST /api/v1/internal/analytics/creator-follower-fraud requires ANALYTICS_FOLLOWER_FRAUD_TOKEN. The independent fraud authority submits evidenceId, relationshipId, creatorId, followerId, revision and approved. Relationship IDs are bound permanently to the creator and follower. Higher revisions supersede earlier decisions, including revocations with approved=false. Conflicting IDs, revisions and bindings are rejected. Credentials must be distinct from all other Analytics credentials.

GET /api/v1/internal/analytics/creator-followers/{creatorId} uses the Analytics internal token. The response includes manifest and per-relationship evidence IDs. Real followers count fraud-approved relationships in the complete inventory. Verified followers are the approved subset with an affirmative identity verification decision. Missing verification or fraud decisions, a missing or withdrawn manifest, and a stale manifest leave both counts null. Verification uses the independently authenticated viewer-verification ledger. Counts must be recomputed after revocation.

These endpoints accept evidence from configured authorities. No Social manifest publisher or fraud authority is connected by this change. The Social source must supply a complete consistent inventory with durable relationship IDs and monotonic revisions. The fraud authority must independently decide each relationship. Until those sources and verification are connected, eligibility remains unknown. The aggregate is not a full Users eligibility snapshot.

### Staff follower fraud review

GET /api/v1/admin/analytics/creator-followers/{creatorId} and POST
/api/v1/admin/analytics/creator-followers/{creatorId}/reviews require a verified
staff token and the applications:creators permission. The GET returns the current
manifest ID and relationship evidence rows. The POST accepts evidenceId (a new
UUID for each decision), manifestId, relationshipId, followerId, approved (an
explicit boolean), and reason. Staff must independently assess fraud signals
before setting approved=true. Accepted follows and verified profiles provide
no fraud clearance. Use approved=false to reject or revoke clearance.

The authenticated staff identity, reason and manifest ID are stored with the
immutable decision. The current active manifest must be at most 24 hours old
and contain the exact relationship and follower. Replays must match the original
decision and reviewer. Revisions are allocated under a database lock. Missing,
withdrawn or stale manifests and conflicting replays return 409. Evidence
storage failures fail closed. Verification remains independently required for
verifiedFollowers. No automated fraud classifier is implied by this workflow.

Recording or revoking a follower review requires an active staff session with `applications:creators` and step-up authentication.
