CREATE TABLE creator_follower_manifests (
    manifest_id uuid PRIMARY KEY,
    creator_id uuid NOT NULL,
    revision bigint NOT NULL CHECK (revision > 0),
    active boolean NOT NULL,
    observed_at timestamptz NOT NULL,
    relationships jsonb NOT NULL CHECK (jsonb_typeof(relationships) = 'array'),
    received_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (creator_id, revision)
);
CREATE TABLE creator_follower_bindings (
    relationship_id uuid PRIMARY KEY,
    creator_id uuid NOT NULL,
    follower_id uuid NOT NULL CHECK (follower_id <> creator_id),
    UNIQUE (relationship_id, creator_id, follower_id)
);
CREATE TABLE creator_follower_fraud_evidence (
    evidence_id uuid PRIMARY KEY,
    relationship_id uuid NOT NULL,
    creator_id uuid NOT NULL,
    follower_id uuid NOT NULL CHECK (follower_id <> creator_id),
    revision bigint NOT NULL CHECK (revision > 0),
    approved boolean NOT NULL,
    received_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (relationship_id, creator_id, follower_id) REFERENCES creator_follower_bindings (relationship_id, creator_id, follower_id),
    UNIQUE (relationship_id, revision)
);
CREATE INDEX creator_follower_fraud_lookup_idx ON creator_follower_fraud_evidence (relationship_id, revision DESC);
