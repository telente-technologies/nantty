DO $$ BEGIN
 IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'svc_money') THEN
  GRANT SELECT (email) ON accounts TO svc_money;
 END IF;
END $$;
