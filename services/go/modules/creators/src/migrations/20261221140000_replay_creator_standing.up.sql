WITH members AS MATERIALIZED (
    SELECT gen_random_uuid() AS event_id, user_id, status, suspension_reason, updated_by_staff_id, updated_at
    FROM "creator_program_members"
)
INSERT INTO "outbox_events" (id, created_at, event_type, subject, payload, attempt_count, last_error)
SELECT event_id, CURRENT_TIMESTAMP, 'creator.standingChanged', user_id,
       jsonb_build_object(
           'id', event_id::text, 'type', 'creator.standingChanged',
           'source', 'nantty.creators', 'subject', user_id, 'schemaVersion', 1,
           'occurredAt', updated_at,
           'data', jsonb_build_object('userId', user_id, 'status', status,
                                      'reason', suspension_reason, 'actorId', updated_by_staff_id)
       ), 0, ''
FROM members
WHERE status IN ('approved', 'suspended');
