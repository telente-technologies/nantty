DO $$ BEGIN
  RAISE EXCEPTION 'Posting order cannot be discarded automatically; restore the compatible application or use a reviewed ledger migration';
END $$;
