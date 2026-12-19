REVOKE SELECT ("country_revision") ON "profiles" FROM nantty_readers;
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'svc_money') THEN
    REVOKE UPDATE ("country_revision") ON "profiles" FROM svc_money;
  END IF;
END $$;
