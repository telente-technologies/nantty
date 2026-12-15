GRANT SELECT ("country_revision") ON "profiles" TO nantty_readers;
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'svc_money') THEN
    GRANT UPDATE ("country_revision") ON "profiles" TO svc_money;
  END IF;
END $$;
