ALTER TABLE profiles ADD COLUMN country_revision bigint NOT NULL DEFAULT 1 CHECK (country_revision > 0);

CREATE FUNCTION maintain_profile_country_revision() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        NEW.country_revision := 1;
    ELSIF upper(btrim(COALESCE(NEW.country_code, ''))) IS DISTINCT FROM upper(btrim(COALESCE(OLD.country_code, ''))) THEN
        NEW.country_revision := OLD.country_revision + 1;
    ELSE
        NEW.country_revision := OLD.country_revision;
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER profiles_country_revision
    BEFORE INSERT OR UPDATE ON profiles
    FOR EACH ROW EXECUTE FUNCTION maintain_profile_country_revision();
