DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'svc_analytics') THEN
        CREATE ROLE svc_analytics NOLOGIN;
    END IF;
END
$$;
CREATE SCHEMA IF NOT EXISTS analytics AUTHORIZATION svc_analytics;
REVOKE ALL ON SCHEMA analytics FROM PUBLIC;
GRANT USAGE, CREATE ON SCHEMA analytics TO svc_commerce;
