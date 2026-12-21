# Creator metric source contract

GET /api/v1/internal/creator-sources/:accountId/profiles/:profileId requires the Social internal token. It checks active profile ownership and requires a personal profile.

The response identifies contract social_creator_metric_sources_v1, accountId, profileId and asOf. activeAcceptedFollowers counts unique accepted follow relationships to the account, excluding self, blocks in either direction, inactive or suspended personal identities. verifiedActiveAcceptedFollowers counts the subset whose personal profile has the verified flag. These are graph and profile facts. The source does not establish fraud-cleared real followers or identity verification at the time of a follow, so realFollowers and verifiedFollowers remain null.

originalPostsLast60Days counts published, visible, undeleted personal-profile posts created in the preceding 60 days. Reshares, quotes, replies and AI-generated posts are excluded using stored metadata. This is authored-post metadata and does not establish copyright originality. Missing profile attribution on published posts in the window makes the count unavailable.

Social graph and post reads use one repeatable-read transaction. Identity reads use the authoritative identity directory separately and do not share that transaction. The timestamp describes the social query cutoff. Consumers must not treat this response as an atomic cross-service eligibility snapshot.

Missing identity access or source errors fail the request. Analytics must obtain independent follower fraud clearance, complete impression evidence and any required originality certification before publishing the complete Users snapshot. No Users publication is performed by this endpoint.
