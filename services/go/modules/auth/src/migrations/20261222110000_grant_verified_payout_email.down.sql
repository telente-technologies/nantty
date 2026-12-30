DO $$ BEGIN
 IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'svc_money') THEN
  REVOKE SELECT (email) ON accounts FROM svc_money;
 END IF;
END $$;
