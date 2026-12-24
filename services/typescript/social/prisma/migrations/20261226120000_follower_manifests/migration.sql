BEGIN;
-- Serialize graph changes per creator. Keep the revision even after the last follow is removed.
CREATE TABLE follower_manifest_publications (
  "creatorId" UUID PRIMARY KEY,
  revision BIGINT NOT NULL CHECK (revision > 0),
  payload JSONB,
  "publishedRevision" BIGINT NOT NULL DEFAULT 0,
  "nextAttempt" TIMESTAMPTZ(3) NOT NULL DEFAULT now()
);
CREATE FUNCTION mark_follower_manifest_dirty(creator UUID) RETURNS void LANGUAGE sql AS $$
  INSERT INTO follower_manifest_publications ("creatorId", revision) VALUES (creator, 1)
  ON CONFLICT ("creatorId") DO UPDATE SET revision = follower_manifest_publications.revision + 1, payload = NULL, "nextAttempt" = now();
$$;
CREATE FUNCTION follow_manifest_changed() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP <> 'INSERT' THEN
    IF OLD.state = 'accepted' THEN
      IF TG_OP = 'DELETE' THEN
        PERFORM mark_follower_manifest_dirty(OLD."followeeId");
        RETURN OLD;
      END IF;
      IF NEW.state IS DISTINCT FROM OLD.state OR NEW.id IS DISTINCT FROM OLD.id
        OR NEW."followerId" IS DISTINCT FROM OLD."followerId" OR NEW."followeeId" IS DISTINCT FROM OLD."followeeId" THEN
        PERFORM mark_follower_manifest_dirty(OLD."followeeId");
      ELSE
        RETURN NEW;
      END IF;
    END IF;
  END IF;
  IF TG_OP <> 'DELETE' THEN
    IF NEW.state = 'accepted' THEN PERFORM mark_follower_manifest_dirty(NEW."followeeId"); END IF;
    RETURN NEW;
  END IF;
  RETURN OLD;
END;
$$;
CREATE TRIGGER follow_manifest_changed AFTER INSERT OR UPDATE OR DELETE ON follows
FOR EACH ROW EXECUTE FUNCTION follow_manifest_changed();
CREATE FUNCTION block_manifest_changed() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  affected uuid[] := ARRAY[]::uuid[];
  creator uuid;
BEGIN
  IF TG_OP <> 'INSERT' THEN
    affected := affected || ARRAY[OLD."blockerId", OLD."blockedId"];
  END IF;
  IF TG_OP <> 'DELETE' THEN
    affected := affected || ARRAY[NEW."blockerId", NEW."blockedId"];
  END IF;
  FOR creator IN
    SELECT DISTINCT "followeeId" FROM follows
    WHERE state = 'accepted' AND "followeeId" = ANY(affected) AND "followerId" = ANY(affected)
    ORDER BY "followeeId"
  LOOP
    PERFORM mark_follower_manifest_dirty(creator);
  END LOOP;
  RETURN NULL;
END;
$$;
CREATE TRIGGER block_manifest_changed AFTER INSERT OR UPDATE OR DELETE ON blocks
FOR EACH ROW EXECUTE FUNCTION block_manifest_changed();
INSERT INTO follower_manifest_publications ("creatorId", revision)
SELECT DISTINCT "followeeId", 1 FROM follows WHERE state = 'accepted';
COMMIT;
