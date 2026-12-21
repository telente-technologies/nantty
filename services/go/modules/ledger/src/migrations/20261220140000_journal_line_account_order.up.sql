CREATE TABLE "journal_line_account_order" (
  "line_id" uuid NOT NULL,
  "account_id" uuid NOT NULL,
  "account_version" bigint NOT NULL,
  "line_number" bigint NOT NULL,
  PRIMARY KEY ("line_id"),
  CONSTRAINT "journal_line_account_order_lines" FOREIGN KEY ("line_id") REFERENCES "journal_lines" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "journal_line_account_order_accounts" FOREIGN KEY ("account_id") REFERENCES "ledger_accounts" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "journal_line_account_order_sequence_positive" CHECK ("account_version" > 0),
  CONSTRAINT "journal_line_account_order_line_non_negative" CHECK ("line_number" >= 0),
  CONSTRAINT "journal_line_account_order_account_version_line" UNIQUE ("account_id", "account_version", "line_number")
);

DO $$
DECLARE
  account_record record;
  candidates uuid[];
  next_balance bigint;
  running_balance bigint;
  sequence_number bigint;
BEGIN
  FOR account_record IN SELECT id, normal_side, balance_minor FROM "ledger_accounts" ORDER BY id LOOP
    running_balance := 0;
    sequence_number := 0;
    WHILE EXISTS (
      SELECT 1 FROM "journal_lines" AS lines
      LEFT JOIN "journal_line_account_order" AS account_order ON account_order."line_id" = lines."id"
      WHERE lines."account_id" = account_record.id AND account_order."line_id" IS NULL
    ) LOOP
      SELECT array_agg(lines."id") INTO candidates
      FROM "journal_lines" AS lines
      LEFT JOIN "journal_line_account_order" AS account_order ON account_order."line_id" = lines."id"
      WHERE lines."account_id" = account_record.id
        AND account_order."line_id" IS NULL
        AND lines."balance_after_minor" - CASE WHEN lines."direction"::text = account_record.normal_side::text
          THEN lines."amount_minor" ELSE -lines."amount_minor" END = running_balance;
      IF coalesce(cardinality(candidates), 0) <> 1 THEN
        RAISE EXCEPTION 'Legacy ledger account % needs reviewed posting-order reconciliation at balance %', account_record.id, running_balance;
      END IF;
      sequence_number := sequence_number + 1;
      SELECT "balance_after_minor" INTO next_balance FROM "journal_lines" WHERE "id" = candidates[1];
      INSERT INTO "journal_line_account_order" ("line_id", "account_id", "account_version", "line_number")
      SELECT "id", "account_id", sequence_number, "line_number" FROM "journal_lines" WHERE "id" = candidates[1];
      running_balance := next_balance;
    END LOOP;
    IF running_balance <> account_record.balance_minor THEN
      RAISE EXCEPTION 'Legacy ledger account % balance does not reconcile', account_record.id;
    END IF;
  END LOOP;
END $$;

UPDATE "ledger_accounts" AS accounts
SET "version" = GREATEST(accounts."version", account_order."last_version")
FROM (
  SELECT "account_id", MAX("account_version") AS "last_version"
  FROM "journal_line_account_order"
  GROUP BY "account_id"
) AS account_order
WHERE accounts."id" = account_order."account_id";

CREATE FUNCTION capture_journal_line_account_order() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $$
DECLARE
  account_version bigint;
BEGIN
  EXECUTE format('SELECT version FROM %I.ledger_accounts WHERE id = $1', TG_TABLE_SCHEMA)
    INTO account_version USING NEW.account_id;
  IF account_version IS NULL OR account_version < 1 THEN
    RAISE EXCEPTION 'journal line account has no persisted posting version' USING ERRCODE = '23514';
  END IF;
  EXECUTE format('INSERT INTO %I.journal_line_account_order (line_id, account_id, account_version, line_number) VALUES ($1, $2, $3, $4)', TG_TABLE_SCHEMA)
    USING NEW.id, NEW.account_id, account_version, NEW.line_number;
  RETURN NEW;
END $$;

CREATE TRIGGER journal_lines_capture_account_order AFTER INSERT ON "journal_lines"
FOR EACH ROW EXECUTE FUNCTION capture_journal_line_account_order();
CREATE TRIGGER journal_line_account_order_append_only BEFORE UPDATE OR DELETE ON "journal_line_account_order"
FOR EACH ROW EXECUTE FUNCTION refuse_change_to_append_only_history();
CREATE TRIGGER journal_line_account_order_no_truncate BEFORE TRUNCATE ON "journal_line_account_order"
FOR EACH STATEMENT EXECUTE FUNCTION refuse_change_to_append_only_history();

GRANT SELECT ON "journal_line_account_order" TO nantty_readers;
REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON "journal_line_account_order" FROM PUBLIC;

DO $$
DECLARE service_role text;
BEGIN
  FOREACH service_role IN ARRAY ARRAY['svc_ledger', 'svc_money'] LOOP
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = service_role) THEN
      EXECUTE format('REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON journal_line_account_order FROM %I', service_role);
      EXECUTE format('GRANT SELECT ON journal_line_account_order TO %I', service_role);
    END IF;
  END LOOP;
END $$;
