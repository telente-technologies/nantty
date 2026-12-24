CREATE TABLE creator_impression_observations (
    source_event_id uuid PRIMARY KEY,
    creator_account_id uuid NOT NULL,
    viewer_account_id uuid NOT NULL,
    post_id uuid NOT NULL,
    occurred_at timestamptz NOT NULL,
    received_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT creator_impression_not_self CHECK (creator_account_id <> viewer_account_id),
    CONSTRAINT creator_impression_ids_present CHECK (
        source_event_id <> '00000000-0000-0000-0000-000000000000' AND
        creator_account_id <> '00000000-0000-0000-0000-000000000000' AND
        viewer_account_id <> '00000000-0000-0000-0000-000000000000' AND
        post_id <> '00000000-0000-0000-0000-000000000000'
    )
);
CREATE INDEX creator_impression_creator_time_idx ON creator_impression_observations (creator_account_id, occurred_at);
