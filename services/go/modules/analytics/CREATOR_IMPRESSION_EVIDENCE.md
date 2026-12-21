# Creator impression evidence

The internal observation endpoint records source event IDs, creator, viewer, post and occurrence time. It requires ANALYTICS_CREATOR_IMPRESSION_TOKEN. Source event IDs must be stable across retries.

The viewer-verification and fraud-clearance endpoints require ANALYTICS_VIEWER_VERIFICATION_TOKEN and ANALYTICS_FRAUD_CLEARANCE_TOKEN respectively. Each must be distinct from the other credentials. An unset or reused credential disables the affected evidence endpoint. Only independently authenticated authoritative services should receive these credentials.

Each evidence submission requires evidenceId, subjectId, revision and an explicit approved boolean. Verification subjects are account IDs. Fraud subjects are source event IDs. Sources must assign monotonically increasing revisions per subject. A higher revision with approved=false revokes approval. Identical retries are idempotent and conflicting IDs or revisions are rejected. Late older revisions cannot override newer decisions.

The internal aggregate endpoint returns the 30-day count and contributing event and evidence IDs. It uses the latest received revision for each subject at the cutoff. Verification reflects the latest account decision at the cutoff, not verification at impression time. Missing evidence excludes the observation. The aggregate is a partial metric and cannot establish completeness of upstream event delivery.

No upstream verification or fraud service is connected by this change. The aggregate is not a complete Users eligibility snapshot. Publishing requires authoritative follower and original-post counts, source completeness guarantees and the dedicated Users credentials. Revocations require recomputation before any future snapshot publication.
