BEGIN;
LOCK TABLE ledger_accounts, journal_lines IN ACCESS EXCLUSIVE MODE;
ALTER TABLE journal_lines ADD COLUMN account_sequence bigint;
GRANT UPDATE (account_sequence) ON journal_lines TO CURRENT_USER;
ALTER TABLE journal_lines DISABLE TRIGGER journal_lines_append_only;

DO $$
DECLARE
  account_record record;
  candidates uuid[];
  next_balance bigint;
  running_balance bigint;
  sequence_number bigint;
BEGIN
  FOR account_record IN SELECT id, normal_side, balance_minor FROM ledger_accounts LOOP
    running_balance := 0;
    sequence_number := 0;
    WHILE EXISTS (SELECT 1 FROM journal_lines WHERE account_id = account_record.id AND account_sequence IS NULL) LOOP
      SELECT array_agg(id) INTO candidates FROM journal_lines
      WHERE account_id = account_record.id AND account_sequence IS NULL
        AND balance_after_minor - CASE WHEN direction = account_record.normal_side THEN amount_minor ELSE -amount_minor END = running_balance;
      IF coalesce(cardinality(candidates), 0) <> 1 THEN
        RAISE EXCEPTION 'Legacy ledger account % needs reviewed posting-order reconciliation at balance %', account_record.id, running_balance;
      END IF;
      sequence_number := sequence_number + 1;
      UPDATE journal_lines SET account_sequence = sequence_number WHERE id = candidates[1]
        RETURNING balance_after_minor INTO next_balance;
      running_balance := next_balance;
    END LOOP;
    IF running_balance <> account_record.balance_minor THEN
      RAISE EXCEPTION 'Legacy ledger account % balance does not reconcile', account_record.id;
    END IF;
  END LOOP;
END $$;

ALTER TABLE journal_lines ENABLE TRIGGER journal_lines_append_only;
REVOKE UPDATE (account_sequence) ON journal_lines FROM CURRENT_USER;
ALTER TABLE journal_lines ALTER COLUMN account_sequence SET NOT NULL;
ALTER TABLE journal_lines ADD CONSTRAINT journal_lines_sequence_positive CHECK (account_sequence > 0);
CREATE UNIQUE INDEX journal_lines_account_sequence ON journal_lines (account_id, account_sequence);

CREATE FUNCTION assign_account_posting_sequence() RETURNS trigger LANGUAGE plpgsql
SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
DECLARE locked_account uuid;
BEGIN
  EXECUTE format('SELECT id FROM %I.ledger_accounts WHERE id = $1 FOR UPDATE', TG_TABLE_SCHEMA)
    INTO locked_account USING NEW.account_id;
  IF locked_account IS NULL THEN
    RAISE EXCEPTION 'Ledger account % does not exist', NEW.account_id;
  END IF;
  EXECUTE format('SELECT coalesce(max(account_sequence), 0) + 1 FROM %I.journal_lines WHERE account_id = $1', TG_TABLE_SCHEMA)
    INTO NEW.account_sequence USING NEW.account_id;
  RETURN NEW;
END $$;
REVOKE ALL ON FUNCTION assign_account_posting_sequence() FROM PUBLIC;
CREATE TRIGGER journal_lines_assign_account_sequence BEFORE INSERT ON journal_lines
  FOR EACH ROW EXECUTE FUNCTION assign_account_posting_sequence();
COMMIT;
